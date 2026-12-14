package user

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/models"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	svc Service
}

func NewHandler(s Service) *Handler {
	return &Handler{svc: s}
}

func (h *Handler) GetUsers(c echo.Context) error {
	roleVal := c.Get("role")
	role, ok := roleVal.(string)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid role")
	}
	uidVal := c.Get("user_id")
	uidStr, ok := uidVal.(string)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID")
	}

	searchParam := strings.ToLower(c.QueryParam("search"))
	roleParam := c.QueryParam("role")

	users, err := h.svc.GetUsers()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	var filtered []models.User
	for _, u := range users {
		if u.Role == "alumni_staff" {
			continue
		}

		// Non-admin/finance users can see themselves and any selectable staff/protokol/pimpinan officers
		isAdminOrFinance := role == "super_admin" || role == "tim_keuangan" || role == "kasubag" || role == "admin"
		isSelectableOfficer := u.Role == "protokol" || u.Role == "staf" || u.Role == "pimpinan"
		if !isAdminOrFinance && u.ID.String() != uidStr && !isSelectableOfficer && roleParam != "protokol" {
			continue
		}

		if roleParam != "" && u.Role != roleParam {
			continue
		}

		if searchParam != "" {
			nameMatch := strings.Contains(strings.ToLower(u.Name), searchParam)
			nipMatch := strings.Contains(strings.ToLower(u.NIP), searchParam)
			jabatanMatch := strings.Contains(strings.ToLower(u.Jabatan), searchParam)
			if !nameMatch && !nipMatch && !jabatanMatch {
				continue
			}
		}

		filtered = append(filtered, u)

		// Limit to 20 if searching to optimize payload
		if searchParam != "" && len(filtered) >= 20 {
			break
		}
	}

	if filtered == nil {
		filtered = []models.User{}
	}

	return c.JSON(http.StatusOK, filtered)
}

type CreateUserRequest struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	Password     string `json:"password"`
	NIP          string `json:"nip"`
	NomorHP      string `json:"nomorHp"`
	Pangkat      string `json:"pangkat"`
	Golongan     string `json:"golongan"`
	Jabatan      string `json:"jabatan"`
	TingkatBiaya string `json:"tingkatBiaya"`
	TelegramID   string `json:"telegramId"`
}

func (h *Handler) CreateUser(c echo.Context) error {
	var req CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload")
	}

	user := models.User{
		Name:         req.Name,
		Email:        req.Email,
		Role:         req.Role,
		Password:     req.Password,
		NIP:          req.NIP,
		NomorHP:      strings.TrimSpace(req.NomorHP),
		Pangkat:      req.Pangkat,
		Golongan:     req.Golongan,
		Jabatan:      req.Jabatan,
		TingkatBiaya: req.TingkatBiaya,
		TelegramID:   strings.TrimSpace(req.TelegramID),
	}

	if err := h.svc.CreateUser(&user); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, user)
}

type UpdateUserRequest struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	Password     string `json:"password"`
	NIP          string `json:"nip"`
	NomorHP      string `json:"nomorHp"`
	Pangkat      string `json:"pangkat"`
	Golongan     string `json:"golongan"`
	Jabatan      string `json:"jabatan"`
	TingkatBiaya string `json:"tingkatBiaya"`
	TelegramID   string `json:"telegramId"`
}

func (h *Handler) UpdateUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid UUID format")
	}

	var req UpdateUserRequest
	if bindErr := c.Bind(&req); bindErr != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload")
	}

	// Get existing user
	existingUser, err := h.svc.GetUserByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "User not found")
	}

	// Update fields
	existingUser.Name = req.Name
	existingUser.Email = req.Email
	existingUser.Role = req.Role
	existingUser.NIP = req.NIP
	existingUser.NomorHP = strings.TrimSpace(req.NomorHP)
	existingUser.Pangkat = req.Pangkat
	existingUser.Golongan = req.Golongan
	existingUser.Jabatan = req.Jabatan
	existingUser.TingkatBiaya = req.TingkatBiaya
	existingUser.TelegramID = strings.TrimSpace(req.TelegramID)

	// Pass new password (if any) separately
	if err := h.svc.UpdateUser(existingUser, req.Password); err != nil {
		if errors.Is(err, ErrUsernameAlreadyUsed) {
			return echo.NewHTTPError(http.StatusConflict, "Nama pengguna sudah digunakan akun lain. Silakan pilih nama pengguna lain.")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, existingUser)
}

type UpdateMyProfileRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	NIP      string `json:"nip"`
	NomorHP  string `json:"nomorHp"`
	Pangkat  string `json:"pangkat"`
	Golongan string `json:"golongan"`
	Jabatan  string `json:"jabatan"`
}

func (h *Handler) UpdateMyProfile(c echo.Context) error {
	userIDVal := c.Get("user_id")
	userIDStr, ok := userIDVal.(string)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID")
	}
	id, err := uuid.Parse(userIDStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID format")
	}

	var req UpdateMyProfileRequest
	if bindErr := c.Bind(&req); bindErr != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Format data profil tidak valid")
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Nama lengkap wajib diisi")
	}

	req.Email = strings.TrimSpace(req.Email)
	if req.Email != "" {
		if strings.ContainsAny(req.Email, " \t\n\r") {
			return echo.NewHTTPError(http.StatusBadRequest, "Nama pengguna tidak boleh mengandung spasi")
		}
		if len(req.Email) < 3 {
			return echo.NewHTTPError(http.StatusBadRequest, "Nama pengguna minimal 3 karakter")
		}
	}

	existingUser, err := h.svc.GetUserByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	existingUser.Name = req.Name
	if req.Email != "" {
		existingUser.Email = req.Email
	}
	existingUser.NIP = strings.TrimSpace(req.NIP)
	existingUser.NomorHP = strings.TrimSpace(req.NomorHP)
	existingUser.Pangkat = strings.TrimSpace(req.Pangkat)
	existingUser.Golongan = strings.TrimSpace(req.Golongan)
	existingUser.Jabatan = strings.TrimSpace(req.Jabatan)

	if err := h.svc.UpdateUser(existingUser, ""); err != nil {
		if errors.Is(err, ErrUsernameAlreadyUsed) {
			return echo.NewHTTPError(http.StatusConflict, "Nama pengguna sudah digunakan akun lain. Silakan pilih nama pengguna lain.")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memperbarui profil: "+err.Error())
	}

	return c.JSON(http.StatusOK, existingUser)
}

func (h *Handler) DeleteUser(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid UUID format")
	}

	if err := h.svc.DeleteUser(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) GetNextTelegramID(c echo.Context) error {
	nextID, err := h.svc.GetNextTelegramID()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{
		"nextTelegramId": nextID,
	})
}
