package financereport

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func isFinanceRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "super_admin", "tim_keuangan", "kasubag":
		return true
	default:
		return false
	}
}

func parseFilter(c echo.Context) Filter {
	month, _ := strconv.Atoi(strings.TrimSpace(c.QueryParam("month")))
	year, _ := strconv.Atoi(strings.TrimSpace(c.QueryParam("year")))
	role, _ := c.Get("role").(string)
	userID, _ := c.Get("user_id").(string)

	scopedUserID := ""
	if !isFinanceRole(role) {
		scopedUserID = userID
	}

	return Filter{
		Month:           month,
		Year:            year,
		FinanceSourceID: strings.TrimSpace(c.QueryParam("finance_source_id")),
		Status:          strings.TrimSpace(c.QueryParam("status")),
		Search:          strings.TrimSpace(c.QueryParam("search")),
		UserID:          scopedUserID,
	}
}

func (h *Handler) GetReport(c echo.Context) error {
	filter := parseFilter(c)
	report, err := h.repo.ListReport(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memuat laporan keuangan: "+err.Error())
	}
	return c.JSON(http.StatusOK, report)
}

func (h *Handler) UpdateMeta(c echo.Context) error {
	recordID := strings.TrimSpace(c.Param("recordId"))
	if _, err := uuid.Parse(recordID); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "ID perjalanan dinas tidak valid")
	}

	role, _ := c.Get("role").(string)
	userID, _ := c.Get("user_id").(string)
	if !isFinanceRole(role) {
		allowed, err := h.repo.CheckRecordAccess(c.Request().Context(), recordID, userID)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memeriksa akses data")
		}
		if !allowed {
			return echo.NewHTTPError(http.StatusForbidden, "Anda hanya dapat mengubah rincian perjalanan dinas milik Anda sendiri")
		}
	}

	var req UpdateMetaRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Payload detail keuangan tidak valid")
	}

	if err := h.repo.UpsertMeta(c.Request().Context(), recordID, req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Rincian perjalanan dinas berhasil disimpan",
	})
}

func (h *Handler) ExportExcel(c echo.Context) error {
	filter := parseFilter(c)
	report, err := h.repo.ListReport(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal menyiapkan data ekspor: "+err.Error())
	}

	layout := strings.ToLower(strings.TrimSpace(c.QueryParam("layout")))
	if layout != "split" {
		layout = "single"
	}

	opts := ExportOptions{
		Layout:     layout,
		Satker:     strings.TrimSpace(c.QueryParam("satker")),
		KodeSatker: strings.TrimSpace(c.QueryParam("kode_satker")),
	}

	content, err := GenerateExcel(report, opts)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membuat file Excel: "+err.Error())
	}

	suffix := "1Sheet"
	if layout == "split" {
		suffix = "2Sheet_Lampiran"
	}
	period := time.Now().Format("20060102")
	if filter.Year > 0 && filter.Month > 0 {
		period = fmt.Sprintf("%d_%02d", filter.Year, filter.Month)
	} else if filter.Year > 0 {
		period = fmt.Sprintf("%d", filter.Year)
	}
	filename := fmt.Sprintf("Laporan_Keuangan_Perjadin_%s_%s.xlsx", period, suffix)

	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Response().Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	return c.Blob(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", content)
}
