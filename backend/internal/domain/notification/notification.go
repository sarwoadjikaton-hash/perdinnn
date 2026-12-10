package notification

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/config"
	"github.com/kemnaker/perjadin-backend/internal/utils"
	"github.com/labstack/echo/v4"
)

type Notification struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"userId"`
	ActorID   *uuid.UUID `json:"actorId,omitempty"`
	ActorName string     `json:"actorName"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	Link      string     `json:"link"`
	IsRead    bool       `json:"isRead"`
	CreatedAt time.Time  `json:"createdAt"`
}

type Service struct {
	db              *sql.DB
	cfg             *config.Config
	vapidMu         sync.RWMutex
	vapidPublicKey  string
	vapidPrivateKey string
}

func NewService(db *sql.DB, cfg *config.Config) *Service {
	return &Service{db: db, cfg: cfg}
}

func (s *Service) NotifyMentionedUsers(
	ctx context.Context,
	userIDs []uuid.UUID,
	actorID uuid.UUID,
	actorName string,
	notifType string,
	title string,
	message string,
	link string,
) {
	if s == nil || s.db == nil || len(userIDs) == 0 {
		return
	}

	seen := make(map[uuid.UUID]bool)
	targets := make([]uuid.UUID, 0, len(userIDs))
	for _, uid := range userIDs {
		if uid == uuid.Nil || uid == actorID || seen[uid] {
			continue
		}
		seen[uid] = true
		targets = append(targets, uid)
	}
	if len(targets) == 0 {
		return
	}

	if actorName == "" && actorID != uuid.Nil {
		_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(name, '') FROM users WHERE id = $1`, actorID).Scan(&actorName)
	}

	for _, uid := range targets {
		var actorParam interface{}
		if actorID != uuid.Nil {
			actorParam = actorID
		}
		_, err := s.db.ExecContext(
			ctx,
			`INSERT INTO notifications (user_id, actor_id, actor_name, type, title, message, link)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			uid, actorParam, actorName, notifType, title, message, link,
		)
		if err != nil {
			fmt.Printf("Warning: failed to insert notification for user %s: %v\n", uid, err)
		}

		// Non-blocking Telegram & WhatsApp notification
		targetUID := uid
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()

			// 1. Telegram
			if s.cfg != nil && s.cfg.Telegram.BotToken != "" {
				var chatID int64
				if err := s.db.QueryRowContext(bgCtx, `SELECT chat_id FROM telegram_accounts WHERE user_id = $1`, targetUID).Scan(&chatID); err == nil && chatID != 0 {
					text := fmt.Sprintf("*%s*\n%s", title, message)
					payload, _ := json.Marshal(map[string]any{
						"chat_id":    chatID,
						"text":       text,
						"parse_mode": "Markdown",
					})
					url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", s.cfg.Telegram.BotToken)
					req, _ := http.NewRequestWithContext(bgCtx, http.MethodPost, url, bytes.NewReader(payload))
					req.Header.Set("Content-Type", "application/json")
					resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
					if err == nil {
						resp.Body.Close()
					}
				}
			}

			// 2. WhatsApp via Fonnte
			if s.cfg != nil && s.cfg.Fonnte.Token != "" {
				var phone string
				if err := s.db.QueryRowContext(bgCtx, `SELECT COALESCE(nomor_hp, '') FROM users WHERE id = $1`, targetUID).Scan(&phone); err == nil && phone != "" {
					_ = utils.SendWhatsAppMessage(s.cfg, phone, fmt.Sprintf("*%s*\n\n%s", title, message))
				}
			}

			// 3. Web Push (PWA iOS / Android / Desktop)
			_, _ = s.SendWebPushToUser(bgCtx, targetUID, PushPayload{
				Title: title,
				Body:  message,
				URL:   link,
				Tag:   notifType,
			})
		}()
	}
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c echo.Context) error {
	userIDStr, _ := c.Get("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID")
	}

	rows, err := h.svc.db.QueryContext(
		c.Request().Context(),
		`SELECT id, user_id, actor_id, actor_name, type, title, message, link, is_read, created_at
		 FROM notifications
		 WHERE user_id = $1
		 ORDER BY created_at DESC
		 LIMIT 30`,
		userID,
	)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal mengambil notifikasi")
	}
	defer rows.Close()

	list := make([]Notification, 0)
	unreadCount := 0
	for rows.Next() {
		var n Notification
		var actorID uuid.NullUUID
		if err := rows.Scan(&n.ID, &n.UserID, &actorID, &n.ActorName, &n.Type, &n.Title, &n.Message, &n.Link, &n.IsRead, &n.CreatedAt); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membaca notifikasi")
		}
		if actorID.Valid {
			idCopy := actorID.UUID
			n.ActorID = &idCopy
		}
		if !n.IsRead {
			unreadCount++
		}
		list = append(list, n)
	}
	if err := rows.Err(); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal menelusuri notifikasi")
	}

	return c.JSON(http.StatusOK, map[string]any{
		"notifications": list,
		"unreadCount":   unreadCount,
	})
}

