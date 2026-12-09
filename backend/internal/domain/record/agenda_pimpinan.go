package record

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type PetugasInfo struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	NIP  string    `json:"nip"`
}

type AgendaItem struct {
	ID               uuid.UUID     `json:"id"`
	SPDNumber        string        `json:"spdNumber"`
	Stakeholder      string        `json:"stakeholder"`
	PimpinanNama     string        `json:"pimpinanNama"`
	PimpinanJabatan  string        `json:"pimpinanJabatan"`
	Location         string        `json:"location"`
	Province         string        `json:"province"`
	StartDate        time.Time     `json:"startDate"`
	EndDate          time.Time     `json:"endDate"`
	Days             int           `json:"days"`
	Purpose          string        `json:"purpose"`
	Agenda           string        `json:"agenda"`
	SuratTugasNumber string        `json:"suratTugasNumber"`
	Status           string        `json:"status"`
	ReportStatus     string        `json:"reportStatus"`
	Petugas          []PetugasInfo `json:"petugas"`
	TimelineStatus   string        `json:"timelineStatus"` // "Berlangsung", "Akan Datang", "Selesai"
}

type StakeholderSummary struct {
	Nama          string   `json:"nama"`
	Jabatan       string   `json:"jabatan"`
	FullName      string   `json:"fullName"`
	Pendamping    []string `json:"pendamping"`
	TotalAgendas  int      `json:"totalAgendas"`
	ActiveAgendas int      `json:"activeAgendas"`
}

type AgendaPimpinanResponse struct {
	Stakeholders []StakeholderSummary `json:"stakeholders"`
	Agendas      []AgendaItem         `json:"agendas"`
}

