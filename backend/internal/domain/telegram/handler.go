package telegram

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/domain/record"
	"github.com/kemnaker/perjadin-backend/internal/models"
	"github.com/kemnaker/perjadin-backend/internal/utils"
	"github.com/labstack/echo/v4"
)

const activationCodeLifetime = 24 * time.Hour

// Handler handles Telegram webhooks and authenticated administrative actions.
type Handler struct {
	db            *sql.DB
	botToken      string
	webhookSecret string
	appURL        string
	httpClient    *http.Client
	recordSvc     record.Service
}

func NewHandler(db *sql.DB, botToken, webhookSecret, appURL string, recordSvc record.Service) *Handler {
	return &Handler{
		db:            db,
		botToken:      strings.TrimSpace(botToken),
		webhookSecret: strings.TrimSpace(webhookSecret),
		appURL:        strings.TrimRight(strings.TrimSpace(appURL), "/"),
		httpClient:    &http.Client{Timeout: 20 * time.Second},
		recordSvc:     recordSvc,
	}
}

type telegramUpdate struct {
	UpdateID      int64             `json:"update_id"`
	Message       *telegramMessage  `json:"message"`
	CallbackQuery *telegramCallback `json:"callback_query"`
}
type telegramMessage struct {
	MessageID int64           `json:"message_id"`
	Text      string          `json:"text"`
	Caption   string          `json:"caption"`
	Chat      telegramChat    `json:"chat"`
	From      telegramUser    `json:"from"`
	Photo     []telegramPhoto `json:"photo"`
}
type telegramChat struct {
	ID int64 `json:"id"`
}
type telegramUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
}
type telegramPhoto struct {
	FileID   string `json:"file_id"`
	FileSize int64  `json:"file_size"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}
type telegramCallback struct {
	ID      string           `json:"id"`
	Data    string           `json:"data"`
	From    telegramUser     `json:"from"`
	Message *telegramMessage `json:"message"`
}
type inlineKeyboard struct {
	InlineKeyboard [][]inlineButton `json:"inline_keyboard"`
}
type inlineButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
	URL          string `json:"url,omitempty"`
}
type telegramAPIResponse struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
}
type telegramFileResult struct {
	FilePath string `json:"file_path"`
}

type ReportPhoto struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Path      string `json:"path"`
	Timestamp string `json:"timestamp"`
}

// PerjadinDraft represents draft data accumulated during the multi-step Telegram wizard.
type PerjadinDraft struct {
	Province      string        `json:"province"`
	City          string        `json:"city"`
	StartDate     string        `json:"start_date"` // YYYY-MM-DD
	EndDate       string        `json:"end_date"`   // YYYY-MM-DD
	Days          int           `json:"days"`
	DailyRate     float64       `json:"daily_rate"`
	EstimatedCost float64       `json:"estimated_cost"`
	Purpose       string        `json:"purpose"`
	Stakeholder   string        `json:"stakeholder"`
	PetugasNames  []string      `json:"petugas_names,omitempty"`
	DetailAgenda  string        `json:"detail_agenda"`
	ReportText    string        `json:"report_text,omitempty"`
	LetterNumber  string        `json:"letter_number"`
	Photos        []ReportPhoto `json:"photos,omitempty"`
}

var provinceAliases = map[string]string{
	"jabar":      "Jawa Barat",
	"jateng":     "Jawa Tengah",
	"jatim":      "Jawa Timur",
	"jakarta":    "DKI Jakarta",
	"dki":        "DKI Jakarta",
	"jogja":      "DI Yogyakarta",
	"yogya":      "DI Yogyakarta",
	"yogyakarta": "DI Yogyakarta",
	"diy":        "DI Yogyakarta",
	"sumut":      "Sumatra Utara",
	"sumbar":     "Sumatra Barat",
	"sumsel":     "Sumatra Selatan",
	"sulsel":     "Sulawesi Selatan",
	"sulteng":    "Sulawesi Tengah",
	"sultra":     "Sulawesi Tenggara",
	"sulut":      "Sulawesi Utara",
	"kalbar":     "Kalimantan Barat",
	"kaltim":     "Kalimantan Timur",
	"kalsel":     "Kalimantan Selatan",
	"kalteng":    "Kalimantan Tengah",
	"kaltara":    "Kalimantan Utara",
	"ntb":        "Nusa Tenggara Barat",
	"ntt":        "Nusa Tenggara Timur",
	"babel":      "Bangka Belitung",
	"kepri":      "Kepulauan Riau",
}

func parseFlexibleDate(s string) (time.Time, string, error) {
	s = strings.TrimSpace(s)
	formats := []string{
		"2006-01-02",
		"02-01-2006",
		"2006/01/02",
		"02/01/2006",
		"02 01 2006",
	}
	for _, f := range formats {
		if t, err := time.ParseInLocation(f, s, time.Local); err == nil {
			return t, t.Format("2006-01-02"), nil
		}
	}
	return time.Time{}, "", errors.New("format tanggal tidak valid")
}

func formatDateID(t time.Time) string {
	months := []string{
		"", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
		"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
	}
	m := int(t.Month())
	if m < 1 || m > 12 {
		return t.Format("02-01-2006")
	}
	return fmt.Sprintf("%02d %s %04d", t.Day(), months[m], t.Year())
}

func formatRupiah(amount float64) string {
	val := int64(amount)
	sign := ""
	if val < 0 {
		sign = "-"
		val = -val
	}
	s := fmt.Sprintf("%d", val)
	n := len(s)
	if n <= 3 {
		return "Rp " + sign + s
	}
	var res []string
	remainder := n % 3
	if remainder > 0 {
		res = append(res, s[:remainder])
	}
	for i := remainder; i < n; i += 3 {
		res = append(res, s[i:i+3])
	}
	return "Rp " + sign + strings.Join(res, ".")
}

func (h *Handler) matchProvince(ctx context.Context, input string) (name string, rate float64, err error) {
	norm := strings.TrimSpace(strings.ToLower(input))
	if alias, ok := provinceAliases[norm]; ok {
		norm = strings.ToLower(alias)
	}

	// 1. Try exact match
	query := `
		SELECT p.name, COALESCE(s.outside_city_rate, 0)
		FROM provinces p
		LEFT JOIN sbm_rates s ON s.province_id = p.id AND s.deleted_at IS NULL
		WHERE LOWER(p.name) = LOWER($1) AND p.deleted_at IS NULL
		ORDER BY s.year DESC NULLS LAST
		LIMIT 1
	`
	err = h.db.QueryRowContext(ctx, query, norm).Scan(&name, &rate)
	if err == nil {
		return name, rate, nil
	}

	// 2. Try partial ILIKE match
	queryLike := `
		SELECT p.name, COALESCE(s.outside_city_rate, 0)
		FROM provinces p
		LEFT JOIN sbm_rates s ON s.province_id = p.id AND s.deleted_at IS NULL
		WHERE LOWER(p.name) LIKE '%' || LOWER($1) || '%' AND p.deleted_at IS NULL
		ORDER BY s.year DESC NULLS LAST
		LIMIT 1
	`
	err = h.db.QueryRowContext(ctx, queryLike, norm).Scan(&name, &rate)
	if err == nil {
		return name, rate, nil
	}

	return "", 0, fmt.Errorf("provinsi '%s' tidak ditemukan dalam data master sistem", input)
}

func (h *Handler) getInputSession(ctx context.Context, chatID int64) (step string, draft PerjadinDraft, exists bool, err error) {
	var raw json.RawMessage
	err = h.db.QueryRowContext(ctx, `SELECT step, draft_data FROM telegram_input_sessions WHERE chat_id=$1`, chatID).Scan(&step, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", PerjadinDraft{}, false, nil
	}
	if err != nil {
		return "", PerjadinDraft{}, false, err
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &draft)
	}
	return step, draft, true, nil
}

func (h *Handler) saveInputSession(ctx context.Context, chatID int64, step string, draft PerjadinDraft) error {
	raw, err := json.Marshal(draft)
	if err != nil {
		return err
	}
	_, err = h.db.ExecContext(ctx, `
		INSERT INTO telegram_input_sessions(chat_id, step, draft_data, updated_at)
		VALUES($1, $2, $3, NOW())
		ON CONFLICT(chat_id) DO UPDATE SET
			step = EXCLUDED.step,
			draft_data = EXCLUDED.draft_data,
			updated_at = NOW()
	`, chatID, step, raw)
	return err
}

func (h *Handler) deleteInputSession(ctx context.Context, chatID int64) error {
	_, err := h.db.ExecContext(ctx, `DELETE FROM telegram_input_sessions WHERE chat_id=$1`, chatID)
	return err
}

// RegisterWebhook points Telegram at the public HTTPS endpoint and configures the shared secret header.
func (h *Handler) RegisterWebhook(publicBaseURL string) error {
	if h.botToken == "" || h.webhookSecret == "" {
		return errors.New("token bot atau webhook secret belum dikonfigurasi")
	}
	base := strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")
	if !strings.HasPrefix(base, "https://") {
		return errors.New("TELEGRAM_PUBLIC_BASE_URL harus menggunakan HTTPS")
	}
	return h.telegramRequest("setWebhook", map[string]interface{}{
		"url":             base + "/api/v1/telegram/webhook",
		"secret_token":    h.webhookSecret,
		"allowed_updates": []string{"message", "callback_query"},
	}, nil)
}

func (h *Handler) Webhook(c echo.Context) error {
	if h.botToken == "" || h.webhookSecret == "" {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Telegram bot belum dikonfigurasi")
	}
	got := c.Request().Header.Get("X-Telegram-Bot-Api-Secret-Token")
	if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(h.webhookSecret)) != 1 {
		return echo.NewHTTPError(http.StatusUnauthorized, "Webhook secret tidak valid")
	}
	var update telegramUpdate
	if err := json.NewDecoder(io.LimitReader(c.Request().Body, 2<<20)).Decode(&update); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Payload Telegram tidak valid")
	}
	if err := h.processUpdate(c.Request().Context(), update); err != nil {
		// Telegram retries non-2xx responses. Log error and return 200 so Telegram does not loop retries.
		c.Logger().Errorf("Telegram update processing failed: %v", err)
		return c.JSON(http.StatusOK, map[string]interface{}{"ok": false, "error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) processUpdate(ctx context.Context, u telegramUpdate) error {
	if u.CallbackQuery != nil {
		return h.handleCallback(ctx, u.CallbackQuery)
	}
	if u.Message == nil || u.Message.Chat.ID == 0 {
		return nil
	}
	m := u.Message
	text := strings.TrimSpace(m.Text)

	// Check /start command
	if strings.HasPrefix(text, "/start") {
		parts := strings.Fields(text)
		if len(parts) > 1 {
			return h.redeemActivation(ctx, m.Chat.ID, m.From, parts[1])
		}
		var linked bool
		err := h.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM telegram_accounts WHERE chat_id=$1)`, m.Chat.ID).Scan(&linked)
		if err != nil {
			return err
		}
		if linked {
			return h.sendMainMenu(ctx, m.Chat.ID)
		}
		return h.sendMessage(m.Chat.ID, "Selamat datang di SiNurdin Kemnaker RI.\n\nSilakan masukkan ID Telegram Anda (contoh: TUS-001) yang diberikan oleh Admin untuk mengaktivasi chatbot akun Anda.", nil)
	}

	// Check /link command
	if strings.HasPrefix(text, "/link ") {
		parts := strings.Fields(text)
		if len(parts) == 2 {
			return h.redeemActivation(ctx, m.Chat.ID, m.From, parts[1])
		}
	}

	// Check /menu command
	if strings.EqualFold(text, "/menu") {
		var linked bool
		err := h.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM telegram_accounts WHERE chat_id=$1)`, m.Chat.ID).Scan(&linked)
		if err == nil && linked {
			return h.sendMainMenu(ctx, m.Chat.ID)
		}
	}

	// Check /laporan command
	if strings.EqualFold(text, "/laporan") || strings.EqualFold(text, "/buat_laporan") {
		var linked bool
		err := h.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM telegram_accounts WHERE chat_id=$1)`, m.Chat.ID).Scan(&linked)
		if err == nil && linked {
			return h.startLaporanInput(ctx, m.Chat.ID)
		}
	}

	// Check /agenda or /agenda_pimpinan command
	if strings.EqualFold(text, "/agenda") || strings.EqualFold(text, "/agenda_pimpinan") {
		var linked bool
		err := h.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM telegram_accounts WHERE chat_id=$1)`, m.Chat.ID).Scan(&linked)
		if err == nil && linked {
			return h.sendAgendaPimpinanMenu(ctx, m.Chat.ID)
		}
	}

	// Check /cancel command
	if strings.EqualFold(text, "/cancel") {
		_ = h.deleteInputSession(ctx, m.Chat.ID)
		_, _ = h.db.ExecContext(ctx, `DELETE FROM telegram_report_sessions WHERE chat_id=$1`, m.Chat.ID)
		_ = h.sendMessage(m.Chat.ID, "❌ Proses dibatalkan.", nil)
		return h.sendMainMenu(ctx, m.Chat.ID)
	}

	// Check if user is linked
	var userID string
	err := h.db.QueryRowContext(ctx, `SELECT user_id::text FROM telegram_accounts WHERE chat_id=$1`, m.Chat.ID).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		code := strings.TrimSpace(text)
		if code != "" && !strings.HasPrefix(code, "/") {
			return h.redeemActivation(ctx, m.Chat.ID, m.From, code)
		}
		return h.sendMessage(m.Chat.ID, "Akun Anda belum terhubung. Silakan kirim ID Telegram Anda (contoh: TUS-001) dari Admin Perjadin untuk mengaktivasi chatbot.", nil)
	}
	if err != nil {
		return err
	}

	// Check if active in telegram_input_sessions (Perjadin wizard)
	_, _, hasInputSession, errInput := h.getInputSession(ctx, m.Chat.ID)
	if errInput == nil && hasInputSession && text != "" && !strings.HasPrefix(text, "/") {
		return h.handlePerjadinInputStep(ctx, m.Chat.ID, userID, text)
	}

	if len(m.Photo) > 0 {
		return h.handlePhoto(ctx, m)
	}

	if text == "" {
		return nil
	}

	// Check if active in telegram_report_sessions (SPJ report filling)
	var hasReportSession bool
	_ = h.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM telegram_report_sessions WHERE chat_id=$1)`, m.Chat.ID).Scan(&hasReportSession)
	if hasReportSession {
		return h.handleReportText(ctx, m.Chat.ID, userID, text)
	}

	// Default fallback for linked users sending arbitrary text: show Main Menu
	return h.sendMainMenu(ctx, m.Chat.ID)
}