func (h *Handler) MarkRead(c echo.Context) error {
	userIDStr, _ := c.Get("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID")
	}
	notifID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "ID notifikasi tidak valid")
	}

	_, err = h.svc.db.ExecContext(
		c.Request().Context(),
		`UPDATE notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2`,
		notifID, userID,
	)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memperbarui notifikasi")
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "ok"})
}

func (h *Handler) MarkAllRead(c echo.Context) error {
	userIDStr, _ := c.Get("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID")
	}

	_, err = h.svc.db.ExecContext(
		c.Request().Context(),
		`UPDATE notifications SET is_read = TRUE WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memperbarui notifikasi")
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "ok"})
}

type remindReportRequest struct {
	RecordID string `json:"recordId"`
	Message  string `json:"message"`
}

// RemindReport lets admins/finance/kasubag send a direct in-app warning notification
// (plus optional Telegram/WhatsApp) to a staff member reminding them to complete their report.
func (h *Handler) RemindReport(c echo.Context) error {
	actorIDStr, _ := c.Get("user_id").(string)
	actorID, err := uuid.Parse(actorIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID")
	}

	var req remindReportRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Format permintaan tidak valid")
	}
	recordID, err := uuid.Parse(strings.TrimSpace(req.RecordID))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "ID perjalanan dinas tidak valid")
	}

	ctx := c.Request().Context()
	var (
		spd         string
		purpose     string
		location    string
		endDate     sql.NullTime
		employeeID  uuid.NullUUID
		targetName  string
	)
	err = h.svc.db.QueryRowContext(
		ctx,
		`SELECT
			COALESCE(tr.spd_number, ''),
			COALESCE(tr.purpose, ''),
			COALESCE(tr.location, ''),
			tr.end_date,
			tr.employee_id,
			COALESCE(u.name, '')
		 FROM travel_records tr
		 LEFT JOIN users u ON tr.employee_id = u.id
		 WHERE tr.id = $1 AND tr.deleted_at IS NULL`,
		recordID,
	).Scan(&spd, &purpose, &location, &endDate, &employeeID, &targetName)
	if err == sql.ErrNoRows {
		return echo.NewHTTPError(http.StatusNotFound, "Data perjalanan dinas tidak ditemukan")
	}
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memuat data perjalanan dinas")
	}
	if !employeeID.Valid || employeeID.UUID == uuid.Nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Pegawai pada perjalanan dinas ini belum terhubung ke akun pengguna")
	}

	var actorName string
	_ = h.svc.db.QueryRowContext(ctx, `SELECT COALESCE(name, '') FROM users WHERE id = $1`, actorID).Scan(&actorName)
	if strings.TrimSpace(actorName) == "" {
		actorName = "Admin"
	}

	title := "Peringatan: Segera Selesaikan Laporan Perjadin"
	if strings.TrimSpace(spd) != "" {
		title = fmt.Sprintf("Peringatan: Segera Selesaikan Laporan (%s)", strings.TrimSpace(spd))
	}

	customMsg := strings.TrimSpace(req.Message)
	if customMsg == "" {
		detail := strings.TrimSpace(purpose)
		if detail == "" {
			detail = strings.TrimSpace(location)
		}
		if detail != "" && strings.TrimSpace(spd) != "" {
			customMsg = fmt.Sprintf("Mohon segera melengkapi laporan & berkas perjalanan dinas %s (%s).", strings.TrimSpace(spd), detail)
		} else if strings.TrimSpace(spd) != "" {
			customMsg = fmt.Sprintf("Mohon segera melengkapi laporan & berkas perjalanan dinas %s.", strings.TrimSpace(spd))
		} else {
			customMsg = "Mohon segera melengkapi laporan & berkas perjalanan dinas Anda."
		}
		if endDate.Valid {
			customMsg += fmt.Sprintf(" Perjalanan berakhir pada %s.", endDate.Time.Format("02 Jan 2006"))
		}
	}

	link := "/dashboard/laporan"
	if strings.TrimSpace(spd) != "" {
		link = "/dashboard/laporan/" + url.PathEscape(strings.TrimSpace(spd))
	}

	var createdID uuid.UUID
	var createdAt time.Time
	err = h.svc.db.QueryRowContext(
		ctx,
		`INSERT INTO notifications (user_id, actor_id, actor_name, type, title, message, link)
		 VALUES ($1, $2, $3, 'report_reminder', $4, $5, $6)
		 RETURNING id, created_at`,
		employeeID.UUID, actorID, actorName, title, customMsg, link,
	).Scan(&createdID, &createdAt)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal menyimpan notifikasi pengingat")
	}

	// Best-effort async Telegram & WhatsApp delivery as well
	targetUID := employeeID.UUID
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()

		if h.svc.cfg != nil && h.svc.cfg.Telegram.BotToken != "" {
			var chatID int64
			if err := h.svc.db.QueryRowContext(bgCtx, `SELECT chat_id FROM telegram_accounts WHERE user_id = $1`, targetUID).Scan(&chatID); err == nil && chatID != 0 {
				text := fmt.Sprintf("*%s*\n%s\n\nDiingatkan oleh: %s", title, customMsg, actorName)
				payload, _ := json.Marshal(map[string]any{
					"chat_id":    chatID,
					"text":       text,
					"parse_mode": "Markdown",
				})
				reqURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", h.svc.cfg.Telegram.BotToken)
				httpReq, _ := http.NewRequestWithContext(bgCtx, http.MethodPost, reqURL, bytes.NewReader(payload))
				httpReq.Header.Set("Content-Type", "application/json")
				resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(httpReq)
				if err == nil {
					resp.Body.Close()
				}
			}
		}

		if h.svc.cfg != nil && h.svc.cfg.Fonnte.Token != "" {
			var phone string
			if err := h.svc.db.QueryRowContext(bgCtx, `SELECT COALESCE(nomor_hp, '') FROM users WHERE id = $1`, targetUID).Scan(&phone); err == nil && phone != "" {
				_ = utils.SendWhatsAppMessage(h.svc.cfg, phone, fmt.Sprintf("*%s*\n\n%s\n\nDiingatkan oleh: %s", title, customMsg, actorName))
			}
		}

		// Web Push (PWA iOS / Android / Desktop)
		_, _ = h.svc.SendWebPushToUser(bgCtx, targetUID, PushPayload{
			Title: title,
			Body:  customMsg,
			URL:   link,
			Tag:   "report_reminder",
		})
	}()

	displayTarget := targetName
	if displayTarget == "" {
		displayTarget = "pegawai terkait"
	}

	return c.JSON(http.StatusOK, map[string]any{
		"message": fmt.Sprintf("Peringatan laporan berhasil dikirim ke akun %s.", displayTarget),
		"notification": Notification{
			ID:        createdID,
			UserID:    employeeID.UUID,
			ActorID:   &actorID,
			ActorName: actorName,
			Type:      "report_reminder",
			Title:     title,
			Message:   customMsg,
			Link:      link,
			IsRead:    false,
			CreatedAt: createdAt,
		},
	})
}
