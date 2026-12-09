package dalkot

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/domain/notification"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	service  Service
	notifier *notification.Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) SetNotifier(n *notification.Service) {
	h.notifier = n
}

func (h *Handler) List(c echo.Context) error {
	protocolUserID, err :=
		protocolUserIDFromContext(c)

	if err != nil {
		return err
	}

	result, err := h.service.List(
		c.Request().Context(),
		protocolUserID,
	)
	if err != nil {
		return writeError(c, err)
	}

	return c.JSON(
		http.StatusOK,
		result,
	)
}

func (h *Handler) GetRecap(c echo.Context) error {
	filter, err := parseRecapFilter(c, true)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	result, err := h.service.GetRecap(c.Request().Context(), filter)
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}

func (h *Handler) GetMonthlySPJRecap(c echo.Context) error {
	filter, err := parseRecapFilter(c, false)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	result, err := h.service.GetMonthlySPJRecap(c.Request().Context(), filter)
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}

func parseRecapFilter(c echo.Context, includeOfficer bool) (RecapFilter, error) {
	now := time.Now()
	month := int(now.Month())
	year := now.Year()

	if value := strings.TrimSpace(c.QueryParam("month")); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return RecapFilter{}, errors.New("Bulan rekap Dalkot tidak valid")
		}
		month = parsed
	}
	if value := strings.TrimSpace(c.QueryParam("year")); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return RecapFilter{}, errors.New("Tahun rekap Dalkot tidak valid")
		}
		year = parsed
	}

	filter := RecapFilter{Month: month, Year: year}
	if includeOfficer {
		if value := strings.TrimSpace(c.QueryParam("officerId")); value != "" {
			id, err := uuid.Parse(value)
			if err != nil || id == uuid.Nil {
				return RecapFilter{}, errors.New("ID Petugas Dalkot tidak valid")
			}
			filter.OfficerID = &id
		}
	}

	return filter, nil
}

func (h *Handler) GetMaster(c echo.Context) error {
	result, err := h.service.GetMaster(c.Request().Context())
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(http.StatusOK, result)
}

func (h *Handler) GetByID(
	c echo.Context,
) error {
	id, err := parseDalkotID(
		c.Param("id"),
	)
	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			map[string]string{
				"message": err.Error(),
			},
		)
	}

	protocolUserID, err :=
		protocolUserIDFromContext(c)

	if err != nil {
		return err
	}

	result, err := h.service.GetByID(
		c.Request().Context(),
		id,
		protocolUserID,
	)
	if err != nil {
		return writeError(c, err)
	}

	return c.JSON(
		http.StatusOK,
		result,
	)
}

func (h *Handler) Create(
	c echo.Context,
) error {
	protocolUserID, err :=
		protocolUserIDFromContext(c)

	if err != nil {
		return err
	}

	input, err := parseFormInput(c)
	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			map[string]string{
				"message": err.Error(),
			},
		)
	}
	if email, ok := c.Get("email").(string); ok {
		input.ActiveEmail = strings.ToLower(strings.TrimSpace(email))
	}

	result, err := h.service.Create(
		c.Request().Context(),
		input,
		protocolUserID,
	)
	if err != nil {
		return writeError(c, err)
	}

	if h.notifier != nil {
		var actorID uuid.UUID
		if uidStr, ok := c.Get("user_id").(string); ok {
			actorID, _ = uuid.Parse(uidStr)
		}
		mentioned := mergeUniqueUUIDs(input.OfficerIDs, input.SPJOfficerIDs, input.RiilOfficerIDs)
		msg := fmt.Sprintf("Anda ditambahkan pada Perjadin Dalkot \"%s\" (%s) tanggal %s.", result.ActivityName, result.BusinessID, input.ServiceDate.Format("02 Jan 2006"))
		h.notifier.NotifyMentionedUsers(
			c.Request().Context(),
			mentioned,
			actorID,
			"",
			"dalkot_mention",
			"Penugasan Perjadin Dalkot",
			msg,
			"/dashboard/dalkot",
		)
	}

	return c.JSON(
		http.StatusCreated,
		result,
	)
}