func (h *Handler) redeemActivation(ctx context.Context, chatID int64, from telegramUser, code string) error {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return h.sendMessage(chatID, "ID Telegram aktivasi tidak boleh kosong.", nil)
	}

	var userID string
	var userName string
	var foundByTelegramID bool

	// 1. First priority: Check users table by telegram_id (e.g., TUS-001)
	err := h.db.QueryRowContext(ctx, `
		SELECT id::text, name 
		FROM users 
		WHERE UPPER(telegram_id) = $1 AND deleted_at IS NULL
	`, code).Scan(&userID, &userName)

	if err == nil {
		foundByTelegramID = true
	} else if errors.Is(err, sql.ErrNoRows) {
		// 2. Fallback: check telegram_activation_codes for legacy SNRD-xxxx codes
		hash := hashCode(code)
		var expiresAt time.Time
		err = h.db.QueryRowContext(ctx, `
			SELECT tac.user_id::text, COALESCE(u.name, 'Pegawai'), tac.expires_at 
			FROM telegram_activation_codes tac
			LEFT JOIN users u ON u.id = tac.user_id
			WHERE tac.code_hash=$1 AND tac.used_at IS NULL
		`, hash).Scan(&userID, &userName, &expiresAt)
		if err != nil || time.Now().After(expiresAt) {
			return h.sendMessage(chatID, fmt.Sprintf("ID Telegram '%s' tidak ditemukan atau belum terdaftar di sistem Perjadin. Silakan hubungi Admin untuk memeriksa ID Anda (contoh: TUS-001).", code), nil)
		}
	} else {
		return err
	}

	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var existingUser string
	err = tx.QueryRowContext(ctx, `SELECT user_id::text FROM telegram_accounts WHERE chat_id=$1`, chatID).Scan(&existingUser)
	if err == nil && existingUser != userID {
		return h.sendMessage(chatID, "Akun Telegram ini sudah terhubung ke akun Perjadin lain. Hubungi Admin untuk bantuan memindahkan akun.", nil)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	var otherChat int64
	err = tx.QueryRowContext(ctx, `SELECT chat_id FROM telegram_accounts WHERE user_id=$1`, userID).Scan(&otherChat)
	if err == nil && otherChat != chatID {
		// Remove previous chat binding for this user so they can switch device/account
		_, _ = tx.ExecContext(ctx, `DELETE FROM telegram_accounts WHERE user_id=$1`, userID)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	// Delete any old binding of this chat_id to another user
	_, _ = tx.ExecContext(ctx, `DELETE FROM telegram_accounts WHERE chat_id=$1 AND user_id<>$2`, chatID, userID)

	_, err = tx.ExecContext(ctx, `
		INSERT INTO telegram_accounts(user_id,chat_id,telegram_username,linked_at)
		VALUES($1,$2,$3,NOW())
		ON CONFLICT(user_id) DO UPDATE SET
			chat_id=EXCLUDED.chat_id,
			telegram_username=COALESCE(EXCLUDED.telegram_username, telegram_accounts.telegram_username),
			linked_at=NOW()
	`, userID, chatID, nullIfEmpty(from.Username))
	if err != nil {
		return err
	}

	if !foundByTelegramID {
		hash := hashCode(code)
		_, _ = tx.ExecContext(ctx, `UPDATE telegram_activation_codes SET used_at=NOW() WHERE code_hash=$1`, hash)
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	successMsg := fmt.Sprintf("🎉 *Aktivasi Berhasil!*\n\nHalo *%s*, akun Telegram Anda telah resmi terhubung dengan Aplikasi Perjadin Kemnaker RI (ID: `%s`).\n\nSaya adalah SiNurdin, asisten virtual yang akan mengirimkan notifikasi pengingat perjalanan dinas dan membantu Anda menginput perjalanan dinas serta laporan kegiatan.", userName, code)
	_ = h.sendMessage(chatID, successMsg, nil)
	_ = h.sendMainMenu(ctx, chatID)
	return nil
}

func (h *Handler) handleCallback(ctx context.Context, cb *telegramCallback) error {
	if cb.Message == nil {
		return h.answerCallback(cb.ID, "Pesan tidak tersedia.")
	}
	chatID := cb.Message.Chat.ID
	var userID string
	err := h.db.QueryRowContext(ctx, `SELECT user_id::text FROM telegram_accounts WHERE chat_id=$1`, chatID).Scan(&userID)
	if err != nil {
		return h.answerCallback(cb.ID, "Hubungkan akun Telegram terlebih dahulu dengan /start.")
	}

	// 1. Menu callbacks
	if strings.HasPrefix(cb.Data, "menu:") {
		return h.handleMenuCallback(ctx, cb, userID)
	}

	// 2. Agenda Pimpinan callbacks
	if strings.HasPrefix(cb.Data, "agenda_") {
		return h.handleAgendaCallback(ctx, cb)
	}

	// 3. Perjadin Input wizard callbacks
	if strings.HasPrefix(cb.Data, "perjadin_") {
		return h.handlePerjadinCallback(ctx, cb, userID)
	}

	// 3. SPJ report & reminder callbacks
	parts := strings.SplitN(cb.Data, ":", 2)
	if len(parts) != 2 {
		return h.answerCallback(cb.ID, "Perintah tidak dikenal.")
	}
	recordID, err := uuid.Parse(parts[1])
	if err != nil {
		return h.answerCallback(cb.ID, "ID perjalanan tidak valid.")
	}
	var spd string
	var owner string
	err = h.db.QueryRowContext(ctx, `SELECT COALESCE(spd_number,''), employee_id::text FROM travel_records WHERE id=$1 AND deleted_at IS NULL`, recordID).Scan(&spd, &owner)
	if err != nil {
		return h.answerCallback(cb.ID, "Data perjalanan tidak ditemukan.")
	}
	if owner != userID {
		return h.answerCallback(cb.ID, "Perjalanan ini bukan milik akun Anda.")
	}
	switch parts[0] {
	case "report":
		_, err = h.db.ExecContext(ctx, `INSERT INTO telegram_report_sessions(chat_id,travel_record_id,state,updated_at) VALUES($1,$2,'awaiting_text',NOW()) ON CONFLICT(chat_id) DO UPDATE SET travel_record_id=EXCLUDED.travel_record_id,state='awaiting_text',updated_at=NOW()`, chatID, recordID)
		if err != nil {
			return err
		}
		if err := h.answerCallback(cb.ID, "Mulai mengisi laporan."); err != nil {
			return err
		}
		return h.sendMessage(chatID, fmt.Sprintf("Anda sedang mengisi laporan untuk SPJ %s.\n\nKirim uraian kegiatan/perjalanan dinas dalam satu pesan teks. Anda dapat membatalkan dengan /cancel.", spd), nil)
	case "finish":
		var state string
		var sessionRecord uuid.UUID
		err = h.db.QueryRowContext(ctx, `SELECT state, travel_record_id FROM telegram_report_sessions WHERE chat_id=$1`, chatID).Scan(&state, &sessionRecord)
		if err != nil || sessionRecord != recordID {
			return h.answerCallback(cb.ID, "Sesi laporan tidak ditemukan. Tekan Buat Laporan lagi.")
		}
		var reportText string
		err = h.db.QueryRowContext(ctx, `SELECT COALESCE(text,'') FROM travel_reports WHERE travel_record_id=$1`, recordID).Scan(&reportText)
		if errors.Is(err, sql.ErrNoRows) || strings.TrimSpace(reportText) == "" {
			return h.answerCallback(cb.ID, "Isi uraian laporan terlebih dahulu.")
		}
		if err != nil {
			return err
		}
		_, err = h.db.ExecContext(ctx, `UPDATE travel_records SET report_status='Completed',updated_at=NOW() WHERE id=$1`, recordID)
		if err != nil {
			return err
		}
		_, err = h.db.ExecContext(ctx, `UPDATE travel_reports SET submitted_at=NOW() WHERE travel_record_id=$1`, recordID)
		if err != nil {
			return err
		}
		_, err = h.db.ExecContext(ctx, `DELETE FROM telegram_report_sessions WHERE chat_id=$1`, chatID)
		if err != nil {
			return err
		}
		if err := h.answerCallback(cb.ID, "Laporan disimpan."); err != nil {
			return err
		}
		return h.sendMessage(chatID, fmt.Sprintf("Laporan SPJ %s berhasil dikirim dari Telegram. Silakan buka aplikasi Perjadin untuk pemeriksaan lanjutan.", spd), h.mainMenuKeyboard())
	default:
		return h.answerCallback(cb.ID, "Perintah tidak dikenal.")
	}
}

func (h *Handler) handleMenuCallback(ctx context.Context, cb *telegramCallback, userID string) error {
	chatID := cb.Message.Chat.ID
	data := cb.Data
	_ = h.answerCallback(cb.ID, "")

	switch data {
	case "menu:buat_laporan", "menu:input_perjadin":
		return h.startLaporanInput(ctx, chatID)
	case "menu:agenda_pimpinan":
		return h.sendAgendaPimpinanMenu(ctx, chatID)
	case "menu:reports":
		return h.sendPendingTrips(ctx, chatID)
	case "menu:trips":
		return h.sendUserTrips(ctx, chatID, userID)
	case "menu:help":
		return h.sendHelp(ctx, chatID)
	case "menu:main":
		return h.sendMainMenu(ctx, chatID)
	default:
		return h.sendMainMenu(ctx, chatID)
	}
}

func (h *Handler) handlePerjadinCallback(ctx context.Context, cb *telegramCallback, userID string) error {
	chatID := cb.Message.Chat.ID
	data := cb.Data

	if data == "perjadin_cancel" || data == "perjadin_confirm:cancel" {
		_ = h.deleteInputSession(ctx, chatID)
		_ = h.answerCallback(cb.ID, "Pengisian dibatalkan")
		return h.sendMessage(chatID, "❌ Pembuatan laporan perjalanan dinas dibatalkan.", h.mainMenuKeyboard())
	}

	_, draft, exists, err := h.getInputSession(ctx, chatID)
	if err != nil || !exists {
		_ = h.answerCallback(cb.ID, "Sesi tidak ditemukan")
		return h.sendMessage(chatID, "Sesi pembuatan laporan telah kedaluwarsa atau belum dimulai. Silakan mulai dari Menu Utama.", h.mainMenuKeyboard())
	}

	var userName string
	_ = h.db.QueryRowContext(ctx, `SELECT name FROM users WHERE id=$1`, userID).Scan(&userName)

	if strings.HasPrefix(data, "perjadin_prov:") {
		provName := strings.TrimPrefix(data, "perjadin_prov:")
		provMatched, rate, errProv := h.matchProvince(ctx, provName)
		if errProv != nil {
			_ = h.answerCallback(cb.ID, "Provinsi tidak valid")
			return nil
		}
		draft.Province = provMatched
		draft.DailyRate = rate
		_ = h.saveInputSession(ctx, chatID, "awaiting_city", draft)
		_ = h.answerCallback(cb.ID, provMatched)
		msg := fmt.Sprintf("📍 *Provinsi:* %s\n💰 *Tarif SBM Uang Harian:* %s / hari\n\n*Langkah 2/9:* Masukkan nama *Kota / Kabupaten Tujuan*:\nContoh: _Kota Bandung_, _Kab. Sleman_, _Kota Surabaya_", provMatched, formatRupiah(rate))
		return h.sendMessage(chatID, msg, nil)
	}

	if strings.HasPrefix(data, "perjadin_purpose:") {
		val := strings.TrimPrefix(data, "perjadin_purpose:")
		if val == "persiapan" {
			draft.Purpose = "Persiapan dan Pendampingan Kunjungan Kerja"
		} else {
			draft.Purpose = "Koordinasi dan Konsultasi Kunjungan Kerja"
		}
		_ = h.saveInputSession(ctx, chatID, "awaiting_stakeholder", draft)
		_ = h.answerCallback(cb.ID, "Tujuan dipilih")
		return h.sendMessage(chatID, "👥 *Langkah 6/9:* Pilih *Stakeholder Terkait*:\n(Pilih tombol di bawah)", stakeholderKeyboard())
	}

	if strings.HasPrefix(data, "perjadin_sh:") {
		val := strings.TrimPrefix(data, "perjadin_sh:")
		switch val {
		case "criskuntadi":
			draft.Stakeholder = "Cris Kuntadi (Sekretaris Jenderal)"
		case "firmanuddin":
			draft.Stakeholder = "Firmanuddin (Staf Khusus Menteri)"
		case "indra":
			draft.Stakeholder = "Indra (Staf Khusus Menteri)"
		case "arfian":
			draft.Stakeholder = "Arfian (Staf Khusus Menteri)"
		case "herry":
			draft.Stakeholder = "Herry (Staf Khusus Menteri)"
		case "sukrowahab":
			draft.Stakeholder = "Sukro Wahab (Staf Khusus Menteri)"
		case "agung":
			draft.Stakeholder = "Agung (Staf Ahli)"
		case "esty":
			draft.Stakeholder = "Esty (Staf Ahli)"
		case "agus":
			draft.Stakeholder = "Agus (Staf Ahli)"
		default:
			draft.Stakeholder = val
		}
		_ = h.answerCallback(cb.ID, "Stakeholder dipilih")
		p := record.ExtractPimpinan(draft.Stakeholder)
		if len(p.Pendamping) > 0 {
			_ = h.saveInputSession(ctx, chatID, "awaiting_petugas", draft)
			msg := fmt.Sprintf("👥 *Pilih Petugas Pendamping (%s)*:\nSilakan pilih petugas pendamping:", p.Nama)
			return h.sendMessage(chatID, msg, petugasKeyboard(p.Pendamping))
		}
		_ = h.saveInputSession(ctx, chatID, "awaiting_agenda", draft)
		msg := "📝 *Langkah 7/9:* Masukkan *Uraian Laporan Hasil Kegiatan Perjalanan Dinas*:\nContoh: _Telah dilaksanakan pendampingan kunjungan kerja pimpinan dalam rangka koordinasi pelaksanaan program ketenagakerjaan dan dialog dengan stakeholder daerah._"
		return h.sendMessage(chatID, msg, nil)
	}

	if strings.HasPrefix(data, "perjadin_petugas:") {
		val := strings.TrimPrefix(data, "perjadin_petugas:")
		if val == "custom" {
			_ = h.saveInputSession(ctx, chatID, "awaiting_custom_petugas", draft)
			_ = h.answerCallback(cb.ID, "Input manual pendamping")
			msg := "✏️ *Masukkan Nama Petugas Pendamping (Di luar daftar)*:\n\nSilakan ketik nama petugas pendamping langsung pada chat ini (jika lebih dari satu, pisahkan dengan tanda koma):"
			return h.sendMessage(chatID, msg, nil)
		}
		p := record.ExtractPimpinan(draft.Stakeholder)
		if val == "all" {
			draft.PetugasNames = p.Pendamping
		} else {
			draft.PetugasNames = []string{val}
		}
		_ = h.saveInputSession(ctx, chatID, "awaiting_agenda", draft)
		_ = h.answerCallback(cb.ID, "Petugas dipilih")
		msg := fmt.Sprintf("👥 *Petugas Dipilih:* %s\n\n📝 *Langkah 7/9:* Masukkan *Uraian Laporan Hasil Kegiatan Perjalanan Dinas*:\nContoh: _Telah dilaksanakan pendampingan kunjungan kerja pimpinan dalam rangka koordinasi pelaksanaan program ketenagakerjaan dan dialog dengan stakeholder daerah._", strings.Join(draft.PetugasNames, ", "))
		return h.sendMessage(chatID, msg, nil)
	}

	if data == "perjadin_st:skip" {
		draft.LetterNumber = ""
		_ = h.saveInputSession(ctx, chatID, "awaiting_photos", draft)
		_ = h.answerCallback(cb.ID, "Dilewati")
		msg := "📸 *Langkah 9/9:* Unggah *Foto Dokumentasi Kegiatan*\n\n" +
			"Kirimkan foto dokumentasi kegiatan perjalanan dinas Anda langsung melalui chat ini (minimal 1 foto, maksimal 6 foto).\n\n" +
			"Setelah selesai mengirim foto, tekan tombol *Selesai Kirim Foto* di bawah."
		return h.sendMessage(chatID, msg, photosKeyboard())
	}

	if data == "perjadin_photos_done" {
		if len(draft.Photos) == 0 {
			_ = h.answerCallback(cb.ID, "Minimal 1 foto dokumentasi!")
			return h.sendMessage(chatID, "⚠️ Mohon lampirkan minimal 1 foto dokumentasi kegiatan perjalanan dinas Anda sebelum menyelesaikan laporan.\n\nSilakan kirim foto langsung ke chat ini:", photosKeyboard())
		}
		_ = h.saveInputSession(ctx, chatID, "awaiting_confirmation", draft)
		_ = h.answerCallback(cb.ID, "Foto disimpan")
		return h.sendConfirmationSummary(ctx, chatID, draft, userName)
	}

	if data == "perjadin_confirm:yes" {
		_ = h.answerCallback(cb.ID, "Menyimpan...")
		return h.finishPerjadinInput(ctx, chatID, userID)
	}

	_ = h.answerCallback(cb.ID, "Perintah tidak dikenal")
	return nil
}

func (h *Handler) startLaporanInput(ctx context.Context, chatID int64) error {
	draft := PerjadinDraft{}
	if err := h.saveInputSession(ctx, chatID, "awaiting_province", draft); err != nil {
		return err
	}
	msg := "📝 *Pembuatan Laporan Perjalanan Dinas (Langkah 1/9)*\n\n" +
		"Silakan pilih atau ketik *Provinsi Tujuan*:\n" +
		"_(Pilih tombol cepat di bawah atau ketik nama provinsi secara manual)_\n\n" +
		"Ketik /cancel kapan saja untuk membatalkan."
	return h.sendMessage(chatID, msg, provinceQuickKeyboard())
}

func (h *Handler) startPerjadinInput(ctx context.Context, chatID int64) error {
	return h.startLaporanInput(ctx, chatID)
}

func (h *Handler) handlePerjadinInputStep(ctx context.Context, chatID int64, userID, text string) error {
	step, draft, exists, err := h.getInputSession(ctx, chatID)
	if err != nil || !exists {
		return h.sendMainMenu(ctx, chatID)
	}

	var userName string
	_ = h.db.QueryRowContext(ctx, `SELECT name FROM users WHERE id=$1`, userID).Scan(&userName)

	switch step {
	case "awaiting_province":
		provName, rate, errProv := h.matchProvince(ctx, text)
		if errProv != nil {
			return h.sendMessage(chatID, fmt.Sprintf("⚠️ %s.\nSilakan coba ketik nama provinsi yang benar atau pilih dari tombol di bawah:", errProv.Error()), provinceQuickKeyboard())
		}
		draft.Province = provName
		draft.DailyRate = rate
		if err := h.saveInputSession(ctx, chatID, "awaiting_city", draft); err != nil {
			return err
		}
		msg := fmt.Sprintf("📍 *Provinsi:* %s\n💰 *Tarif SBM Uang Harian:* %s / hari\n\n*Langkah 2/9:* Masukkan nama *Kota / Kabupaten Tujuan*:\nContoh: _Kota Bandung_, _Kab. Sleman_, _Kota Surabaya_", provName, formatRupiah(rate))
		return h.sendMessage(chatID, msg, nil)

	case "awaiting_city":
		clean := strings.TrimSpace(text)
		if len(clean) < 2 {
			return h.sendMessage(chatID, "Nama kota/kabupaten terlalu pendek. Masukkan nama kota/kabupaten tujuan:", nil)
		}
		draft.City = clean
		if err := h.saveInputSession(ctx, chatID, "awaiting_start_date", draft); err != nil {
			return err
		}
		msg := "📅 *Langkah 3/9:* Masukkan *Tanggal Mulai Perjalanan Dinas*:\nFormat: `YYYY-MM-DD` atau `DD-MM-YYYY`\nContoh: `2026-11-10` atau `10-11-2026`"
		return h.sendMessage(chatID, msg, nil)

	case "awaiting_start_date":
		parsed, dateStr, errDate := parseFlexibleDate(text)
		if errDate != nil {
			return h.sendMessage(chatID, "⚠️ Format tanggal tidak valid. Mohon masukkan dengan format `YYYY-MM-DD` atau `DD-MM-YYYY`.\nContoh: `2026-11-10`", nil)
		}
		draft.StartDate = dateStr
		if err := h.saveInputSession(ctx, chatID, "awaiting_end_date", draft); err != nil {
			return err
		}
		msg := fmt.Sprintf("📅 *Tanggal Mulai:* %s\n\n*Langkah 4/9:* Masukkan *Tanggal Selesai Perjalanan Dinas*:\nFormat: `YYYY-MM-DD` atau `DD-MM-YYYY`\n_(Tanggal selesai harus sama atau setelah tanggal mulai)_", formatDateID(parsed))
		return h.sendMessage(chatID, msg, nil)

	case "awaiting_end_date":
		endParsed, endDateStr, errDate := parseFlexibleDate(text)
		if errDate != nil {
			return h.sendMessage(chatID, "⚠️ Format tanggal tidak valid. Mohon masukkan dengan format `YYYY-MM-DD` atau `DD-MM-YYYY`.\nContoh: `2026-11-12`", nil)
		}
		startParsed, _ := time.Parse("2006-01-02", draft.StartDate)
		if endParsed.Before(startParsed) {
			return h.sendMessage(chatID, fmt.Sprintf("⚠️ Tanggal selesai (%s) tidak boleh mendahului tanggal mulai (%s). Silakan masukkan kembali tanggal selesai:", formatDateID(endParsed), formatDateID(startParsed)), nil)
		}
		days := int(endParsed.Sub(startParsed).Hours()/24) + 1
		draft.EndDate = endDateStr
		draft.Days = days
		draft.EstimatedCost = float64(days) * draft.DailyRate
		if err := h.saveInputSession(ctx, chatID, "awaiting_purpose", draft); err != nil {
			return err
		}
		msg := fmt.Sprintf("📅 *Durasi:* %s s/d %s (%d Hari)\n💰 *Estimasi Uang Harian:* %s x %d = %s\n\n*Langkah 5/9:* Pilih *Tujuan / Keperluan Perjalanan Dinas*:\n(Pilih tombol di bawah)", formatDateID(startParsed), formatDateID(endParsed), days, formatRupiah(draft.DailyRate), days, formatRupiah(draft.EstimatedCost))
		return h.sendMessage(chatID, msg, purposeKeyboard())

	case "awaiting_purpose":
		norm := strings.ToLower(strings.TrimSpace(text))
		if norm == "1" || strings.Contains(norm, "persiapan") {
			draft.Purpose = "Persiapan dan Pendampingan Kunjungan Kerja"
		} else if norm == "2" || strings.Contains(norm, "koordinasi") || strings.Contains(norm, "konsultasi") {
			draft.Purpose = "Koordinasi dan Konsultasi Kunjungan Kerja"
		} else {
			return h.sendMessage(chatID, "⚠️ Pilihan tidak valid. Silakan pilih tombol atau ketik 1 untuk Persiapan & Pendampingan, 2 untuk Koordinasi & Konsultasi:", purposeKeyboard())
		}
		if err := h.saveInputSession(ctx, chatID, "awaiting_stakeholder", draft); err != nil {
			return err
		}
		return h.sendMessage(chatID, "👥 *Langkah 6/9:* Pilih *Stakeholder Terkait*:\n(Pilih tombol di bawah)", stakeholderKeyboard())

	case "awaiting_stakeholder":
		norm := strings.ToLower(strings.TrimSpace(text))
		switch {
		case norm == "1" || strings.Contains(norm, "cris") || strings.Contains(norm, "sekjen"):
			draft.Stakeholder = "Cris Kuntadi (Sekretaris Jenderal)"
		case norm == "2" || strings.Contains(norm, "firman"):
			draft.Stakeholder = "Firmanuddin (Staf Khusus Menteri)"
		case norm == "3" || strings.Contains(norm, "indra"):
			draft.Stakeholder = "Indra (Staf Khusus Menteri)"
		case norm == "4" || strings.Contains(norm, "arfian"):
			draft.Stakeholder = "Arfian (Staf Khusus Menteri)"
		case norm == "5" || strings.Contains(norm, "herry"):
			draft.Stakeholder = "Herry (Staf Khusus Menteri)"
		case norm == "6" || strings.Contains(norm, "sukro") || strings.Contains(norm, "wahab"):
			draft.Stakeholder = "Sukro Wahab (Staf Khusus Menteri)"
		case norm == "7" || strings.Contains(norm, "agung"):
			draft.Stakeholder = "Agung (Staf Ahli)"
		case norm == "8" || strings.Contains(norm, "esty"):
			draft.Stakeholder = "Esty (Staf Ahli)"
		case norm == "9" || strings.Contains(norm, "agus"):
			draft.Stakeholder = "Agus (Staf Ahli)"
		default:
			if len(text) >= 3 {
				draft.Stakeholder = text
			} else {
				return h.sendMessage(chatID, "⚠️ Pilihan stakeholder tidak valid. Silakan pilih tombol di bawah:", stakeholderKeyboard())
			}
		}
		p := record.ExtractPimpinan(draft.Stakeholder)
		if len(p.Pendamping) > 0 {
			if err := h.saveInputSession(ctx, chatID, "awaiting_petugas", draft); err != nil {
				return err
			}
			msg := fmt.Sprintf("👥 *Pilih Petugas Pendamping (%s)*:\nSilakan pilih petugas pendamping:", p.Nama)
			return h.sendMessage(chatID, msg, petugasKeyboard(p.Pendamping))
		}
		if err := h.saveInputSession(ctx, chatID, "awaiting_agenda", draft); err != nil {
			return err
		}
		return h.sendMessage(chatID, "📝 *Langkah 7/9:* Masukkan *Uraian Laporan Hasil Kegiatan Perjalanan Dinas*:\nContoh: _Telah dilaksanakan pendampingan kunjungan kerja pimpinan dalam rangka koordinasi pelaksanaan program ketenagakerjaan dan dialog dengan stakeholder daerah._", nil)

	case "awaiting_petugas":
		p := record.ExtractPimpinan(draft.Stakeholder)
		norm := strings.ToLower(strings.TrimSpace(text))
		if norm == "semua" || norm == "all" {
			draft.PetugasNames = p.Pendamping
		} else {
			matched := false
			for _, name := range p.Pendamping {
				if strings.Contains(norm, strings.ToLower(name)) {
					draft.PetugasNames = []string{name}
					matched = true
					break
				}
			}
			if !matched {
				draft.PetugasNames = []string{text}
			}
		}
		if err := h.saveInputSession(ctx, chatID, "awaiting_agenda", draft); err != nil {
			return err
		}
		return h.sendMessage(chatID, fmt.Sprintf("👥 *Petugas Dipilih:* %s\n\n📝 *Langkah 7/9:* Masukkan *Uraian Laporan Hasil Kegiatan Perjalanan Dinas*:\nContoh: _Telah dilaksanakan pendampingan kunjungan kerja pimpinan dalam rangka koordinasi pelaksanaan program ketenagakerjaan dan dialog dengan stakeholder daerah._", strings.Join(draft.PetugasNames, ", ")), nil)

	case "awaiting_custom_petugas":
		clean := strings.TrimSpace(text)
		if len(clean) == 0 {
			return h.sendMessage(chatID, "Silakan ketikkan nama petugas pendamping:", nil)
		}
		parts := strings.Split(clean, ",")
		var names []string
		for _, part := range parts {
			t := strings.TrimSpace(part)
			if t != "" {
				names = append(names, t)
			}
		}
		if len(names) == 0 {
			names = []string{clean}
		}
		draft.PetugasNames = names
		if err := h.saveInputSession(ctx, chatID, "awaiting_agenda", draft); err != nil {
			return err
		}
		return h.sendMessage(chatID, fmt.Sprintf("👥 *Petugas Pendamping:* %s\n\n📝 *Langkah 7/9:* Masukkan *Uraian Laporan Hasil Kegiatan Perjalanan Dinas*:\nContoh: _Telah dilaksanakan pendampingan kunjungan kerja pimpinan dalam rangka koordinasi pelaksanaan program ketenagakerjaan dan dialog dengan stakeholder daerah._", strings.Join(draft.PetugasNames, ", ")), nil)

	case "awaiting_agenda":
		clean := strings.TrimSpace(text)
		if len(clean) < 3 {
			return h.sendMessage(chatID, "Uraian laporan terlalu singkat. Jelaskan kegiatan dinas yang telah dilaksanakan:", nil)
		}
		draft.DetailAgenda = clean
		draft.ReportText = clean
		if err := h.saveInputSession(ctx, chatID, "awaiting_letter_number", draft); err != nil {
			return err
		}
		refT, _ := time.Parse("2006-01-02", draft.StartDate)
		if refT.IsZero() {
			refT = time.Now()
		}
		roman := utils.GetRomanMonths()[int(refT.Month())]
		msg := fmt.Sprintf("📄 *Langkah 8/9: Masukkan Nomor Surat Tugas*\n\n"+
			"Sesuai *Tata Naskah Dinas Kemnaker 2026*:\n"+
			"Format baku: `1/ [No. Urut] /UM.06.02/%s/%d`\n\n"+
			"💡 *Tips Cepat:* Anda cukup mengetik *nomor urutnya saja* (contoh: `45`), bot akan otomatis memformatnya menjadi:\n"+
			"👉 `1/ 45 /UM.06.02/%s/%d`\n\n"+
			"_(Atau ketik nomor lengkap, atau tekan tombol Lewati di bawah jika belum ada)_:", roman, refT.Year(), roman, refT.Year())
		return h.sendMessage(chatID, msg, letterNumberKeyboard())

	case "awaiting_letter_number":
		clean := strings.TrimSpace(text)
		if strings.EqualFold(clean, "lewati") || clean == "-" {
			draft.LetterNumber = ""
		} else {
			refT, _ := time.Parse("2006-01-02", draft.StartDate)
			if refT.IsZero() {
				refT = time.Now()
			}
			draft.LetterNumber = formatSuratTugasKemnaker2026(clean, refT)
		}
		if err := h.saveInputSession(ctx, chatID, "awaiting_photos", draft); err != nil {
			return err
		}
		confirmMsg := "⏩ Nomor Surat Tugas dilewati"
		if draft.LetterNumber != "" {
			confirmMsg = fmt.Sprintf("📄 *Nomor Surat Tugas Tersimpan:*\n`%s`", draft.LetterNumber)
		}
		_ = h.sendMessage(chatID, confirmMsg, nil)
		msg := "📸 *Langkah 9/9:* Unggah *Foto Dokumentasi Kegiatan*\n\n" +
			"Kirimkan foto dokumentasi kegiatan perjalanan dinas Anda langsung melalui chat ini (minimal 1 foto, maksimal 6 foto).\n\n" +
			"Setelah selesai mengirim foto, tekan tombol *Selesai Kirim Foto* di bawah."
		return h.sendMessage(chatID, msg, photosKeyboard())

	case "awaiting_photos":
		clean := strings.ToLower(strings.TrimSpace(text))
		if clean == "selesai" || clean == "lanjut" || clean == "ok" || clean == "next" {
			if len(draft.Photos) == 0 {
				return h.sendMessage(chatID, "⚠️ Mohon lampirkan minimal 1 foto dokumentasi kegiatan perjalanan dinas Anda sebelum menyelesaikan laporan.\n\nSilakan kirim foto langsung ke chat ini:", photosKeyboard())
			}
			if err := h.saveInputSession(ctx, chatID, "awaiting_confirmation", draft); err != nil {
				return err
			}
			return h.sendConfirmationSummary(ctx, chatID, draft, userName)
		}
		return h.sendMessage(chatID, fmt.Sprintf("📸 Foto terkumpul: %d foto.\n\nSilakan kirim foto dokumentasi kegiatan langsung ke chat ini (minimal 1, maksimal 6 foto), atau tekan tombol *Selesai Kirim Foto* di bawah jika sudah selesai:", len(draft.Photos)), photosKeyboard())

	case "awaiting_confirmation":
		clean := strings.ToLower(strings.TrimSpace(text))
		if clean == "ya" || clean == "simpan" || clean == "setuju" || clean == "ok" {
			return h.finishPerjadinInput(ctx, chatID, userID)
		} else if clean == "batal" || clean == "tidak" {
			_ = h.deleteInputSession(ctx, chatID)
			return h.sendMessage(chatID, "❌ Pembuatan laporan perjalanan dinas dibatalkan.", h.mainMenuKeyboard())
		}
		return h.sendConfirmationSummary(ctx, chatID, draft, userName)
	}

	return nil
}

func (h *Handler) sendConfirmationSummary(ctx context.Context, chatID int64, draft PerjadinDraft, userName string) error {
	startT, _ := time.Parse("2006-01-02", draft.StartDate)
	endT, _ := time.Parse("2006-01-02", draft.EndDate)

	letter := draft.LetterNumber
	if strings.TrimSpace(letter) == "" {
		letter = "(Belum Ada / Dilewati)"
	}

	petugasStr := userName
	if len(draft.PetugasNames) > 0 {
		petugasStr = strings.Join(draft.PetugasNames, ", ")
	}

	msg := fmt.Sprintf(
		"📋 *RINGKASAN LAPORAN PERJALANAN DINAS*\n━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
			"👤 *Petugas/Pendamping:* %s\n"+
			"📍 *Tujuan:* %s, %s\n"+
			"📅 *Waktu:* %s s/d %s (%d Hari)\n"+
			"🎯 *Keperluan:* %s\n"+
			"👥 *Stakeholder:* %s\n"+
			"📝 *Uraian Laporan Kegiatan:* %s\n"+
			"📄 *No. Surat Tugas:* %s\n"+
			"📸 *Foto Terlampir:* %d foto dokumentasi\n"+
			"💰 *Estimasi SBM Uang Harian:* %s x %d hari = *%s*\n"+
			"━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
			"Laporan kegiatan ini akan langsung disimpan ke sistem dan berstatus *Selesai* (Completed).\n\n"+
			"Apakah Anda yakin ingin menyimpan dan mengirimkan laporan ini?",
		petugasStr,
		draft.City,
		draft.Province,
		formatDateID(startT),
		formatDateID(endT),
		draft.Days,
		draft.Purpose,
		draft.Stakeholder,
		draft.DetailAgenda,
		letter,
		len(draft.Photos),
		formatRupiah(draft.DailyRate),
		draft.Days,
		formatRupiah(draft.EstimatedCost),
	)

	return h.sendMessage(chatID, msg, confirmationKeyboard())
}

func (h *Handler) finishPerjadinInput(ctx context.Context, chatID int64, userID string) error {
	step, draft, exists, err := h.getInputSession(ctx, chatID)
	if err != nil || !exists {
		return h.sendMessage(chatID, "Sesi laporan tidak ditemukan. Silakan mulai kembali dari Menu Utama.", h.mainMenuKeyboard())
	}
	if step != "awaiting_confirmation" {
		return h.sendMessage(chatID, "Data laporan belum lengkap. Silakan lengkapi langkah pengisian terlebih dahulu.", nil)
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return h.sendMessage(chatID, "Gagal memproses ID pengguna.", h.mainMenuKeyboard())
	}

	startT, errStart := time.Parse("2006-01-02", draft.StartDate)
	endT, errEnd := time.Parse("2006-01-02", draft.EndDate)
	if errStart != nil || errEnd != nil {
		return h.sendMessage(chatID, "Format tanggal pada draft tidak valid. Silakan ulangi pengisian.", h.mainMenuKeyboard())
	}

	recordID := uuid.New()
	locID := uuid.New()
	now := time.Now()

	photosJSON, errPhotos := json.Marshal(draft.Photos)
	if errPhotos != nil || len(draft.Photos) == 0 {
		photosJSON = []byte("[]")
	}

	reportText := draft.ReportText
	if strings.TrimSpace(reportText) == "" {
		reportText = draft.DetailAgenda
	}

	rec := models.TravelRecord{
		Base: models.Base{
			ID:        recordID,
			CreatedAt: now,
			UpdatedAt: now,
		},
		EmployeeID:       userUUID,
		CreatorID:        userUUID,
		Type:             "Luar Kota",
		Location:         draft.City,
		Province:         draft.Province,
		StartDate:        startT,
		EndDate:          endT,
		Purpose:          draft.Purpose,
		Stakeholder:      draft.Stakeholder,
		Agenda:           draft.DetailAgenda,
		SuratTugasNumber: draft.LetterNumber,
		TotalCost:        draft.EstimatedCost,
		Status:           "Draft",
		ReportStatus:     "Completed",
		Report: &models.TravelReport{
			TravelRecordID: recordID,
			SubmittedAt:    now,
			Text:           reportText,
			Files:          photosJSON,
		},
		Locations: []models.TravelLocation{
			{
				Base: models.Base{
					ID:        locID,
					CreatedAt: now,
					UpdatedAt: now,
				},
				TravelRecordID: recordID,
				Location:       draft.City,
				Province:       draft.Province,
				StartDate:      startT,
				EndDate:        endT,
			},
		},
	}
	if strings.TrimSpace(draft.LetterNumber) != "" {
		rec.SuratTugasDate = now
	}
	if draft.DailyRate > 0 {
		rec.Cost = &models.TravelCost{
			TravelRecordID:     recordID,
			DailyAllowanceDays: draft.Days,
			DailyAllowanceRate: draft.DailyRate,
		}
	}

	if h.recordSvc == nil {
		return errors.New("record service belum diinisialisasi")
	}

	var employeeIDs []uuid.UUID
	for _, pName := range draft.PetugasNames {
		var eid uuid.UUID
		errLookup := h.db.QueryRowContext(ctx, `SELECT id FROM users WHERE LOWER(name) = LOWER($1) OR LOWER(name) LIKE LOWER($1 || '%') LIMIT 1`, pName).Scan(&eid)
		if errLookup == nil && eid != uuid.Nil {
			employeeIDs = append(employeeIDs, eid)
		}
	}

	if len(employeeIDs) > 1 {
		rec.EmployeeIDs = employeeIDs
		batch := make([]*models.TravelRecord, 0, len(employeeIDs))
		for _, eid := range employeeIDs {
			nr := rec
			nr.ID = uuid.Nil
			nr.EmployeeID = eid
			batch = append(batch, &nr)
		}
		if err := h.recordSvc.CreateRecordsBulk(ctx, batch); err != nil {
			errLower := strings.ToLower(err.Error())
			if strings.Contains(errLower, "already assigned") || strings.Contains(errLower, "overlap") {
				return h.sendMessage(chatID, fmt.Sprintf("⚠️ *Laporan Gagal Disimpan (Jadwal Bentrok)*:\nSalah satu petugas memiliki jadwal dinas aktif pada rentang tanggal %s s/d %s.\n\nKetik `/cancel` untuk membatalkan atau periksa kembali riwayat jadwal Anda.", formatDateID(startT), formatDateID(endT)), nil)
			}
			return h.sendMessage(chatID, fmt.Sprintf("⚠️ Gagal menyimpan laporan: %s", err.Error()), h.mainMenuKeyboard())
		}
		rec.SPDNumber = batch[0].SPDNumber
	} else {
		if len(employeeIDs) == 1 {
			rec.EmployeeID = employeeIDs[0]
		}
		if err := h.recordSvc.CreateRecord(ctx, &rec); err != nil {
			errLower := strings.ToLower(err.Error())
			if strings.Contains(errLower, "already assigned") || strings.Contains(errLower, "overlap") {
				return h.sendMessage(chatID, fmt.Sprintf("⚠️ *Laporan Gagal Disimpan (Jadwal Bentrok)*:\nAnda atau petugas yang dipilih sudah memiliki agenda dinas aktif pada rentang tanggal %s s/d %s.\n\nKetik `/cancel` untuk membatalkan atau periksa kembali riwayat jadwal Anda.", formatDateID(startT), formatDateID(endT)), nil)
			}
			return h.sendMessage(chatID, fmt.Sprintf("⚠️ Gagal menyimpan laporan: %s", err.Error()), h.mainMenuKeyboard())
		}
	}

	// Ensure travel_records report_status is Completed and insert/update travel_reports
	_, _ = h.db.ExecContext(ctx, `UPDATE travel_records SET report_status='Completed', updated_at=NOW() WHERE spd_number=$1`, rec.SPDNumber)
	_, _ = h.db.ExecContext(ctx, `
		INSERT INTO travel_reports (travel_record_id, text, submitted_at, files)
		SELECT id, $2, NOW(), $3::jsonb
		FROM travel_records
		WHERE spd_number = $1 AND deleted_at IS NULL
		ON CONFLICT (travel_record_id) DO UPDATE SET
			text = EXCLUDED.text,
			submitted_at = EXCLUDED.submitted_at,
			files = EXCLUDED.files
	`, rec.SPDNumber, reportText, string(photosJSON))

	_ = h.deleteInputSession(ctx, chatID)

	var successButtons []inlineButton
	successButtons = append(successButtons, inlineButton{Text: "📋 Menu Utama", CallbackData: "menu:main"})
	if h.appURL != "" {
		successButtons = append(successButtons, inlineButton{Text: "🌐 Buka Laporan di Web", URL: h.appURL + "/dashboard/laporan"})
	}

	successMsg := fmt.Sprintf(
		"🎉 *Laporan Perjalanan Dinas Berhasil Disimpan & Dikirim!*\n━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
			"🆔 *Nomor SPD:* `%s`\n"+
			"📍 *Tujuan:* %s, %s\n"+
			"📅 *Tanggal:* %s s/d %s (%d Hari)\n"+
			"📸 *Dokumentasi:* %d foto tersimpan\n"+
			"💰 *Estimasi Uang Harian:* %s\n"+
			"━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
			"Laporan kegiatan perjalanan dinas Anda telah berhasil disimpan dengan status *Selesai* (Completed) dan dapat dilihat di menu *Laporan* pada Aplikasi SiNurdin.",
		rec.SPDNumber,
		draft.City,
		draft.Province,
		formatDateID(startT),
		formatDateID(endT),
		draft.Days,
		len(draft.Photos),
		formatRupiah(draft.EstimatedCost),
	)

	return h.sendMessage(chatID, successMsg, &inlineKeyboard{InlineKeyboard: [][]inlineButton{successButtons}})
}

func (h *Handler) sendUserTrips(ctx context.Context, chatID int64, userID string) error {
	rows, err := h.db.QueryContext(ctx, `
		SELECT COALESCE(spd_number, '-'), COALESCE(location, '-'), COALESCE(province, '-'), start_date, end_date, COALESCE(status, 'Draft'), COALESCE(report_status, 'Pending')
		FROM travel_records
		WHERE employee_id = $1 AND deleted_at IS NULL
		ORDER BY start_date DESC
		LIMIT 5
	`, userID)
	if err != nil {
		return err
	}
	defer rows.Close()

	var lines []string
	idx := 1
	for rows.Next() {
		var spd, loc, prov, status, reportStatus string
		var start, end sql.NullTime
		if err := rows.Scan(&spd, &loc, &prov, &start, &end, &status, &reportStatus); err != nil {
			return err
		}
		statusBadge := "📝 [Draft]"
		switch status {
		case "Approved":
			statusBadge = "✅ [Disetujui]"
		case "Pending":
			statusBadge = "⏳ [Menunggu]"
		case "Rejected":
			statusBadge = "❌ [Ditolak]"
		case "Revised":
			statusBadge = "🔄 [Revisi]"
		}
		reportBadge := "📋 [Laporan: Belum]"
		if reportStatus == "Completed" || reportStatus == "Submitted" {
			reportBadge = "✅ [Laporan: Selesai]"
		}
		startStr := "-"
		endStr := "-"
		if start.Valid {
			startStr = formatDateID(start.Time)
		}
		if end.Valid {
			endStr = formatDateID(end.Time)
		}
		lines = append(lines, fmt.Sprintf("%d. *%s* %s %s\n   📍 %s, %s\n   📅 %s s/d %s", idx, spd, statusBadge, reportBadge, loc, prov, startStr, endStr))
		idx++
	}
	if len(lines) == 0 {
		return h.sendMessage(chatID, "📅 Anda belum memiliki riwayat perjalanan dinas.", h.mainMenuKeyboard())
	}
	msg := "📅 *Riwayat Perjalanan & Laporan Dinas Terakhir:*\n━━━━━━━━━━━━━━━━━━━━━━━━━\n" + strings.Join(lines, "\n\n") + "\n━━━━━━━━━━━━━━━━━━━━━━━━━"
	return h.sendMessage(chatID, msg, h.mainMenuKeyboard())
}

func (h *Handler) sendHelp(ctx context.Context, chatID int64) error {
	msg := "❓ *Panduan & Bantuan Chatbot SiNurdin*\n━━━━━━━━━━━━━━━━━━━━━━━━━\n" +
		"Bot ini terhubung langsung dengan sistem Aplikasi Perjalanan Dinas (SiNurdin) Kemnaker RI.\n\n" +
		"📝 *Pembuatan Laporan Perjalanan Dinas:*\n" +
		"Tekan tombol *Buat Laporan Perjalanan Dinas* pada Menu Utama dan ikuti langkah pengisian data kegiatan dinas Anda (Provinsi, Kota, Tanggal, Keperluan, Stakeholder, Uraian Laporan Kegiatan, No. Surat Tugas, dan lampiran Foto Dokumentasi).\n\n" +
		"📸 *Foto Dokumentasi:*\n" +
		"Di tahap akhir pengisian laporan, kirimkan foto dokumentasi kegiatan langsung melalui chat ini (minimal 1, maksimal 6 foto), lalu tekan tombol *Selesai Kirim Foto*.\n\n" +
		"📅 *Agenda Pimpinan:*\n" +
		"Tekan tombol *Agenda Pimpinan* atau ketik `/agenda` untuk melihat jadwal dan agenda perjalanan dinas pimpinan (Sekjen, Stafsus, Staf Ahli) beserta petugas pendamping protokol yang bertugas.\n\n" +
		"📋 *Riwayat Laporan:*\n" +
		"Lihat 5 perjalanan dinas terbaru Anda beserta status laporan dan persetujuannya.\n\n" +
		"❌ *Batalkan Pengisian:*\n" +
		"Kapan pun Anda sedang mengisi data, ketik `/cancel` untuk membatalkan pengisian dan kembali ke menu utama.\n\n" +
		"Hubungi Admin Protokol jika terdapat kendala akun atau pertanyaan lebih lanjut."
	return h.sendMessage(chatID, msg, h.mainMenuKeyboard())
}

func (h *Handler) mainMenuKeyboard() *inlineKeyboard {
	return &inlineKeyboard{
		InlineKeyboard: [][]inlineButton{
			{{Text: "📝 Buat Laporan Perjalanan Dinas", CallbackData: "menu:buat_laporan"}},
			{
				{Text: "📅 Agenda Pimpinan", CallbackData: "menu:agenda_pimpinan"},
				{Text: "📋 Riwayat Laporan", CallbackData: "menu:trips"},
			},
			{
				{Text: "❓ Panduan & Bantuan", CallbackData: "menu:help"},
			},
		},
	}
}

func agendaPimpinanKeyboard() *inlineKeyboard {
	return &inlineKeyboard{
		InlineKeyboard: [][]inlineButton{
			{
				{Text: "👤 Cris Kuntadi (Sekjen)", CallbackData: "agenda_p:cris"},
			},
			{
				{Text: "👤 Firmanuddin (Stafsus)", CallbackData: "agenda_p:firman"},
				{Text: "👤 Indra (Stafsus)", CallbackData: "agenda_p:indra"},
			},
			{
				{Text: "👤 Arfian (Stafsus)", CallbackData: "agenda_p:arfian"},
				{Text: "👤 Herry (Stafsus)", CallbackData: "agenda_p:herry"},
			},
			{
				{Text: "👤 Sukro Wahab (Stafsus)", CallbackData: "agenda_p:sukro"},
			},
			{
				{Text: "👤 Agung (Staf Ahli)", CallbackData: "agenda_p:agung"},
				{Text: "👤 Esty (Staf Ahli)", CallbackData: "agenda_p:esty"},
			},
			{
				{Text: "👤 Agus (Staf Ahli)", CallbackData: "agenda_p:agus"},
			},
			{
				{Text: "📋 Semua Agenda Aktif", CallbackData: "agenda_p:all"},
			},
			{
				{Text: "⬅️ Menu Utama", CallbackData: "menu:main"},
			},
		},
	}
}

func (h *Handler) sendAgendaPimpinanMenu(ctx context.Context, chatID int64) error {
	msg := "📅 *Menu Agenda Pimpinan Kemnaker RI*\n━━━━━━━━━━━━━━━━━━━━━━━━━\n" +
		"Silakan pilih Pimpinan di bawah untuk melihat jadwal penugasan dan agenda kegiatan dinas:"
	return h.sendMessage(chatID, msg, agendaPimpinanKeyboard())
}

func (h *Handler) handleAgendaCallback(ctx context.Context, cb *telegramCallback) error {
	chatID := cb.Message.Chat.ID
	data := cb.Data
	_ = h.answerCallback(cb.ID, "")

	if data == "agenda_p:menu" {
		return h.sendAgendaPimpinanMenu(ctx, chatID)
	}

	filter := strings.TrimPrefix(data, "agenda_p:")
	return h.sendStakeholderAgenda(ctx, chatID, filter)
}

func (h *Handler) sendStakeholderAgenda(ctx context.Context, chatID int64, filter string) error {
	query := `
		SELECT 
			r.id,
			COALESCE(r.spd_number, '-'),
			COALESCE(r.stakeholder, '-'),
			COALESCE(r.location, '-'),
			COALESCE(r.province, '-'),
			r.start_date,
			r.end_date,
			COALESCE(r.purpose, ''),
			COALESCE(r.agenda, ''),
			COALESCE(r.surat_tugas_number, '-'),
			COALESCE(r.status, 'Draft'),
			COALESCE(r.report_status, 'Pending'),
			COALESCE(u.name, 'Petugas')
		FROM travel_records r
		LEFT JOIN users u ON u.id = r.employee_id
		WHERE r.deleted_at IS NULL AND r.stakeholder IS NOT NULL AND TRIM(r.stakeholder) <> ''
		ORDER BY r.start_date DESC, r.created_at DESC
		LIMIT 50
	`
	rows, err := h.db.QueryContext(ctx, query)
	if err != nil {
		return h.sendMessage(chatID, "Gagal mengambil data agenda: "+err.Error(), h.mainMenuKeyboard())
	}
	defer rows.Close()

	type agendaEntry struct {
		spd          string
		stakeholder  string
		location     string
		province     string
		startDate    time.Time
		endDate      time.Time
		purpose      string
		agenda       string
		suratTugas   string
		status       string
		reportStatus string
		petugas      []string
	}

	entries := make(map[string]*agendaEntry)
	var order []string

	for rows.Next() {
		var id uuid.UUID
		var spd, sh, loc, prov, purp, ag, st, stat, repStat, petName string
		var sDate, eDate time.Time
		if err := rows.Scan(&id, &spd, &sh, &loc, &prov, &sDate, &eDate, &purp, &ag, &st, &stat, &repStat, &petName); err != nil {
			continue
		}
		key := spd
		if key == "" || key == "-" {
			key = id.String()
		}
		if existing, ok := entries[key]; ok {
			found := false
			for _, p := range existing.petugas {
				if p == petName {
					found = true
					break
				}
			}
			if !found && petName != "" {
				existing.petugas = append(existing.petugas, petName)
			}
		} else {
			entries[key] = &agendaEntry{
				spd:          spd,
				stakeholder:  sh,
				location:     loc,
				province:     prov,
				startDate:    sDate,
				endDate:      eDate,
				purpose:      purp,
				agenda:       ag,
				suratTugas:   st,
				status:       stat,
				reportStatus: repStat,
				petugas:      []string{petName},
			}
			order = append(order, key)
		}
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Filter entries
	var matched []*agendaEntry
	fLower := strings.ToLower(filter)

	for _, k := range order {
		item := entries[k]
		if fLower == "all" {
			matched = append(matched, item)
		} else if strings.Contains(strings.ToLower(item.stakeholder), fLower) {
			matched = append(matched, item)
		}
	}

	// Pimpinan info header if single filter
	var headerText string
	if fLower != "all" {
		p := record.ExtractPimpinan(filter)
		pendampingStr := strings.Join(p.Pendamping, ", ")
		if pendampingStr == "" {
			pendampingStr = "-"
		}
		headerText = fmt.Sprintf("👤 *%s* (%s)\n👥 *Pendamping Resmi:* %s\n━━━━━━━━━━━━━━━━━━━━━━━━━\n", p.Nama, p.Jabatan, pendampingStr)
	} else {
		headerText = "📋 *SEMUA AGENDA PERJALANAN DINAS PIMPINAN*\n━━━━━━━━━━━━━━━━━━━━━━━━━\n"
	}

	if len(matched) == 0 {
		msg := headerText + "ℹ️ Belum ada agenda perjalanan dinas tercatat saat ini."
		navKeyboard := &inlineKeyboard{
			InlineKeyboard: [][]inlineButton{
				{{Text: "🔄 Pilih Pimpinan Lain", CallbackData: "agenda_p:menu"}},
				{{Text: "📋 Menu Utama", CallbackData: "menu:main"}},
			},
		}
		return h.sendMessage(chatID, msg, navKeyboard)
	}

	var itemsText []string
	for idx, item := range matched {
		if idx >= 6 {
			break
		}
		startDay := time.Date(item.startDate.Year(), item.startDate.Month(), item.startDate.Day(), 0, 0, 0, 0, item.startDate.Location())
		endDay := time.Date(item.endDate.Year(), item.endDate.Month(), item.endDate.Day(), 23, 59, 59, 0, item.endDate.Location())

		badge := "⚪ Selesai"
		if today.Before(startDay) {
			badge = "🟡 Akan Datang"
		} else if !today.After(endDay) {
			badge = "🟢 Berlangsung"
		}

		days := int(item.endDate.Sub(item.startDate).Hours()/24) + 1
		if days < 1 {
			days = 1
		}

		agendaDetail := item.agenda
		if agendaDetail == "" {
			agendaDetail = item.purpose
		}
		if len(agendaDetail) > 100 {
			agendaDetail = agendaDetail[:97] + "..."
		}

		petugasStr := strings.Join(item.petugas, ", ")
		if petugasStr == "" {
			petugasStr = "-"
		}

		stStr := item.suratTugas
		if stStr == "" || stStr == "-" {
			stStr = "(Belum ada)"
		}

		entry := fmt.Sprintf(
			"%d. 📍 *%s, %s* [%s]\n"+
				"   👤 *Pimpinan:* %s\n"+
				"   📅 %s s/d %s (%d Hari)\n"+
				"   📝 *Agenda:* %s\n"+
				"   👥 *Petugas:* %s\n"+
				"   📄 *SPD:* `%s` | *ST:* `%s`",
			idx+1,
			item.location, item.province, badge,
			item.stakeholder,
			formatDateID(item.startDate), formatDateID(item.endDate), days,
			agendaDetail,
			petugasStr,
			item.spd, stStr,
		)
		itemsText = append(itemsText, entry)
	}

	footer := ""
	if h.appURL != "" {
		footer = fmt.Sprintf("\n━━━━━━━━━━━━━━━━━━━━━━━━━\n🌐 Buka di Web: %s/dashboard/agenda-pimpinan", h.appURL)
	}

	msg := headerText + strings.Join(itemsText, "\n\n") + footer

	navButtons := []inlineButton{
		{Text: "🔄 Pilih Pimpinan Lain", CallbackData: "agenda_p:menu"},
		{Text: "📋 Menu Utama", CallbackData: "menu:main"},
	}
	var keyboardRows [][]inlineButton
	keyboardRows = append(keyboardRows, navButtons)
	if h.appURL != "" {
		keyboardRows = append(keyboardRows, []inlineButton{
			{Text: "🌐 Buka Agenda di Web", URL: h.appURL + "/dashboard/agenda-pimpinan"},
		})
	}

	return h.sendMessage(chatID, msg, &inlineKeyboard{InlineKeyboard: keyboardRows})
}

func (h *Handler) sendMainMenu(ctx context.Context, chatID int64) error {
	var name string
	err := h.db.QueryRowContext(ctx, `
		SELECT COALESCE(u.name, 'Pegawai')
		FROM telegram_accounts ta
		JOIN users u ON u.id = ta.user_id
		WHERE ta.chat_id = $1
	`, chatID).Scan(&name)
	if err != nil {
		name = "Pegawai"
	}
	msg := fmt.Sprintf(
		"📋 *Menu Utama SiNurdin Kemnaker RI*\n\nHalo *%s*! Silakan pilih layanan pembuatan laporan atau riwayat perjalanan dinas Anda:",
		name,
	)
	return h.sendMessage(chatID, msg, h.mainMenuKeyboard())
}

func provinceQuickKeyboard() *inlineKeyboard {
	return &inlineKeyboard{
		InlineKeyboard: [][]inlineButton{
			{
				{Text: "DKI Jakarta", CallbackData: "perjadin_prov:DKI Jakarta"},
				{Text: "Jawa Barat", CallbackData: "perjadin_prov:Jawa Barat"},
				{Text: "Jawa Tengah", CallbackData: "perjadin_prov:Jawa Tengah"},
			},
			{
				{Text: "Jawa Timur", CallbackData: "perjadin_prov:Jawa Timur"},
				{Text: "Banten", CallbackData: "perjadin_prov:Banten"},
				{Text: "DI Yogyakarta", CallbackData: "perjadin_prov:DI Yogyakarta"},
			},
			{
				{Text: "Bali", CallbackData: "perjadin_prov:Bali"},
				{Text: "Sumatra Utara", CallbackData: "perjadin_prov:Sumatra Utara"},
				{Text: "Sulawesi Selatan", CallbackData: "perjadin_prov:Sulawesi Selatan"},
			},
			{
				{Text: "❌ Batal", CallbackData: "perjadin_cancel"},
			},
		},
	}
}

func purposeKeyboard() *inlineKeyboard {
	return &inlineKeyboard{
		InlineKeyboard: [][]inlineButton{
			{{Text: "1️⃣ Persiapan & Pendampingan", CallbackData: "perjadin_purpose:persiapan"}},
			{{Text: "2️⃣ Koordinasi & Konsultasi", CallbackData: "perjadin_purpose:koordinasi"}},
			{{Text: "❌ Batal", CallbackData: "perjadin_cancel"}},
		},
	}
}

func stakeholderKeyboard() *inlineKeyboard {
	return &inlineKeyboard{
		InlineKeyboard: [][]inlineButton{
			{{Text: "Cris Kuntadi (Sekjen)", CallbackData: "perjadin_sh:criskuntadi"}},
			{{Text: "Firmanuddin (Stafsus)", CallbackData: "perjadin_sh:firmanuddin"}},
			{{Text: "Indra (Stafsus)", CallbackData: "perjadin_sh:indra"}},
			{{Text: "Arfian (Stafsus)", CallbackData: "perjadin_sh:arfian"}},
			{{Text: "Herry (Stafsus)", CallbackData: "perjadin_sh:herry"}},
			{{Text: "Sukro Wahab (Stafsus)", CallbackData: "perjadin_sh:sukrowahab"}},
			{{Text: "Agung (Staf Ahli)", CallbackData: "perjadin_sh:agung"}},
			{{Text: "Esty (Staf Ahli)", CallbackData: "perjadin_sh:esty"}},
			{{Text: "Agus (Staf Ahli)", CallbackData: "perjadin_sh:agus"}},
			{{Text: "❌ Batal", CallbackData: "perjadin_cancel"}},
		},
	}
}

func petugasKeyboard(pendampings []string) *inlineKeyboard {
	var rows [][]inlineButton
	for _, p := range pendampings {
		rows = append(rows, []inlineButton{
			{Text: fmt.Sprintf("👤 %s", p), CallbackData: "perjadin_petugas:" + p},
		})
	}
	if len(pendampings) > 1 {
		rows = append(rows, []inlineButton{
			{Text: fmt.Sprintf("👥 Semua (%s)", strings.Join(pendampings, ", ")), CallbackData: "perjadin_petugas:all"},
		})
	}
	rows = append(rows, []inlineButton{
		{Text: "✏️ Pendamping Lainnya (Di luar daftar)", CallbackData: "perjadin_petugas:custom"},
	})
	rows = append(rows, []inlineButton{
		{Text: "❌ Batal", CallbackData: "perjadin_cancel"},
	})
	return &inlineKeyboard{InlineKeyboard: rows}
}

func letterNumberKeyboard() *inlineKeyboard {
	return &inlineKeyboard{
		InlineKeyboard: [][]inlineButton{
			{{Text: "⏩ Lewati / Belum Ada", CallbackData: "perjadin_st:skip"}},
			{{Text: "❌ Batal", CallbackData: "perjadin_cancel"}},
		},
	}
}

func photosKeyboard() *inlineKeyboard {
	return &inlineKeyboard{
		InlineKeyboard: [][]inlineButton{
			{{Text: "✅ Selesai Kirim Foto", CallbackData: "perjadin_photos_done"}},
			{{Text: "❌ Batal", CallbackData: "perjadin_cancel"}},
		},
	}
}

func formatSuratTugasKemnaker2026(input string, refDate time.Time) string {
	clean := strings.TrimSpace(input)
	if clean == "" || strings.EqualFold(clean, "lewati") || clean == "-" {
		return ""
	}
	if strings.Contains(clean, "/UM.06.02/") {
		return clean
	}

	if refDate.IsZero() {
		refDate = time.Now()
	}
	bulanRomawi := utils.GetRomanMonths()[int(refDate.Month())]
	tahun := refDate.Year()
	if tahun < 2020 {
		tahun = 2026
	}

	// Check if only digits e.g. "45"
	isDigits := true
	for _, r := range clean {
		if r < '0' || r > '9' {
			isDigits = false
			break
		}
	}
	if isDigits {
		return fmt.Sprintf("1/ %s /UM.06.02/%s/%d", clean, bulanRomawi, tahun)
	}

	// Check if user prefixed with "1/" e.g. "1/ 45"
	clean = strings.TrimPrefix(clean, "1/")
	clean = strings.TrimPrefix(clean, "1 /")
	clean = strings.TrimSpace(clean)

	isDigits = true
	for _, r := range clean {
		if r < '0' || r > '9' {
			isDigits = false
			break
		}
	}
	if isDigits && len(clean) > 0 {
		return fmt.Sprintf("1/ %s /UM.06.02/%s/%d", clean, bulanRomawi, tahun)
	}

	// Fallback format
	return fmt.Sprintf("1/ %s /UM.06.02/%s/%d", clean, bulanRomawi, tahun)
}

func confirmationKeyboard() *inlineKeyboard {
	return &inlineKeyboard{
		InlineKeyboard: [][]inlineButton{
			{{Text: "✅ Ya, Simpan & Kirim Laporan", CallbackData: "perjadin_confirm:yes"}},
			{{Text: "❌ Batalkan", CallbackData: "perjadin_confirm:cancel"}},
		},
	}
}

func (h *Handler) handleReportText(ctx context.Context, chatID int64, userID, text string) error {
	var recordID uuid.UUID
	var state string
	err := h.db.QueryRowContext(ctx, `SELECT s.travel_record_id,s.state FROM telegram_report_sessions s JOIN travel_records r ON r.id=s.travel_record_id WHERE s.chat_id=$1 AND r.employee_id=$2 AND r.deleted_at IS NULL`, chatID, userID).Scan(&recordID, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return h.sendMessage(chatID, "Pesan diterima. Untuk mengisi laporan, buka pesan pengingat dan tekan tombol Buat Laporan.", h.mainMenuKeyboard())
	}
	if err != nil {
		return err
	}
	if state != "awaiting_text" {
		if strings.EqualFold(text, "/finish") || strings.EqualFold(text, "selesai") {
			return h.finalizeFromText(ctx, chatID, recordID)
		}
		return h.sendMessage(chatID, "Uraian sudah tersimpan. Kirim foto dokumentasi kegiatan, atau tekan tombol Selesai jika tidak ada foto.", h.finishKeyboard(recordID))
	}
	if len([]rune(text)) > 10000 {
		return h.sendMessage(chatID, "Uraian terlalu panjang. Maksimal 10.000 karakter. Silakan kirim versi yang lebih singkat.", nil)
	}
	_, err = h.db.ExecContext(ctx, `INSERT INTO travel_reports(travel_record_id,text,files) VALUES($1,$2,'[]'::jsonb) ON CONFLICT(travel_record_id) DO UPDATE SET text=EXCLUDED.text`, recordID, text)
	if err != nil {
		return err
	}
	_, err = h.db.ExecContext(ctx, `UPDATE travel_records SET report_status='Draft',updated_at=NOW() WHERE id=$1 AND employee_id=$2`, recordID, userID)
	if err != nil {
		return err
	}
	_, err = h.db.ExecContext(ctx, `UPDATE telegram_report_sessions SET state='awaiting_photos',updated_at=NOW() WHERE chat_id=$1`, chatID)
	if err != nil {
		return err
	}
	return h.sendMessage(chatID, "Uraian laporan tersimpan sebagai draf. Kirim foto dokumentasi kegiatan (maksimal 6 foto). Jika tidak ada foto, tekan Selesai.", h.finishKeyboard(recordID))
}

func (h *Handler) handlePhoto(ctx context.Context, m *telegramMessage) error {
	var userID string
	if err := h.db.QueryRowContext(ctx, `SELECT user_id::text FROM telegram_accounts WHERE chat_id=$1`, m.Chat.ID).Scan(&userID); err != nil {
		return h.sendMessage(m.Chat.ID, "Akun Telegram belum terhubung. Kirim /start terlebih dahulu.", nil)
	}

	// 1. Check if user is in Perjadin wizard (awaiting_photos)
	step, draft, hasInputSession, errInput := h.getInputSession(ctx, m.Chat.ID)
	if errInput == nil && hasInputSession && step == "awaiting_photos" {
		if len(draft.Photos) >= 6 {
			return h.sendMessage(m.Chat.ID, "⚠️ Maksimal 6 foto dokumentasi telah tercapai.\n\nSilakan tekan tombol *Selesai Kirim Foto* di bawah untuk melanjutkan.", photosKeyboard())
		}
		photo := m.Photo[len(m.Photo)-1]
		path, err := h.downloadPhoto(photo.FileID)
		if err != nil {
			return h.sendMessage(m.Chat.ID, "⚠️ Foto gagal diunduh atau disimpan. Silakan coba kirim ulang foto Anda.", photosKeyboard())
		}
		draft.Photos = append(draft.Photos, ReportPhoto{
			Name:      filepath.Base(path),
			Type:      "image/jpeg",
			Path:      path,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
		if err := h.saveInputSession(ctx, m.Chat.ID, "awaiting_photos", draft); err != nil {
			return err
		}
		return h.sendMessage(m.Chat.ID, fmt.Sprintf("📸 Foto dokumentasi tersimpan (%d/6).\n\nKirim foto dokumentasi berikutnya atau tekan tombol *Selesai Kirim Foto* di bawah jika sudah selesai.", len(draft.Photos)), photosKeyboard())
	}

	// 2. Fallback: SPJ reminder report sessions
	var recordID uuid.UUID
	var state string
	err := h.db.QueryRowContext(ctx, `SELECT s.travel_record_id,s.state FROM telegram_report_sessions s JOIN travel_records r ON r.id=s.travel_record_id WHERE s.chat_id=$1 AND r.employee_id=$2 AND r.deleted_at IS NULL`, m.Chat.ID, userID).Scan(&recordID, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return h.sendMessage(m.Chat.ID, "Foto diterima, namun Anda saat ini tidak sedang dalam sesi pengisian laporan perjalanan dinas.\n\nSilakan pilih menu *Buat Laporan Perjalanan Dinas* dari Menu Utama.", h.mainMenuKeyboard())
	}
	if err != nil {
		return err
	}
	if state != "awaiting_photos" {
		return h.sendMessage(m.Chat.ID, "Kirim uraian laporan terlebih dahulu.", nil)
	}
	var count int
	_ = h.db.QueryRowContext(ctx, `SELECT jsonb_array_length(COALESCE(files,'[]'::jsonb)) FROM travel_reports WHERE travel_record_id=$1`, recordID).Scan(&count)
	if count >= 6 {
		return h.sendMessage(m.Chat.ID, "Maksimal 6 foto dokumentasi. Tekan Selesai untuk mengirim laporan.", h.finishKeyboard(recordID))
	}
	photo := m.Photo[len(m.Photo)-1]
	path, err := h.downloadPhoto(photo.FileID)
	if err != nil {
		return h.sendMessage(m.Chat.ID, "Foto belum dapat disimpan. Coba kirim ulang atau lanjutkan dengan tombol Selesai.", h.finishKeyboard(recordID))
	}
	fileMeta, _ := json.Marshal(map[string]interface{}{"name": filepath.Base(path), "type": "image/jpeg", "path": path, "timestamp": time.Now().UTC().Format(time.RFC3339)})
	_, err = h.db.ExecContext(ctx, `UPDATE travel_reports SET files=COALESCE(files,'[]'::jsonb) || $2::jsonb WHERE travel_record_id=$1`, recordID, "["+string(fileMeta)+"]")
	if err != nil {
		return err
	}
	return h.sendMessage(m.Chat.ID, fmt.Sprintf("Foto dokumentasi tersimpan (%d/6). Kirim foto lain atau tekan Selesai.", count+1), h.finishKeyboard(recordID))
}

func (h *Handler) finalizeFromText(ctx context.Context, chatID int64, recordID uuid.UUID) error {
	var text string
	if err := h.db.QueryRowContext(ctx, `SELECT COALESCE(text,'') FROM travel_reports WHERE travel_record_id=$1`, recordID).Scan(&text); err != nil {
		return err
	}
	if strings.TrimSpace(text) == "" {
		return h.sendMessage(chatID, "Uraian laporan belum diisi. Kirim teks uraian terlebih dahulu.", nil)
	}
	_, err := h.db.ExecContext(ctx, `UPDATE travel_records SET report_status='Completed',updated_at=NOW() WHERE id=$1`, recordID)
	if err != nil {
		return err
	}
	_, err = h.db.ExecContext(ctx, `UPDATE travel_reports SET submitted_at=NOW() WHERE travel_record_id=$1`, recordID)
	if err != nil {
		return err
	}
	_, err = h.db.ExecContext(ctx, `DELETE FROM telegram_report_sessions WHERE chat_id=$1`, chatID)
	if err != nil {
		return err
	}
	return h.sendMessage(chatID, "Laporan berhasil dikirim. Admin akan memeriksa laporan melalui aplikasi Perjadin.", h.mainMenuKeyboard())
}

func (h *Handler) finishKeyboard(id uuid.UUID) *inlineKeyboard {
	return &inlineKeyboard{InlineKeyboard: [][]inlineButton{{{Text: "Selesai dan Kirim Laporan", CallbackData: "finish:" + id.String()}}}}
}

func (h *Handler) sendPendingTrips(ctx context.Context, chatID int64) error {
	rows, err := h.db.QueryContext(ctx, `SELECT r.id::text,COALESCE(r.spd_number,''),COALESCE(r.location,''),r.start_date,r.end_date FROM travel_records r JOIN telegram_accounts ta ON ta.user_id=r.employee_id WHERE ta.chat_id=$1 AND r.deleted_at IS NULL AND COALESCE(r.report_status,'Pending') <> 'Completed' AND r.end_date <= NOW() ORDER BY r.end_date DESC LIMIT 10`, chatID)
	if err != nil {
		return err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var idText, spd, location string
		var start, end sql.NullTime
		if err := rows.Scan(&idText, &spd, &location, &start, &end); err != nil {
			return err
		}
		id, err := uuid.Parse(idText)
		if err != nil {
			continue
		}
		startText, endText := formatDate(start), formatDate(end)
		message := fmt.Sprintf("Selesaikan Laporan Perjalanan Dinas Anda.\nNomor ID SPJ: %s\nTujuan: %s\nTanggal: %s s/d %s", fallback(spd, "(belum ada nomor SPJ)"), fallback(location, "(tujuan belum diisi)"), startText, endText)
		if err := h.sendMessage(chatID, message, h.reminderKeyboard(id, spd)); err != nil {
			rows.Close()
			return err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if count == 0 {
		return h.sendMessage(chatID, "Saat ini tidak ada laporan perjalanan dinas yang terdeteksi terlambat. Terima kasih.", h.mainMenuKeyboard())
	}
	return nil
}

func (h *Handler) reminderKeyboard(id uuid.UUID, spd string) *inlineKeyboard {
	buttons := []inlineButton{{Text: "Buat Laporan", CallbackData: "report:" + id.String()}}
	if h.appURL != "" {
		detailURL := h.appURL + "/dashboard/laporan"
		if strings.TrimSpace(spd) != "" {
			detailURL += "/" + url.PathEscape(spd)
		}
		buttons = append(buttons, inlineButton{Text: "Lihat Detail", URL: detailURL})
	}
	return &inlineKeyboard{InlineKeyboard: [][]inlineButton{buttons}}
}

func (h *Handler) sendMessage(chatID int64, text string, keyboard *inlineKeyboard) error {
	if h.botToken == "" {
		return errors.New("telegram bot token belum dikonfigurasi")
	}
	payload := map[string]interface{}{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "Markdown",
	}
	if keyboard != nil {
		payload["reply_markup"] = keyboard
	}
	err := h.telegramRequest("sendMessage", payload, nil)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "can't parse entities") {
		// Fallback without parse_mode if Telegram fails parsing entities
		delete(payload, "parse_mode")
		return h.telegramRequest("sendMessage", payload, nil)
	}
	return err
}

func (h *Handler) answerCallback(id, text string) error {
	payload := map[string]interface{}{"callback_query_id": id}
	if strings.TrimSpace(text) != "" {
		payload["text"] = text
	}
	return h.telegramRequest("answerCallbackQuery", payload, nil)
}

func (h *Handler) telegramRequest(method string, payload interface{}, result interface{}) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, "https://api.telegram.org/bot"+h.botToken+"/"+method, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var apiResp telegramAPIResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&apiResp); err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !apiResp.OK {
		return fmt.Errorf("Telegram API %s gagal: %s", method, apiResp.Description)
	}
	if result != nil && len(apiResp.Result) > 0 {
		return json.Unmarshal(apiResp.Result, result)
	}
	return nil
}

func (h *Handler) downloadPhoto(fileID string) (string, error) {
	var file telegramFileResult
	if err := h.telegramRequest("getFile", map[string]interface{}{"file_id": fileID}, &file); err != nil {
		return "", err
	}
	if file.FilePath == "" {
		return "", errors.New("path file Telegram kosong")
	}
	req, err := http.NewRequest(http.MethodGet, "https://api.telegram.org/file/bot"+h.botToken+"/"+file.FilePath, nil)
	if err != nil {
		return "", err
	}
	resp, err := h.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download foto Telegram status %d", resp.StatusCode)
	}
	if resp.ContentLength > 10<<20 {
		return "", errors.New("foto lebih besar dari 10MB")
	}
	if err := os.MkdirAll(filepath.Join("uploads", "telegram"), 0755); err != nil {
		return "", err
	}
	name := uuid.NewString() + ".jpg"
	dest := filepath.Join("uploads", "telegram", name)
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return "", err
	}
	written, copyErr := io.Copy(f, io.LimitReader(resp.Body, (10<<20)+1))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(dest)
		return "", copyErr
	}
	if closeErr != nil {
		_ = os.Remove(dest)
		return "", closeErr
	}
	if written > 10<<20 {
		_ = os.Remove(dest)
		return "", errors.New("foto lebih besar dari 10MB")
	}
	return filepath.ToSlash(filepath.Join("telegram", name)), nil
}

func (h *Handler) CreateLinkCode(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "Sesi pengguna tidak valid")
	}
	code, err := h.createActivationCode(c.Request().Context(), userID, userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membuat ID aktivasi Telegram")
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": code, "expiresInSeconds": int(activationCodeLifetime.Seconds()), "instruction": "Kirim ID aktivasi ini ke chatbot Telegram. Kode hanya dapat digunakan sekali."})
}