// GetAgendaPimpinan queries and compiles the agenda list for all pimpinan/stakeholders.
func (r *repository) GetAgendaPimpinan(ctx context.Context, stakeholderFilter string, month int, year int) (*AgendaPimpinanResponse, error) {
	query := `
		SELECT 
			r.id,
			COALESCE(r.spd_number, ''),
			COALESCE(r.stakeholder, ''),
			COALESCE(r.location, ''),
			COALESCE(r.province, ''),
			r.start_date,
			r.end_date,
			COALESCE(r.purpose, ''),
			COALESCE(r.agenda, ''),
			COALESCE(r.surat_tugas_number, ''),
			COALESCE(r.status, 'Draft'),
			COALESCE(r.report_status, 'Pending'),
			r.employee_id,
			COALESCE(u.name, 'Petugas'),
			COALESCE(u.nip, '')
		FROM travel_records r
		LEFT JOIN users u ON u.id = r.employee_id
		WHERE r.deleted_at IS NULL AND r.stakeholder IS NOT NULL AND TRIM(r.stakeholder) <> ''
		ORDER BY r.start_date DESC, r.created_at DESC
	`
	rows, err := r.d.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query agenda pimpinan: %w", err)
	}
	defer rows.Close()

	type rowData struct {
		id           uuid.UUID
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
		empID        uuid.UUID
		empName      string
		empNIP       string
	}

	agendaMap := make(map[string]*AgendaItem)
	var spdOrder []string

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	for rows.Next() {
		var rd rowData
		if err := rows.Scan(
			&rd.id, &rd.spd, &rd.stakeholder, &rd.location, &rd.province,
			&rd.startDate, &rd.endDate, &rd.purpose, &rd.agenda, &rd.suratTugas,
			&rd.status, &rd.reportStatus, &rd.empID, &rd.empName, &rd.empNIP,
		); err != nil {
			return nil, err
		}

		groupKey := rd.spd
		if groupKey == "" {
			groupKey = rd.id.String()
		}

		if existing, ok := agendaMap[groupKey]; ok {
			found := false
			for _, p := range existing.Petugas {
				if p.ID == rd.empID || p.Name == rd.empName {
					found = true
					break
				}
			}
			if !found && rd.empName != "" {
				existing.Petugas = append(existing.Petugas, PetugasInfo{
					ID:   rd.empID,
					Name: rd.empName,
					NIP:  rd.empNIP,
				})
			}
		} else {
			pimpinan := ExtractPimpinan(rd.stakeholder)
			days := int(rd.endDate.Sub(rd.startDate).Hours()/24) + 1
			if days < 1 {
				days = 1
			}

			startDay := time.Date(rd.startDate.Year(), rd.startDate.Month(), rd.startDate.Day(), 0, 0, 0, 0, rd.startDate.Location())
			endDay := time.Date(rd.endDate.Year(), rd.endDate.Month(), rd.endDate.Day(), 23, 59, 59, 0, rd.endDate.Location())

			timelineStatus := "Selesai"
			if today.Before(startDay) {
				timelineStatus = "Akan Datang"
			} else if !today.After(endDay) {
				timelineStatus = "Berlangsung"
			}

			petugasList := []PetugasInfo{}
			if rd.empName != "" {
				petugasList = append(petugasList, PetugasInfo{
					ID:   rd.empID,
					Name: rd.empName,
					NIP:  rd.empNIP,
				})
			}

			item := &AgendaItem{
				ID:               rd.id,
				SPDNumber:        rd.spd,
				Stakeholder:      rd.stakeholder,
				PimpinanNama:     pimpinan.Nama,
				PimpinanJabatan:  pimpinan.Jabatan,
				Location:         rd.location,
				Province:         rd.province,
				StartDate:        rd.startDate,
				EndDate:          rd.endDate,
				Days:             days,
				Purpose:          rd.purpose,
				Agenda:           rd.agenda,
				SuratTugasNumber: rd.suratTugas,
				Status:           rd.status,
				ReportStatus:     rd.reportStatus,
				Petugas:          petugasList,
				TimelineStatus:   timelineStatus,
			}
			agendaMap[groupKey] = item
			spdOrder = append(spdOrder, groupKey)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	catalog := GetPimpinanCatalog()
	stakeholderSummaries := make([]StakeholderSummary, 0, len(catalog))
	for _, p := range catalog {
		fullName := fmt.Sprintf("%s (%s)", p.Nama, p.Jabatan)
		summary := StakeholderSummary{
			Nama:          p.Nama,
			Jabatan:       p.Jabatan,
			FullName:      fullName,
			Pendamping:    p.Pendamping,
			TotalAgendas:  0,
			ActiveAgendas: 0,
		}

		for _, item := range agendaMap {
			if strings.Contains(strings.ToLower(item.Stakeholder), strings.ToLower(p.Nama)) {
				summary.TotalAgendas++
				if item.TimelineStatus == "Berlangsung" || item.TimelineStatus == "Akan Datang" {
					summary.ActiveAgendas++
				}
			}
		}
		stakeholderSummaries = append(stakeholderSummaries, summary)
	}

	sLower := strings.ToLower(strings.TrimSpace(stakeholderFilter))
	var filteredAgendas []AgendaItem

	for _, key := range spdOrder {
		item := agendaMap[key]
		if sLower != "" && sLower != "all" && sLower != "semua" {
			if !strings.Contains(strings.ToLower(item.Stakeholder), sLower) &&
				!strings.Contains(strings.ToLower(item.PimpinanNama), sLower) {
				continue
			}
		}
		if year > 0 && item.StartDate.Year() != year && item.EndDate.Year() != year {
			continue
		}
		if month > 0 && int(item.StartDate.Month()) != month && int(item.EndDate.Month()) != month {
			continue
		}
		filteredAgendas = append(filteredAgendas, *item)
	}

	if filteredAgendas == nil {
		filteredAgendas = []AgendaItem{}
	}

	return &AgendaPimpinanResponse{
		Stakeholders: stakeholderSummaries,
		Agendas:      filteredAgendas,
	}, nil
}

// Service method
func (s *service) GetAgendaPimpinan(ctx context.Context, stakeholderFilter string, month int, year int) (*AgendaPimpinanResponse, error) {
	return s.repo.GetAgendaPimpinan(ctx, stakeholderFilter, month, year)
}

// Handler method
func (h *Handler) GetAgendaPimpinan(c echo.Context) error {
	stakeholder := c.QueryParam("stakeholder")
	monthStr := c.QueryParam("month")
	yearStr := c.QueryParam("year")

	var month, year int
	if monthStr != "" {
		month, _ = strconv.Atoi(monthStr)
	}
	if yearStr != "" {
		year, _ = strconv.Atoi(yearStr)
	}

	res, err := h.svc.GetAgendaPimpinan(c.Request().Context(), stakeholder, month, year)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, res)
}