func (h *Handler) Update(
	c echo.Context,
) error {
	id, err := parseDalkotID(
		c.Param("id"),
	)
	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			map[string]string{
				"message": err.Error(),
			},
		)
	}

	input, err := parseFormInput(c)
	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			map[string]string{
				"message": err.Error(),
			},
		)
	}
	if email, ok := c.Get("email").(string); ok {
		input.ActiveEmail = strings.ToLower(strings.TrimSpace(email))
	}

	protocolUserID, err :=
		protocolUserIDFromContext(c)

	if err != nil {
		return err
	}

	result, err := h.service.Update(
		c.Request().Context(),
		id,
		input,
		protocolUserID,
	)
	if err != nil {
		return writeError(c, err)
	}

	return c.JSON(
		http.StatusOK,
		result,
	)
}

func (h *Handler) Verify(c echo.Context) error {
	id, err := parseDalkotID(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	var input VerifyInput
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Format permintaan verifikasi tidak valid"})
	}

	var verifierID uuid.UUID
	if uidStr, ok := c.Get("user_id").(string); ok {
		verifierID, _ = uuid.Parse(strings.TrimSpace(uidStr))
	}

	result, err := h.service.Verify(c.Request().Context(), id, input, verifierID)
	if err != nil {
		return writeError(c, err)
	}

	if h.notifier != nil && result != nil {
		mentioned := make([]uuid.UUID, 0, len(result.Officers))
		for _, off := range result.Officers {
			if off.EmployeeID != nil && *off.EmployeeID != uuid.Nil {
				mentioned = append(mentioned, *off.EmployeeID)
			}
		}
		mentioned = mergeUniqueUUIDs(mentioned)
		if len(mentioned) > 0 {
			title := "Pembaruan Status Perjadin Dalkot"
			msg := fmt.Sprintf("Status pengajuan Dalkot \"%s\" (%s) diperbarui menjadi %s.", result.ActivityName, result.BusinessID, result.Status)
			if result.Status == StatusSukses {
				title = "Pengajuan Dalkot Disetujui"
				msg = fmt.Sprintf("Pengajuan Dalkot \"%s\" (%s) telah disetujui.", result.ActivityName, result.BusinessID)
			} else if result.Status == StatusDitolak {
				title = "Pengajuan Dalkot Ditolak"
				if result.RejectionReason != "" {
					msg = fmt.Sprintf("Pengajuan Dalkot \"%s\" (%s) ditolak. Alasan: %s", result.ActivityName, result.BusinessID, result.RejectionReason)
				} else {
					msg = fmt.Sprintf("Pengajuan Dalkot \"%s\" (%s) ditolak. Silakan periksa dan ajukan revisi.", result.ActivityName, result.BusinessID)
				}
			}
			h.notifier.NotifyMentionedUsers(
				c.Request().Context(),
				mentioned,
				verifierID,
				"",
				"dalkot_verify",
				title,
				msg,
				"/dashboard/dalkot",
			)
		}
	}

	return c.JSON(http.StatusOK, result)
}

func (h *Handler) Delete(c echo.Context) error {
	id, err := parseDalkotID(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	protocolUserID, err := protocolUserIDFromContext(c)
	if err != nil {
		return err
	}
	role, _ := c.Get("role").(string)

	deleted, err := h.service.Delete(c.Request().Context(), id, protocolUserID, role)
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]any{
		"message": "Data Dalkot berhasil dihapus",
		"data":    deleted,
	})
}