func (h *Handler) CreateAdminActivationCode(c echo.Context) error {
	var req struct {
		UserID string `json:"userId"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "userId wajib diisi")
	}
	if _, err := uuid.Parse(req.UserID); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "userId tidak valid")
	}
	createdBy, ok := c.Get("user_id").(string)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "Sesi pengguna tidak valid")
	}
	var exists bool
	if err := h.db.QueryRowContext(c.Request().Context(), `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND deleted_at IS NULL)`, req.UserID).Scan(&exists); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memeriksa pengguna")
	}
	if !exists {
		return echo.NewHTTPError(http.StatusNotFound, "Pegawai tidak ditemukan")
	}
	code, err := h.createActivationCode(c.Request().Context(), req.UserID, createdBy)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membuat ID aktivasi")
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"code": code, "userId": req.UserID, "expiresInSeconds": int(activationCodeLifetime.Seconds()), "instruction": "Kirim ID ini kepada pegawai. Pegawai harus mengirim /start lalu memasukkan ID ini ke bot Telegram."})
}

func (h *Handler) createActivationCode(ctx context.Context, userID, createdBy string) (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	buf := make([]byte, 10)
	raw := make([]byte, 10)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	for i, b := range raw {
		buf[i] = alphabet[int(b)%len(alphabet)]
	}
	code := string(buf[:4]) + "-" + string(buf[4:7]) + "-" + string(buf[7:])
	_, err := h.db.ExecContext(ctx, `INSERT INTO telegram_activation_codes(code_hash,user_id,created_by,expires_at) VALUES($1,$2,$3,$4)`, hashCode(code), userID, createdBy, time.Now().Add(activationCodeLifetime))
	return code, err
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(strings.ToUpper(strings.TrimSpace(code))))
	return hex.EncodeToString(sum[:])
}

func nullIfEmpty(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func fallback(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

func formatDate(t sql.NullTime) string {
	if !t.Valid {
		return "-"
	}
	return t.Time.Format("02-01-2006")
}

// AdminAccounts lists Telegram linkage state without exposing chat IDs in the browser unless needed for support.
func (h *Handler) AdminAccounts(c echo.Context) error {
	rows, err := h.db.QueryContext(c.Request().Context(), `SELECT u.id::text,u.name,u.email,u.role,ta.telegram_username,ta.linked_at,ta.chat_id IS NOT NULL FROM users u LEFT JOIN telegram_accounts ta ON ta.user_id=u.id WHERE u.deleted_at IS NULL AND u.role <> 'alumni_staff' ORDER BY u.name`)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memuat status Telegram")
	}
	defer rows.Close()
	type item struct {
		UserID   string     `json:"userId"`
		Name     string     `json:"name"`
		Email    string     `json:"email"`
		Role     string     `json:"role"`
		Username *string    `json:"telegramUsername"`
		LinkedAt *time.Time `json:"linkedAt"`
		Linked   bool       `json:"linked"`
	}
	items := []item{}
	for rows.Next() {
		var x item
		var username sql.NullString
		var linkedAt sql.NullTime
		if err := rows.Scan(&x.UserID, &x.Name, &x.Email, &x.Role, &username, &linkedAt, &x.Linked); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membaca status Telegram")
		}
		if username.Valid {
			x.Username = &username.String
		}
		if linkedAt.Valid {
			x.LinkedAt = &linkedAt.Time
		}
		items = append(items, x)
	}
	if err := rows.Err(); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membaca status Telegram")
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handler) AdminPendingReports(c echo.Context) error {
	rows, err := h.db.QueryContext(c.Request().Context(), `SELECT r.id::text,COALESCE(r.spd_number,''),r.employee_id::text,u.name,COALESCE(r.location,''),r.start_date,r.end_date,COALESCE(r.report_status,'Pending'),EXISTS(SELECT 1 FROM telegram_accounts ta WHERE ta.user_id=r.employee_id) FROM travel_records r JOIN users u ON u.id=r.employee_id WHERE r.deleted_at IS NULL AND COALESCE(r.report_status,'Pending') <> 'Completed' AND r.end_date <= NOW() ORDER BY r.end_date DESC LIMIT 500`)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memuat laporan yang belum selesai")
	}
	defer rows.Close()
	type item struct {
		RecordID       string     `json:"recordId"`
		SPD            string     `json:"spd"`
		EmployeeID     string     `json:"employeeId"`
		EmployeeName   string     `json:"employeeName"`
		Location       string     `json:"location"`
		StartDate      *time.Time `json:"startDate"`
		EndDate        *time.Time `json:"endDate"`
		ReportStatus   string     `json:"reportStatus"`
		TelegramLinked bool       `json:"telegramLinked"`
	}
	items := []item{}
	for rows.Next() {
		var x item
		var start, end sql.NullTime
		if err := rows.Scan(&x.RecordID, &x.SPD, &x.EmployeeID, &x.EmployeeName, &x.Location, &start, &end, &x.ReportStatus, &x.TelegramLinked); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membaca laporan")
		}
		if start.Valid {
			x.StartDate = &start.Time
		}
		if end.Valid {
			x.EndDate = &end.Time
		}
		items = append(items, x)
	}
	if err := rows.Err(); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membaca laporan")
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handler) SendAdminReminder(c echo.Context) error {
	var req struct {
		RecordID string `json:"recordId"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "recordId wajib diisi")
	}
	id, err := uuid.Parse(req.RecordID)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "recordId tidak valid")
	}
	var chatID int64
	var spd, location, employeeName, status string
	var start, end sql.NullTime
	err = h.db.QueryRowContext(c.Request().Context(), `SELECT ta.chat_id,COALESCE(r.spd_number,''),COALESCE(r.location,''),u.name,COALESCE(r.report_status,'Pending'),r.start_date,r.end_date FROM travel_records r JOIN users u ON u.id=r.employee_id JOIN telegram_accounts ta ON ta.user_id=r.employee_id WHERE r.id=$1 AND r.deleted_at IS NULL`, id).Scan(&chatID, &spd, &location, &employeeName, &status, &start, &end)
	if errors.Is(err, sql.ErrNoRows) {
		return echo.NewHTTPError(http.StatusConflict, "Pegawai belum menghubungkan Telegram atau perjalanan tidak ditemukan")
	}
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membaca data perjalanan")
	}
	if status == "Completed" {
		return echo.NewHTTPError(http.StatusConflict, "Laporan perjalanan ini sudah selesai")
	}
	msg := fmt.Sprintf("Yth. %s,\n\nSelesaikan Laporan Perjalanan Dinas Anda dengan rincian berikut:\nNomor ID SPJ: %s\nTujuan: %s\nTanggal: %s s/d %s\n\nSilakan pilih tindakan berikut.", employeeName, fallback(spd, "(belum ada nomor SPJ)"), fallback(location, "(tujuan belum diisi)"), formatDate(start), formatDate(end))
	if err := h.sendMessage(chatID, msg, h.reminderKeyboard(id, spd)); err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "Gagal mengirim pesan Telegram. Periksa token bot dan status chat pengguna.")
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"ok": true, "message": "Pengingat Telegram berhasil dikirim", "recordId": id.String()})
}