func protocolUserIDFromContext(
	c echo.Context,
) (*uuid.UUID, error) {
	role, ok := c.Get("role").(string)
	if !ok || strings.TrimSpace(role) == "" {
		return nil, echo.NewHTTPError(
			http.StatusUnauthorized,
			"Sesi pengguna tidak valid",
		)
	}

	if role != "protokol" && role != "staf" && role != "pimpinan" {
		// Nil berarti admin dan kasubag
		// tidak mendapat filter user.
		return nil, nil
	}

	userIDText, ok :=
		c.Get("user_id").(string)

	if !ok {
		return nil, echo.NewHTTPError(
			http.StatusUnauthorized,
			"ID pengguna tidak valid",
		)
	}

	userID, err := uuid.Parse(
		strings.TrimSpace(userIDText),
	)

	if err != nil || userID == uuid.Nil {
		return nil, echo.NewHTTPError(
			http.StatusUnauthorized,
			"ID pengguna tidak valid",
		)
	}

	return &userID, nil
}

func parseDalkotID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(value))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errors.New("ID Dalkot tidak valid")
	}
	return id, nil
}

func parseFormInput(c echo.Context) (FormInput, error) {
	serviceDate, err := parseRequiredDate(
		c.FormValue("serviceDate"),
		"Tanggal Pelaksanaan Dinas",
	)
	if err != nil {
		return FormInput{}, err
	}

	assignmentLetterDate, err := parseOptionalDate(
		c.FormValue("assignmentLetterDate"),
		"Tanggal Surat Tugas",
	)
	if err != nil {
		return FormInput{}, err
	}

	officerIDs, err := parseUUIDListFormValue(
		c.FormValue("officerIds"),
		"Data Petugas tidak valid",
	)
	if err != nil {
		return FormInput{}, err
	}

	spjOfficerIDs, err := parseUUIDListFormValue(
		c.FormValue("spjOfficerIds"),
		"Data Petugas SPJ tidak valid",
	)
	if err != nil {
		return FormInput{}, err
	}

	// riilOfficerIds adalah nama field final. rillOfficerIds tetap dibaca
	// sebagai kompatibilitas untuk form lama agar data tidak langsung rusak.
	riilValue := c.FormValue("riilOfficerIds")
	if strings.TrimSpace(riilValue) == "" {
		riilValue = c.FormValue("rillOfficerIds")
	}
	riilOfficerIDs, err := parseUUIDListFormValue(
		riilValue,
		"Data Petugas Rill tidak valid",
	)
	if err != nil {
		return FormInput{}, err
	}

	document, err := readOptionalDocument(c)
	if err != nil {
		return FormInput{}, err
	}

	hasAssignmentLetters := hasFormKey(c, "assignmentLetters")
	var assignmentLetters []AssignmentLetterItem
	assignmentLetterFiles := make(map[int]*multipart.FileHeader)
	if hasAssignmentLetters {
		rawLetters := strings.TrimSpace(c.FormValue("assignmentLetters"))
		if rawLetters != "" {
			if err := json.Unmarshal([]byte(rawLetters), &assignmentLetters); err != nil {
				return FormInput{}, errors.New("Data daftar Surat Tugas tidak valid")
			}
			if len(assignmentLetters) > 20 {
				return FormInput{}, errors.New("Maksimal 20 Surat Tugas per pengajuan")
			}
			for i := range assignmentLetters {
				fh, ferr := c.FormFile(fmt.Sprintf("assignmentLetterFile_%d", i))
				if ferr == nil && fh != nil {
					assignmentLetterFiles[i] = fh
				} else if ferr != nil && !errors.Is(ferr, http.ErrMissingFile) {
					return FormInput{}, fmt.Errorf("Berkas Surat Tugas #%d tidak dapat dibaca", i+1)
				}
			}
		}
	}

	hasReportMeta := hasFormKey(c, "reportMeta")
	var reportMeta json.RawMessage
	if hasReportMeta {
		rawMeta := strings.TrimSpace(c.FormValue("reportMeta"))
		if rawMeta == "" || rawMeta == "null" {
			reportMeta = json.RawMessage("{}")
		} else {
			if !json.Valid([]byte(rawMeta)) {
				return FormInput{}, errors.New("Data metadata laporan tidak valid")
			}
			reportMeta = json.RawMessage(rawMeta)
		}
	}

	return FormInput{
		ServiceDate:              serviceDate,
		Category:                 strings.TrimSpace(c.FormValue("category")),
		AccompaniedOfficial:      strings.TrimSpace(c.FormValue("accompaniedOfficial")),
		AssignmentLetterNumber:   strings.TrimSpace(c.FormValue("assignmentLetterNumber")),
		AssignmentLetterDate:     assignmentLetterDate,
		ActivityName:             strings.TrimSpace(c.FormValue("activityName")),
		Location:                 strings.TrimSpace(c.FormValue("location")),
		ReportContent:            strings.TrimSpace(c.FormValue("reportContent")),
		PimpinanReportContent:    strings.TrimSpace(c.FormValue("pimpinanReportContent")),
		HasPimpinanReportContent: hasFormKey(c, "pimpinanReportContent"),
		Status:                   strings.TrimSpace(c.FormValue("status")),
		OfficerIDs:               officerIDs,
		SPJOfficerIDs:            spjOfficerIDs,
		RiilOfficerIDs:           riilOfficerIDs,
		Document:                 document,
		AssignmentLetters:        assignmentLetters,
		HasAssignmentLetters:     hasAssignmentLetters,
		AssignmentLetterFiles:    assignmentLetterFiles,
		ReportMeta:               reportMeta,
		HasReportMeta:            hasReportMeta,
	}, nil
}

func hasFormKey(c echo.Context, key string) bool {
	req := c.Request()
	if req.MultipartForm != nil && req.MultipartForm.Value != nil {
		if _, ok := req.MultipartForm.Value[key]; ok {
			return true
		}
	}
	if req.Form != nil {
		if _, ok := req.Form[key]; ok {
			return true
		}
	}
	return false
}

func parseRequiredDate(value, label string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, errors.New(label + " wajib diisi")
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, errors.New(label + " tidak valid")
	}
	return parsed, nil
}

func parseOptionalDate(value, label string) (*time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return nil, errors.New(label + " tidak valid")
	}
	return &parsed, nil
}

func parseUUIDListFormValue(value, errorMessage string) ([]uuid.UUID, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return []uuid.UUID{}, nil
	}

	var ids []uuid.UUID
	if err := json.Unmarshal([]byte(trimmed), &ids); err != nil {
		return nil, errors.New(errorMessage)
	}
	for _, id := range ids {
		if id == uuid.Nil {
			return nil, errors.New(errorMessage)
		}
	}
	return ids, nil
}

func readOptionalDocument(c echo.Context) (*multipart.FileHeader, error) {
	document, err := c.FormFile("document")
	if errors.Is(err, http.ErrMissingFile) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("Dokumentasi tidak dapat dibaca")
	}
	return document, nil
}

func writeError(c echo.Context, err error) error {
	switch {
	case IsNotFound(err):
		return c.JSON(http.StatusNotFound, map[string]string{"message": ErrNotFound.Error()})
	case IsInvalidInput(err):
		return c.JSON(http.StatusBadRequest, map[string]string{"message": invalidInputMessage(err)})
	}

	var httpError *echo.HTTPError
	if errors.As(err, &httpError) {
		message := http.StatusText(httpError.Code)
		if text, ok := httpError.Message.(string); ok && strings.TrimSpace(text) != "" {
			message = text
		}
		return c.JSON(httpError.Code, map[string]string{"message": message})
	}

	c.Logger().Error(err)
	return c.JSON(http.StatusInternalServerError, map[string]string{
		"message": "Terjadi kesalahan pada server",
	})
}

func invalidInputMessage(err error) string {
	message := strings.TrimSpace(err.Error())
	prefix := ErrInvalidInput.Error() + ":"
	message = strings.TrimSpace(strings.TrimPrefix(message, prefix))
	if message == "" {
		return ErrInvalidInput.Error()
	}
	return message
}