// StartReminderWorker is opt-in to avoid unsolicited mass messages in existing deployments.
// Set TELEGRAM_AUTO_REMINDERS=true to send a daily reminder for overdue reports.
func (h *Handler) StartReminderWorker(ctx context.Context) {
	if strings.ToLower(strings.TrimSpace(os.Getenv("TELEGRAM_AUTO_REMINDERS"))) != "true" || h.botToken == "" {
		return
	}
	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				h.sendDailyReminders(ctx)
			}
		}
	}()
}

func (h *Handler) sendDailyReminders(ctx context.Context) {
	rows, err := h.db.QueryContext(ctx, `SELECT r.id::text FROM travel_records r JOIN telegram_accounts ta ON ta.user_id=r.employee_id WHERE r.deleted_at IS NULL AND COALESCE(r.report_status,'Pending') <> 'Completed' AND r.end_date < CURRENT_DATE AND NOT EXISTS (SELECT 1 FROM telegram_reminder_log l WHERE l.travel_record_id=r.id AND l.reminder_date=CURRENT_DATE)`)
	if err != nil {
		return
	}
	var ids []uuid.UUID
	for rows.Next() {
		var s string
		if rows.Scan(&s) == nil {
			if id, e := uuid.Parse(s); e == nil {
				ids = append(ids, id)
			}
		}
	}
	_ = rows.Close()
	for _, id := range ids {
		var chatID int64
		var spd, location, name, status string
		var start, end sql.NullTime
		err := h.db.QueryRowContext(ctx, `SELECT ta.chat_id,COALESCE(r.spd_number,''),COALESCE(r.location,''),u.name,COALESCE(r.report_status,'Pending'),r.start_date,r.end_date FROM travel_records r JOIN users u ON u.id=r.employee_id JOIN telegram_accounts ta ON ta.user_id=r.employee_id WHERE r.id=$1`, id).Scan(&chatID, &spd, &location, &name, &status, &start, &end)
		if err != nil || status == "Completed" {
			continue
		}
		msg := fmt.Sprintf("Yth. %s,\n\nPengingat otomatis: mohon selesaikan laporan perjalanan dinas.\nNomor ID SPJ: %s\nTujuan: %s\nTanggal: %s s/d %s", name, fallback(spd, "-"), fallback(location, "-"), formatDate(start), formatDate(end))
		if h.sendMessage(chatID, msg, h.reminderKeyboard(id, spd)) == nil {
			_, _ = h.db.ExecContext(ctx, `INSERT INTO telegram_reminder_log(travel_record_id,reminder_date) VALUES($1,CURRENT_DATE) ON CONFLICT DO NOTHING`, id)
		}
	}
}
