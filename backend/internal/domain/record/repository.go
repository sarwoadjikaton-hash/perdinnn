package record

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/db"
	"github.com/kemnaker/perjadin-backend/internal/models"
	"github.com/lib/pq"
	"github.com/sqlc-dev/pqtype"
)

type CursorData struct {
	SPD    string `json:"spd"`
	Offset int    `json:"offset"`
	Sort   string `json:"sort"`
}

func encodeCursor(data CursorData) string {
	b, _ := json.Marshal(data)
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeCursor(c string) CursorData {
	var data CursorData
	if c == "" {
		return data
	}
	// Backward compatibility with raw offset string
	if offset, err := strconv.Atoi(c); err == nil {
		data.Offset = offset
		return data
	}

	b, err := base64.RawURLEncoding.DecodeString(c)
	if err == nil {
		json.Unmarshal(b, &data)
	}
	return data
}

type Repository interface {
	NextSpdNumber(ctx context.Context) (int64, error)
	CreateTravelRecord(ctx context.Context, record *models.TravelRecord) error
	// CreateTravelRecordsBulk inserts all records in a single database transaction.
	// If any insert fails the entire batch is rolled back — no partial state.
	CreateTravelRecordsBulk(ctx context.Context, records []*models.TravelRecord) error
	GetTravelRecords(ctx context.Context, filters map[string]interface{}) ([]models.TravelRecord, error)
	GetTravelRecordByID(ctx context.Context, id uuid.UUID) (*models.TravelRecord, error)
	GetOverlappingRecords(ctx context.Context, employeeID uuid.UUID, startDate, endDate time.Time) ([]models.TravelRecord, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	UpdateTravelRecord(ctx context.Context, record *models.TravelRecord) error
	// SyncReportBySpd atomically pushes report updates to all other records sharing the same SPD.
	// This avoids pulling the entire database into application memory.
	SyncReportBySpd(ctx context.Context, spd string, sourceRecord *models.TravelRecord) error
	DeleteTravelRecord(ctx context.Context, id uuid.UUID) error
	DeleteTravelRecordsBySpd(ctx context.Context, spd string) error
	SyncSpdSequence(ctx context.Context) error
	GetDashboardSummary(ctx context.Context, role string, userIDStr string) (*models.DashboardSummary, error)
	GetPaginatedRecords(ctx context.Context, params models.PaginatedParams) (*models.PaginatedResponse, error)
	GetFactualSequenceNumber(ctx context.Context, id uuid.UUID, createdAt time.Time) (int, error)
	RecalculateSequenceNumbers(ctx context.Context) ([]uuid.UUID, error)
	GetAgendaPimpinan(ctx context.Context, stakeholderFilter string, month int, year int) (*AgendaPimpinanResponse, error)
}

type repository struct {
	q *db.Queries
	d *sql.DB
}

func NewRepository(sqlDB *sql.DB) Repository {
	return &repository{
		q: db.New(sqlDB),
		d: sqlDB,
	}
}

// Helpers
func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

func fromNullString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func toNullTime(t time.Time) sql.NullTime {
	if t.IsZero() {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Time: t, Valid: true}
}

func fromNullTime(nt sql.NullTime) time.Time {
	if nt.Valid {
		return nt.Time
	}
	return time.Time{}
}

func toNullFloat(f float64) sql.NullFloat64 {
	return sql.NullFloat64{Float64: f, Valid: true}
}

func fromNullFloat(nf sql.NullFloat64) float64 {
	if nf.Valid {
		return nf.Float64
	}
	return 0
}

func toNullInt32(i int) sql.NullInt32 {
	return sql.NullInt32{Int32: int32(i), Valid: true}
}

func fromNullInt32(ni sql.NullInt32) int {
	if ni.Valid {
		return int(ni.Int32)
	}
	return 0
}

func toJsonb(d json.RawMessage) pqtype.NullRawMessage {
	if len(d) == 0 || strings.TrimSpace(string(d)) == "null" {
		return pqtype.NullRawMessage{RawMessage: json.RawMessage("{}"), Valid: true}
	}
	return pqtype.NullRawMessage{RawMessage: json.RawMessage(d), Valid: true}
}

func toJsonbArray(d json.RawMessage) pqtype.NullRawMessage {
	if len(d) == 0 || string(d) == "{}" || string(d) == "null" {
		return pqtype.NullRawMessage{RawMessage: json.RawMessage("[]"), Valid: true}
	}
	return pqtype.NullRawMessage{RawMessage: json.RawMessage(d), Valid: true}
}

func fromJsonb(j pqtype.NullRawMessage) json.RawMessage {
	if !j.Valid || len(j.RawMessage) == 0 {
		return nil
	}
	return json.RawMessage(j.RawMessage)
}

func mapDBUser(dbu db.User) models.User {
	return models.User{
		Base: models.Base{
			ID:        dbu.ID,
			CreatedAt: fromNullTime(dbu.CreatedAt),
			UpdatedAt: fromNullTime(dbu.UpdatedAt),
		},
		Email:        dbu.Email,
		Password:     dbu.Password,
		Name:         dbu.Name,
		Role:         dbu.Role,
		NIP:          fromNullString(dbu.Nip),
		NomorHP:      fromNullString(dbu.NomorHp),
		Pangkat:      fromNullString(dbu.Pangkat),
		Golongan:     fromNullString(dbu.Golongan),
		Jabatan:      fromNullString(dbu.Jabatan),
		TingkatBiaya: fromNullString(dbu.TingkatBiaya),
		SessionID:    fromNullString(dbu.SessionID),
		DemoPassword: fromNullString(dbu.DemoPassword),
	}
}

func mapDBRecord(dbr db.TravelRecord) models.TravelRecord {
	return models.TravelRecord{
		Base: models.Base{
			ID:        dbr.ID,
			CreatedAt: fromNullTime(dbr.CreatedAt),
			UpdatedAt: fromNullTime(dbr.UpdatedAt),
		},
		SPDNumber:        fromNullString(dbr.SpdNumber),
		EmployeeID:       dbr.EmployeeID,
		CreatorID:        dbr.CreatorID,
		StartDate:        fromNullTime(dbr.StartDate),
		EndDate:          fromNullTime(dbr.EndDate),
		Location:         fromNullString(dbr.Location),
		Province:         fromNullString(dbr.Province),
		Type:             fromNullString(dbr.Type),
		Purpose:          fromNullString(dbr.Purpose),
		Stakeholder:      fromNullString(dbr.Stakeholder),
		Agenda:           fromNullString(dbr.Agenda),
		Status:           fromNullString(dbr.Status),
		IsViewed:         dbr.IsViewed.Bool,
		ReportStatus:     fromNullString(dbr.ReportStatus),
		PaymentStatus:    fromNullString(dbr.PaymentStatus),
		TotalCost:        fromNullFloat(dbr.TotalCost),
		SuratTugasPath:   fromNullString(dbr.SuratTugasPath),
		SuratTugasNumber: fromNullString(dbr.SuratTugasNumber),
		SuratTugasDate:   fromNullTime(dbr.SuratTugasDate),
		SequenceNumber:   fromNullInt32(dbr.SequenceNumber),
	}
}

func mapDBLocation(dbl db.TravelLocation) models.TravelLocation {
	return models.TravelLocation{
		Base: models.Base{
			ID:        dbl.ID,
			CreatedAt: dbl.CreatedAt.Time,
			UpdatedAt: dbl.UpdatedAt.Time,
		},
		TravelRecordID: dbl.TravelRecordID,
		Location:       dbl.Location,
		Province:       dbl.Province,
		StartDate:      dbl.StartDate,
		EndDate:        dbl.EndDate,
	}
}

func mapDBCost(dbc db.TravelCost) models.TravelCost {
	details := fromJsonb(dbc.Details)
	if len(details) == 0 || string(details) == "{}" || string(details) == "null" {
		details = json.RawMessage("[]")
	}
	additionalCosts := fromJsonb(dbc.AdditionalCosts)
	if len(additionalCosts) == 0 || string(additionalCosts) == "{}" || string(additionalCosts) == "null" {
		additionalCosts = json.RawMessage("[]")
	}
	receiptFiles := fromJsonb(dbc.ReceiptFiles)
	if len(receiptFiles) == 0 || string(receiptFiles) == "{}" || string(receiptFiles) == "null" {
		receiptFiles = json.RawMessage("[]")
	}

	return models.TravelCost{
		TravelRecordID:     dbc.TravelRecordID,
		TicketGo:           fromNullFloat(dbc.TicketGo),
		TicketBack:         fromNullFloat(dbc.TicketBack),
		DailyAllowanceDays: fromNullInt32(dbc.DailyAllowanceDays),
		DailyAllowanceRate: fromNullFloat(dbc.DailyAllowanceRate),
		HotelDays:          fromNullInt32(dbc.HotelDays),
		HotelRate:          fromNullFloat(dbc.HotelRate),
		LocalTransport:     fromNullFloat(dbc.LocalTransport),
		RegionalTransport:  fromNullFloat(dbc.RegionalTransport),
		TransportMode:      fromNullString(dbc.TransportMode),
		TransportAmount:    fromNullFloat(dbc.TransportAmount),
		OtherCost:          fromNullFloat(dbc.OtherCost),
		OtherCostDesc:      fromNullString(dbc.OtherCostDesc),
		ReceiptFiles:       receiptFiles,
		TicketGoFile:       fromJsonb(dbc.TicketGoFile),
		TicketBackFile:     fromJsonb(dbc.TicketBackFile),
		BoardingPassFile:   fromJsonb(dbc.BoardingPassFile),
		HotelFile:          fromJsonb(dbc.HotelFile),
		TransportFile:      fromJsonb(dbc.TransportFile),
		AdditionalCosts:    additionalCosts,
		Details:            details,
	}
}

func hasJSONObjectFile(raw json.RawMessage) bool {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" || trimmed == "{}" || trimmed == "[]" {
		return false
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return false
	}
	for _, key := range []string{"path", "url", "data", "name"} {
		if val, ok := obj[key].(string); ok && strings.TrimSpace(val) != "" {
			return true
		}
	}
	return false
}

// buildSuratTugasFileJSON constructs a metadata file object from a stored SuratTugasPath
// uploaded at Pengajuan so Laporan Kegiatan auto-populates without requiring re-upload.
func buildSuratTugasFileJSON(stPath string) json.RawMessage {
	clean := strings.TrimSpace(stPath)
	if clean == "" {
		return nil
	}
	base := filepath.Base(clean)
	// Strip UUID_ prefix if present (36-char or 32-char UUID + "_")
	if len(base) > 37 && base[36] == '_' {
		base = "Surat_Tugas_" + base[37:]
	} else if len(base) > 33 && base[32] == '_' {
		base = "Surat_Tugas_" + base[33:]
	}
	if base == "" || base == "." || base == "/" {
		base = "Surat_Tugas"
	}
	lower := strings.ToLower(clean)
	fileType := "image/jpeg"
	if strings.HasSuffix(lower, ".pdf") {
		fileType = "application/pdf"
	} else if strings.HasSuffix(lower, ".png") {
		fileType = "image/png"
	}
	payload, err := json.Marshal(map[string]string{
		"name":      base,
		"type":      fileType,
		"path":      clean,
		"source":    "pengajuan",
		"timestamp": time.Now().Format(time.RFC3339),
	})
	if err != nil {
		return nil
	}
	return json.RawMessage(payload)
}

func countJSONArrayFiles(raw json.RawMessage) int {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" || trimmed == "[]" || trimmed == "{}" {
		return 0
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(raw, &arr); err != nil {
		return 0
	}
	return len(arr)
}

func mapDBReport(dbrep db.TravelReport) models.TravelReport {
	files := fromJsonb(dbrep.Files)
	if len(files) == 0 || string(files) == "{}" || string(files) == "null" {
		files = json.RawMessage("[]")
	}
	sppdFile := fromJsonb(dbrep.SppdFile)
	suratTugasFile := fromJsonb(dbrep.SuratTugasFile)
	filesCount := countJSONArrayFiles(files)

	return models.TravelReport{
		TravelRecordID:    dbrep.TravelRecordID,
		Text:              fromNullString(dbrep.Text),
		SubmittedAt:       fromNullTime(dbrep.SubmittedAt),
		Files:             files,
		SppdFile:          sppdFile,
		SuratTugasFile:    suratTugasFile,
		HasFiles:          filesCount > 0,
		FilesCount:        filesCount,
		HasSppdFile:       hasJSONObjectFile(sppdFile),
		HasSuratTugasFile: hasJSONObjectFile(suratTugasFile),
		PPKName:           fromNullString(dbrep.PpkName),
		PPKNIP:            fromNullString(dbrep.PpkNip),
		BendaharaName:     fromNullString(dbrep.BendaharaName),
		BendaharaNIP:      fromNullString(dbrep.BendaharaNip),
		TanggalMerah:      fromJsonb(dbrep.TanggalMerah),
	}
}

func (r *repository) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	dbu, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	u := mapDBUser(dbu)
	return &u, nil
}

// NextSpdNumber atomically fetches the next sequence value from PostgreSQL.
// Each call is guaranteed to return a unique, incrementing int64 regardless
// of concurrent callers — no application-level locking required.
func (r *repository) NextSpdNumber(ctx context.Context) (int64, error) {
	return r.q.NextSpdNumber(ctx)
}

// CreateTravelRecordsBulk inserts every record in [records] inside a single
// PostgreSQL transaction. Any failure triggers a full rollback of all preceding
// inserts — the database is never left in a partial state.
func (r *repository) CreateTravelRecordsBulk(ctx context.Context, records []*models.TravelRecord) error {
	if len(records) == 0 {
		return nil
	}

	tx, err := r.d.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("CreateTravelRecordsBulk: begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback() //nolint:errcheck
	}() // no-op after Commit; guard against any early return

	qtx := r.q.WithTx(tx)

	if err := inheritSpdBudgetTx(ctx, tx, records[0].SPDNumber, records); err != nil {
		return fmt.Errorf("CreateTravelRecordsBulk: %w", err)
	}

	for idx, record := range records {
		if record.ID == uuid.Nil {
			record.ID = uuid.New()
		}

		dbr, err := qtx.CreateTravelRecord(ctx, db.CreateTravelRecordParams{
			ID:               record.ID,
			SpdNumber:        toNullString(record.SPDNumber),
			EmployeeID:       record.EmployeeID,
			CreatorID:        record.CreatorID,
			StartDate:        toNullTime(record.StartDate),
			EndDate:          toNullTime(record.EndDate),
			Location:         toNullString(record.Location),
			Province:         toNullString(record.Province),
			Type:             toNullString(record.Type),
			Purpose:          toNullString(record.Purpose),
			Stakeholder:      toNullString(record.Stakeholder),
			Agenda:           toNullString(record.Agenda),
			Status:           toNullString(record.Status),
			IsViewed:         sql.NullBool{Bool: record.IsViewed, Valid: true},
			ReportStatus:     toNullString(record.ReportStatus),
			PaymentStatus:    toNullString(record.PaymentStatus),
			TotalCost:        toNullFloat(record.TotalCost),
			SuratTugasPath:   toNullString(record.SuratTugasPath),
			SuratTugasNumber: toNullString(record.SuratTugasNumber),
			SuratTugasDate:   toNullTime(record.SuratTugasDate),
		})
		if err != nil {
			return fmt.Errorf("CreateTravelRecordsBulk: insert record for employee %s: %w", record.EmployeeID, err)
		}

		if record.BudgetSource != "" && record.FinanceSourceID != nil && *record.FinanceSourceID != uuid.Nil {
			if _, err := tx.ExecContext(
				ctx,
				`UPDATE travel_records SET budget_source = $2, finance_source_id = $3 WHERE id = $1`,
				dbr.ID, record.BudgetSource, *record.FinanceSourceID,
			); err != nil {
				return fmt.Errorf("CreateTravelRecordsBulk: apply inherited budget for record %s: %w", dbr.ID, err)
			}
		}

		if idx > 0 {
			if _, err := tx.ExecContext(ctx, `UPDATE travel_records SET created_at = created_at + ($2 * interval '1 millisecond') WHERE id = $1`, dbr.ID, idx); err != nil {
				return fmt.Errorf("CreateTravelRecordsBulk: stagger created_at for record %s: %w", dbr.ID, err)
			}
		}

		// Sync the DB-assigned timestamps back onto the in-memory struct.
		originalLocations := record.Locations
		originalCost := record.Cost
		originalReport := record.Report
		inheritedBudget := record.BudgetSource
		inheritedFinID := record.FinanceSourceID
		*record = mapDBRecord(dbr)
		record.Locations = originalLocations
		record.Cost = originalCost
		record.Report = originalReport
		if inheritedBudget != "" {
			record.BudgetSource = inheritedBudget
		}
		if inheritedFinID != nil && *inheritedFinID != uuid.Nil {
			record.FinanceSourceID = inheritedFinID
		}

		for _, loc := range record.Locations {
			_, err := qtx.CreateTravelLocation(ctx, db.CreateTravelLocationParams{
				ID:             uuid.New(),
				TravelRecordID: record.ID,
				Location:       loc.Location,
				Province:       loc.Province,
				StartDate:      loc.StartDate,
				EndDate:        loc.EndDate,
			})
			if err != nil {
				return fmt.Errorf("CreateTravelRecordsBulk: insert location for record %s: %w", record.ID, err)
			}
		}

		if record.Cost != nil {
			_, err := qtx.CreateTravelCost(ctx, db.CreateTravelCostParams{
				TravelRecordID:     record.ID,
				TicketGo:           toNullFloat(record.Cost.TicketGo),
				TicketBack:         toNullFloat(record.Cost.TicketBack),
				DailyAllowanceDays: toNullInt32(record.Cost.DailyAllowanceDays),
				DailyAllowanceRate: toNullFloat(record.Cost.DailyAllowanceRate),
				HotelDays:          toNullInt32(record.Cost.HotelDays),
				HotelRate:          toNullFloat(record.Cost.HotelRate),
				LocalTransport:     toNullFloat(record.Cost.LocalTransport),
				RegionalTransport:  toNullFloat(record.Cost.RegionalTransport),
				TransportMode:      toNullString(record.Cost.TransportMode),
				TransportAmount:    toNullFloat(record.Cost.TransportAmount),
				OtherCost:          toNullFloat(record.Cost.OtherCost),
				OtherCostDesc:      toNullString(record.Cost.OtherCostDesc),
				ReceiptFiles:       toJsonbArray(record.Cost.ReceiptFiles),
				TicketGoFile:       toJsonb(record.Cost.TicketGoFile),
				TicketBackFile:     toJsonb(record.Cost.TicketBackFile),
				BoardingPassFile:   toJsonb(record.Cost.BoardingPassFile),
				HotelFile:          toJsonb(record.Cost.HotelFile),
				TransportFile:      toJsonb(record.Cost.TransportFile),
				AdditionalCosts:    toJsonbArray(record.Cost.AdditionalCosts),
				Details:            toJsonbArray(record.Cost.Details),
			})
			if err != nil {
				return fmt.Errorf("CreateTravelRecordsBulk: insert cost for record %s: %w", record.ID, err)
			}
		}

		if record.Report != nil {
			_, err := qtx.CreateTravelReport(ctx, db.CreateTravelReportParams{
				TravelRecordID: record.ID,
				Text:           toNullString(record.Report.Text),
				SubmittedAt:    toNullTime(record.Report.SubmittedAt),
				Files:          toJsonbArray(record.Report.Files),
				SppdFile:       toJsonb(record.Report.SppdFile),
				SuratTugasFile: toJsonb(record.Report.SuratTugasFile),
				PpkName:        toNullString(record.Report.PPKName),
				PpkNip:         toNullString(record.Report.PPKNIP),
				BendaharaName:  toNullString(record.Report.BendaharaName),
				BendaharaNip:   toNullString(record.Report.BendaharaNIP),
				TanggalMerah:   toJsonb(record.Report.TanggalMerah),
			})
			if err != nil {
				return fmt.Errorf("CreateTravelRecordsBulk: insert report for record %s: %w", record.ID, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("CreateTravelRecordsBulk: commit: %w", err)
	}
	return nil
}

func (r *repository) CreateTravelRecord(ctx context.Context, record *models.TravelRecord) error {
	tx, err := r.d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback() //nolint:errcheck
	}()

	qtx := r.q.WithTx(tx)

	if record.ID == uuid.Nil {
		record.ID = uuid.New()
	}

	if err := inheritSpdBudgetTx(ctx, tx, record.SPDNumber, []*models.TravelRecord{record}); err != nil {
		return fmt.Errorf("CreateTravelRecord: %w", err)
	}

	dbr, err := qtx.CreateTravelRecord(ctx, db.CreateTravelRecordParams{
		ID:               record.ID,
		SpdNumber:        toNullString(record.SPDNumber),
		EmployeeID:       record.EmployeeID,
		CreatorID:        record.CreatorID,
		StartDate:        toNullTime(record.StartDate),
		EndDate:          toNullTime(record.EndDate),
		Location:         toNullString(record.Location),
		Province:         toNullString(record.Province),
		Type:             toNullString(record.Type),
		Purpose:          toNullString(record.Purpose),
		Stakeholder:      toNullString(record.Stakeholder),
		Agenda:           toNullString(record.Agenda),
		Status:           toNullString(record.Status),
		IsViewed:         sql.NullBool{Bool: record.IsViewed, Valid: true},
		ReportStatus:     toNullString(record.ReportStatus),
		PaymentStatus:    toNullString(record.PaymentStatus),
		TotalCost:        toNullFloat(record.TotalCost),
		SuratTugasPath:   toNullString(record.SuratTugasPath),
		SuratTugasNumber: toNullString(record.SuratTugasNumber),
		SuratTugasDate:   toNullTime(record.SuratTugasDate),
	})
	if err != nil {
		return err
	}

	if record.BudgetSource != "" && record.FinanceSourceID != nil && *record.FinanceSourceID != uuid.Nil {
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE travel_records SET budget_source = $2, finance_source_id = $3 WHERE id = $1`,
			dbr.ID, record.BudgetSource, *record.FinanceSourceID,
		); err != nil {
			return fmt.Errorf("CreateTravelRecord: apply inherited budget: %w", err)
		}
	}

	// Preserve locations, cost, and report before mapping (mapDBRecord clears them as they aren't in the DB TravelRecord struct)
	originalLocations := record.Locations
	originalCost := record.Cost
	originalReport := record.Report
	inheritedBudget := record.BudgetSource
	inheritedFinID := record.FinanceSourceID
	*record = mapDBRecord(dbr)
	record.Locations = originalLocations
	record.Cost = originalCost
	record.Report = originalReport
	if inheritedBudget != "" {
		record.BudgetSource = inheritedBudget
	}
	if inheritedFinID != nil && *inheritedFinID != uuid.Nil {
		record.FinanceSourceID = inheritedFinID
	}

	// Create locations - only if they don't already exist or as a clean batch
	for _, loc := range record.Locations {
		locID := uuid.New()
		_, err := qtx.CreateTravelLocation(ctx, db.CreateTravelLocationParams{
			ID:             locID,
			TravelRecordID: record.ID,
			Location:       loc.Location,
			Province:       loc.Province,
			StartDate:      loc.StartDate,
			EndDate:        loc.EndDate,
		})
		if err != nil {
			return err
		}
	}

	if record.Cost != nil {
		_, err := qtx.CreateTravelCost(ctx, db.CreateTravelCostParams{
			TravelRecordID:     record.ID,
			TicketGo:           toNullFloat(record.Cost.TicketGo),
			TicketBack:         toNullFloat(record.Cost.TicketBack),
			DailyAllowanceDays: toNullInt32(record.Cost.DailyAllowanceDays),
			DailyAllowanceRate: toNullFloat(record.Cost.DailyAllowanceRate),
			HotelDays:          toNullInt32(record.Cost.HotelDays),
			HotelRate:          toNullFloat(record.Cost.HotelRate),
			LocalTransport:     toNullFloat(record.Cost.LocalTransport),
			RegionalTransport:  toNullFloat(record.Cost.RegionalTransport),
			TransportMode:      toNullString(record.Cost.TransportMode),
			TransportAmount:    toNullFloat(record.Cost.TransportAmount),
			OtherCost:          toNullFloat(record.Cost.OtherCost),
			OtherCostDesc:      toNullString(record.Cost.OtherCostDesc),
			ReceiptFiles:       toJsonbArray(record.Cost.ReceiptFiles),
			TicketGoFile:       toJsonb(record.Cost.TicketGoFile),
			TicketBackFile:     toJsonb(record.Cost.TicketBackFile),
			BoardingPassFile:   toJsonb(record.Cost.BoardingPassFile),
			HotelFile:          toJsonb(record.Cost.HotelFile),
			TransportFile:      toJsonb(record.Cost.TransportFile),
			AdditionalCosts:    toJsonbArray(record.Cost.AdditionalCosts),
			Details:            toJsonbArray(record.Cost.Details),
		})
		if err != nil {
			return err
		}
	}

	if record.Report != nil {
		_, err := qtx.CreateTravelReport(ctx, db.CreateTravelReportParams{
			TravelRecordID: record.ID,
			Text:           toNullString(record.Report.Text),
			SubmittedAt:    toNullTime(record.Report.SubmittedAt),
			Files:          toJsonbArray(record.Report.Files),
			SppdFile:       toJsonb(record.Report.SppdFile),
			SuratTugasFile: toJsonb(record.Report.SuratTugasFile),
			PpkName:        toNullString(record.Report.PPKName),
			PpkNip:         toNullString(record.Report.PPKNIP),
			BendaharaName:  toNullString(record.Report.BendaharaName),
			BendaharaNip:   toNullString(record.Report.BendaharaNIP),
			TanggalMerah:   toJsonb(record.Report.TanggalMerah),
		})
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func inheritSpdBudgetTx(ctx context.Context, tx *sql.Tx, spdNumber string, records []*models.TravelRecord) error {
	if strings.TrimSpace(spdNumber) == "" || len(records) == 0 {
		return nil
	}
	var existingBudget sql.NullString
	var existingFinID uuid.NullUUID
	err := tx.QueryRowContext(
		ctx,
		`SELECT budget_source, finance_source_id
		 FROM travel_records
		 WHERE spd_number = $1
		   AND deleted_at IS NULL
		   AND budget_source IS NOT NULL
		   AND finance_source_id IS NOT NULL
		 ORDER BY updated_at DESC
		 LIMIT 1`,
		spdNumber,
	).Scan(&existingBudget, &existingFinID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if !existingBudget.Valid || !existingFinID.Valid {
		return nil
	}
	finID := existingFinID.UUID
	for _, rec := range records {
		if rec.BudgetSource == "" && (rec.FinanceSourceID == nil || *rec.FinanceSourceID == uuid.Nil) {
			rec.BudgetSource = existingBudget.String
			idCopy := finID
			rec.FinanceSourceID = &idCopy
		}
	}
	return nil
}

func (r *repository) loadBudgetFieldsByRecordIDs(ctx context.Context, recordIDs []uuid.UUID) (map[uuid.UUID]string, map[uuid.UUID]*uuid.UUID) {
	budgetMap := make(map[uuid.UUID]string, len(recordIDs))
	finMap := make(map[uuid.UUID]*uuid.UUID, len(recordIDs))
	if len(recordIDs) == 0 {
		return budgetMap, finMap
	}
	rows, err := r.d.QueryContext(
		ctx,
		`SELECT id, budget_source, finance_source_id
		 FROM travel_records
		 WHERE id = ANY($1) AND deleted_at IS NULL`,
		pq.Array(recordIDs),
	)
	if err != nil {
		return budgetMap, finMap
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var bs sql.NullString
		var fs uuid.NullUUID
		if err := rows.Scan(&id, &bs, &fs); err != nil {
			continue
		}
		if bs.Valid {
			budgetMap[id] = bs.String
		}
		if fs.Valid {
			fid := fs.UUID
			finMap[id] = &fid
		}
	}
	return budgetMap, finMap
}

func isStandardSpdFormat(spd string) bool {
	if !strings.HasPrefix(spd, "ID-SPJ-") {
		return false
	}
	num := strings.TrimPrefix(spd, "ID-SPJ-")
	if num == "" {
		return false
	}
	for i := 0; i < len(num); i++ {
		if num[i] < '0' || num[i] > '9' {
			return false
		}
	}
	return true
}

// SyncReportBySpd executes an optimized O(1) bulk update via SQL directly.
// It syncs collaborative report content (report text, documentation files,
// report status, and signatories) across active siblings sharing the same SPD
// AND the same Pimpinan vs non-Pimpinan classification, while preserving each
// employee's own Surat Tugas and SPPD files/numbers.
func (r *repository) SyncReportBySpd(ctx context.Context, spd string, src *models.TravelRecord) error {
	if src == nil || src.Report == nil || spd == "" {
		return nil
	}

	tx, err := r.d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback() //nolint:errcheck
	}()

	// Determine whether source employee is Pimpinan so Pimpinan & Staff reports stay separate.
	var srcIsPimpinan bool
	if err := tx.QueryRowContext(
		ctx,
		`SELECT COALESCE(LOWER(TRIM(role)) = 'pimpinan', FALSE) FROM users WHERE id = $1`,
		src.EmployeeID,
	).Scan(&srcIsPimpinan); err != nil {
		srcIsPimpinan = strings.EqualFold(strings.TrimSpace(src.Employee.Role), "pimpinan")
	}

	// 1. Update shared report_status on matching-classification sibling travel_records
	// without overwriting per-employee ST fields.
	_, err = tx.ExecContext(ctx, `
		UPDATE travel_records tr SET
			report_status = COALESCE(NULLIF($2, ''), tr.report_status),
			updated_at = CURRENT_TIMESTAMP
		FROM users u
		WHERE tr.employee_id = u.id
		  AND tr.spd_number = $1
		  AND tr.deleted_at IS NULL
		  AND tr.id != $3
		  AND COALESCE(LOWER(TRIM(u.role)) = 'pimpinan', FALSE) = $4
	`, spd, src.ReportStatus, src.ID, srcIsPimpinan)
	if err != nil {
		return fmt.Errorf("sync travel_records: %w", err)
	}

	// 2. Upsert collaborative report text & documentation files onto matching-classification siblings
	// without overwriting per-employee sppd_file, surat_tugas_file, or tanggal_merah.
	_, err = tx.ExecContext(ctx, `
		INSERT INTO travel_reports (
			travel_record_id, text, submitted_at, files, sppd_file, surat_tugas_file,
			ppk_name, ppk_nip, bendahara_name, bendahara_nip, tanggal_merah
		)
		SELECT
			tr.id, $2, $3, $4, '{}'::jsonb, '{}'::jsonb, $5, $6, $7, $8, '[]'::jsonb
		FROM travel_records tr
		JOIN users u ON u.id = tr.employee_id
		WHERE tr.spd_number = $1
		  AND tr.deleted_at IS NULL
		  AND tr.id != $9
		  AND COALESCE(LOWER(TRIM(u.role)) = 'pimpinan', FALSE) = $10
		ON CONFLICT (travel_record_id) DO UPDATE SET
			text = EXCLUDED.text,
			submitted_at = EXCLUDED.submitted_at,
			files = EXCLUDED.files,
			ppk_name = COALESCE(NULLIF(EXCLUDED.ppk_name, ''), travel_reports.ppk_name),
			ppk_nip = COALESCE(NULLIF(EXCLUDED.ppk_nip, ''), travel_reports.ppk_nip),
			bendahara_name = COALESCE(NULLIF(EXCLUDED.bendahara_name, ''), travel_reports.bendahara_name),
			bendahara_nip = COALESCE(NULLIF(EXCLUDED.bendahara_nip, ''), travel_reports.bendahara_nip)
	`,
		spd,
		toNullString(src.Report.Text),
		toNullTime(src.Report.SubmittedAt),
		toJsonbArray(src.Report.Files),
		toNullString(src.Report.PPKName),
		toNullString(src.Report.PPKNIP),
		toNullString(src.Report.BendaharaName),
		toNullString(src.Report.BendaharaNIP),
		src.ID,
		srcIsPimpinan,
	)
	if err != nil {
		return fmt.Errorf("sync travel_reports upsert: %w", err)
	}

	return tx.Commit()
}

func (r *repository) GetTravelRecords(ctx context.Context, filters map[string]interface{}) ([]models.TravelRecord, error) {
	var statusFilter string
	if status, ok := filters["status"]; ok && status != "" {
		statusFilter, _ = status.(string) //nolint:errcheck
	}
	var spdFilter string
	if spd, ok := filters["spd"]; ok && spd != "" {
		spdFilter, _ = spd.(string) //nolint:errcheck
	}

	limit := 1000
	if l, ok := filters["limit"]; ok && l != "" {
		lStr, _ := l.(string) //nolint:errcheck
		if parsedLimit, err := strconv.Atoi(lStr); err == nil {
			limit = parsedLimit
		}
	}

	var dbrs []db.TravelRecord
	var err error

	if spdFilter != "" {
		// Use the optimized query that filters by SPD at the database level
		dbrs, err = r.q.GetRecordsBySPDs(ctx, []string{spdFilter})
		if err != nil {
			return nil, err
		}

		// Apply status filter in-memory if it exists
		if statusFilter != "" {
			var filtered []db.TravelRecord
			for _, dbr := range dbrs {
				if fromNullString(dbr.Status) == statusFilter {
					filtered = append(filtered, dbr)
				}
			}
			dbrs = filtered
		}
	} else {
		// Fallback to the paginated/limited query if no specific SPD is requested
		// Need a custom query if limit is dynamic, but since we rely on sqlc let's see.
		// For now we just return standard limited records.
		dbrs, err = r.q.GetTravelRecords(ctx, statusFilter)
		if err != nil {
			return nil, err
		}
		if len(dbrs) > limit {
			dbrs = dbrs[:limit]
		}
	}

	if len(dbrs) == 0 {
		return []models.TravelRecord{}, nil
	}

	var recordIDs []uuid.UUID
	var userIDs []uuid.UUID
	userIDMap := make(map[uuid.UUID]bool)

	for _, rec := range dbrs {
		recordIDs = append(recordIDs, rec.ID)

		if !userIDMap[rec.EmployeeID] {
			userIDs = append(userIDs, rec.EmployeeID)
			userIDMap[rec.EmployeeID] = true
		}
		if !userIDMap[rec.CreatorID] {
			userIDs = append(userIDs, rec.CreatorID)
			userIDMap[rec.CreatorID] = true
		}
	}

	// Fetch dynamic sequence numbers in bulk
	var seqNumbers []db.GetSequenceNumbersRow
	if len(recordIDs) > 0 {
		var errSeq error
		seqNumbers, errSeq = r.q.GetSequenceNumbers(ctx, recordIDs)
		if errSeq != nil {
			fmt.Printf("GetSequenceNumbers err: %v\n", errSeq)
		}
	}
	seqMap := make(map[uuid.UUID]int)
	for _, sq := range seqNumbers {
		seqMap[sq.ID] = int(sq.SequenceNumber)
	}

	// Fetch Users in Bulk
	var users []db.User
	if len(userIDs) > 0 {
		var errU error
		users, errU = r.q.GetUsersByIDs(ctx, userIDs)
		if errU != nil {
			fmt.Printf("GetUsersByIDs err: %v\n", errU)
		}
	}
	userMap := make(map[uuid.UUID]models.User)
	for _, u := range users {
		userMap[u.ID] = mapDBUser(u)
	}

	// Fetch Costs in Bulk
	var costs []db.TravelCost
	if len(recordIDs) > 0 {
		var errC error
		costs, errC = r.q.GetTravelCostsByRecordIDs(ctx, recordIDs)
		if errC != nil {
			fmt.Printf("GetTravelCosts err: %v\n", errC)
		}
	}
	costMap := make(map[uuid.UUID]*models.TravelCost)
	for _, c := range costs {
		mc := mapDBCost(c)

		// SECURITY & PERFORMANCE: DO NOT return huge Base64 PDF/Image files in the bulk list response!
		mc.TransportFile = nil
		mc.HotelFile = nil
		mc.BoardingPassFile = nil
		mc.TicketBackFile = nil
		mc.TicketGoFile = nil
		mc.ReceiptFiles = nil

		costMap[c.TravelRecordID] = &mc
	}

	// Fetch Reports in Bulk
	var reports []db.TravelReport
	if len(recordIDs) > 0 {
		var errR error
		reports, errR = r.q.GetTravelReportsByRecordIDs(ctx, recordIDs)
		if errR != nil {
			fmt.Printf("GetTravelReports err: %v\n", errR)
		}
	}
	reportMap := make(map[uuid.UUID]*models.TravelReport)
	for _, rep := range reports {
		mr := mapDBReport(rep)

		// SECURITY & PERFORMANCE: Strip huge Base64 files from Report bulk response
		mr.Files = nil
		mr.SppdFile = nil
		mr.SuratTugasFile = nil

		reportMap[rep.TravelRecordID] = &mr
	}

	// Fetch Locations in Bulk
	var locs []db.TravelLocation
	if len(recordIDs) > 0 {
		var errL error
		locs, errL = r.q.GetTravelLocationsByRecordIDs(ctx, recordIDs)
		if errL != nil {
			fmt.Printf("GetTravelLocations err: %v\n", errL)
		}
	}
	locMap := make(map[uuid.UUID][]models.TravelLocation)
	for _, l := range locs {
		locMap[l.TravelRecordID] = append(locMap[l.TravelRecordID], mapDBLocation(l))
	}

	budgetMap, finMap := r.loadBudgetFieldsByRecordIDs(ctx, recordIDs)

	var travelRecords []models.TravelRecord
	for _, dbr := range dbrs {
		tr := mapDBRecord(dbr)

		if bs, ok := budgetMap[dbr.ID]; ok {
			tr.BudgetSource = bs
		}
		if fs, ok := finMap[dbr.ID]; ok {
			tr.FinanceSourceID = fs
		}

		if u, ok := userMap[dbr.EmployeeID]; ok {
			tr.Employee = u
		}
		if u, ok := userMap[dbr.CreatorID]; ok {
			tr.Creator = u
		}
		if c, ok := costMap[dbr.ID]; ok {
			tr.Cost = c
		}
		if rep, ok := reportMap[dbr.ID]; ok {
			tr.Report = rep
		}
		if strings.TrimSpace(tr.SuratTugasPath) != "" {
			if tr.Report == nil {
				tr.Report = &models.TravelReport{
					TravelRecordID:    tr.ID,
					HasSuratTugasFile: true,
				}
			} else {
				tr.Report.HasSuratTugasFile = true
			}
		}
		if l, ok := locMap[dbr.ID]; ok {
			tr.Locations = l
		}

		if seq, ok := seqMap[dbr.ID]; ok {
			tr.SequenceNumber = seq
		}

		travelRecords = append(travelRecords, tr)
	}

	return travelRecords, nil
}

func (r *repository) RecalculateSequenceNumbers(ctx context.Context) ([]uuid.UUID, error) {
	query := `
		WITH group_min_time AS (
			SELECT spd_number, MIN(created_at) as min_time
			FROM travel_records
			WHERE deleted_at IS NULL
			GROUP BY spd_number
		),
		ranked_records AS (
			SELECT 
				t.id, 
				ROW_NUMBER() OVER (
					ORDER BY g.min_time ASC, t.spd_number ASC, CASE WHEN t.employee_id = t.creator_id THEN 0 ELSE 1 END ASC, t.created_at ASC, t.id ASC
				) as dynamic_sequence
			FROM travel_records t
			JOIN group_min_time g ON t.spd_number = g.spd_number
			WHERE t.deleted_at IS NULL
		)
		UPDATE travel_records tr
		SET sequence_number = r.dynamic_sequence
		FROM ranked_records r
		WHERE tr.id = r.id AND (tr.sequence_number IS NULL OR tr.sequence_number != r.dynamic_sequence)
		RETURNING tr.id
	`
	rows, err := r.d.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var updatedIDs []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err == nil {
			updatedIDs = append(updatedIDs, id)
		}
	}
	return updatedIDs, rows.Err()
}

func (r *repository) GetTravelRecordByID(ctx context.Context, id uuid.UUID) (*models.TravelRecord, error) {
	dbr, err := r.q.GetTravelRecordByID(ctx, id)
	if err != nil {
		return nil, err
	}

	rec := mapDBRecord(dbr)
	recPtr := &rec

	// budget_source dan finance_source_id dibaca langsung agar query SQLC
	// lama tetap backward-compatible dengan migration 000025/000026.
	var budgetSource sql.NullString
	var financeSourceID uuid.NullUUID
	if errBudget := r.d.QueryRowContext(
		ctx,
		`SELECT budget_source, finance_source_id
		 FROM travel_records
		 WHERE id = $1 AND deleted_at IS NULL`,
		recPtr.ID,
	).Scan(&budgetSource, &financeSourceID); errBudget == nil {
		recPtr.BudgetSource = fromNullString(budgetSource)
		if financeSourceID.Valid {
			fid := financeSourceID.UUID
			recPtr.FinanceSourceID = &fid
		}
	}

	emp, errEmp := r.GetUserByID(ctx, recPtr.EmployeeID)
	if errEmp != nil {
		fmt.Printf("GetUserByID err: %v\n", errEmp)
	}
	if emp != nil {
		recPtr.Employee = *emp
	}

	creator, errCr := r.GetUserByID(ctx, recPtr.CreatorID)
	if errCr != nil {
		fmt.Printf("GetUserByID err: %v\n", errCr)
	}
	if creator != nil {
		recPtr.Creator = *creator
	}

	dbc, err := r.q.GetTravelCostByRecordID(ctx, recPtr.ID)
	if err == nil {
		cost := mapDBCost(dbc)
		recPtr.Cost = &cost
	}

	dbrep, err := r.q.GetTravelReportByRecordID(ctx, recPtr.ID)
	if err == nil {
		rep := mapDBReport(dbrep)
		recPtr.Report = &rep
	}
	if strings.TrimSpace(recPtr.SuratTugasPath) != "" {
		if recPtr.Report == nil {
			recPtr.Report = &models.TravelReport{TravelRecordID: recPtr.ID}
		}
		if !recPtr.Report.HasSuratTugasFile {
			recPtr.Report.SuratTugasFile = buildSuratTugasFileJSON(recPtr.SuratTugasPath)
			recPtr.Report.HasSuratTugasFile = true
		}
	}

	dbls, err := r.q.GetTravelLocationsByRecordID(ctx, recPtr.ID)
	if err == nil {
		locs := make([]models.TravelLocation, len(dbls))
		for j, dbl := range dbls {
			locs[j] = mapDBLocation(dbl)
		}
		recPtr.Locations = locs
	}

	return recPtr, nil
}

func (r *repository) GetDashboardSummary(ctx context.Context, role string, userIDStr string) (*models.DashboardSummary, error) {
	summary := &models.DashboardSummary{}

	var nullUserID uuid.NullUUID
	if (role == "protokol" || role == "staf" || role == "pimpinan") && userIDStr != "" {
		if uid, err := uuid.Parse(userIDStr); err == nil {
			nullUserID = uuid.NullUUID{UUID: uid, Valid: true}
		}
	}

	var wg sync.WaitGroup
	var errs []error
	var errMu sync.Mutex

	// 1. Total Trips
	wg.Add(1)
	go func() {
		defer wg.Done()
		total, err := r.q.GetTotalTripsCount(ctx, nullUserID)
		if err != nil {
			errMu.Lock()
			errs = append(errs, fmt.Errorf("GetTotalTripsCount: %w", err))
			errMu.Unlock()
		} else {
			summary.TotalTrips = total
		}
	}()

	// 2. Active Trips
	wg.Add(1)
	go func() {
		defer wg.Done()
		active, err := r.q.GetActiveTripsCount(ctx, nullUserID)
		if err != nil {
			errMu.Lock()
			errs = append(errs, fmt.Errorf("GetActiveTripsCount: %w", err))
			errMu.Unlock()
		} else {
			summary.ActiveTrips = active
		}
	}()

	// 3 & 4. Status Counts + Report Counts (dihitung per kegiatan/SPD + Dalam Kota agar konsisten dengan Verifikasi)
	wg.Add(1)
	go func() {
		defer wg.Done()
		statusCompleted, statusInProgress, statusAssigned, statusRejected, reportCompleted, reportPending, err := r.getDashboardTripCounts(ctx, nullUserID)
		if err != nil {
			errMu.Lock()
			errs = append(errs, fmt.Errorf("getDashboardTripCounts: %w", err))
			errMu.Unlock()
		} else {
			summary.StatusCompleted = statusCompleted
			summary.StatusInProgress = statusInProgress
			summary.StatusAssigned = statusAssigned
			summary.StatusRejected = statusRejected
			summary.ReportCompleted = reportCompleted
			summary.ReportPending = reportPending
		}
	}()

	// 5. Recent Records
	wg.Add(1)
	go func() {
		defer wg.Done()
		dbRecs, err := r.q.GetRecentRecords(ctx, nullUserID)
		if err != nil {
			errMu.Lock()
			errs = append(errs, fmt.Errorf("GetRecentRecords: %w", err))
			errMu.Unlock()
		} else {
			recs := make([]models.TravelRecord, len(dbRecs))
			var userIDs []uuid.UUID
			var recentRecordIDs []uuid.UUID
			userSet := make(map[uuid.UUID]bool)
			for _, dbRec := range dbRecs {
				recentRecordIDs = append(recentRecordIDs, dbRec.ID)
				if !userSet[dbRec.EmployeeID] {
					userIDs = append(userIDs, dbRec.EmployeeID)
					userSet[dbRec.EmployeeID] = true
				}
			}

			userMap := make(map[uuid.UUID]models.User)
			if len(userIDs) > 0 {
				if users, err := r.q.GetUsersByIDs(ctx, userIDs); err == nil {
					for _, u := range users {
						userMap[u.ID] = mapDBUser(u)
					}
				}
			}

			recentReportMap := make(map[uuid.UUID]*models.TravelReport)
			if len(recentRecordIDs) > 0 {
				if reps, err := r.q.GetTravelReportsByRecordIDs(ctx, recentRecordIDs); err == nil {
					for _, rep := range reps {
						mr := mapDBReport(rep)
						mr.Files = nil
						mr.SppdFile = nil
						mr.SuratTugasFile = nil
						mr.TanggalMerah = nil
						recentReportMap[rep.TravelRecordID] = &mr
					}
				}
			}

			for i, dbRec := range dbRecs {
				rec := mapDBRecord(dbRec)
				if emp, ok := userMap[rec.EmployeeID]; ok {
					rec.Employee = emp
				}
				if rep, ok := recentReportMap[rec.ID]; ok {
					rec.Report = rep
				}
				recs[i] = rec
			}
			summary.RecentRecords = recs
		}
	}()

	// 6. Budgets
	wg.Add(1)
	go func() {
		defer wg.Done()
		dbBudgets, err := r.q.GetDashboardBudgets(ctx, nullUserID)
		if err != nil {
			errMu.Lock()
			errs = append(errs, fmt.Errorf("GetDashboardBudgets: %w", err))
			errMu.Unlock()
		} else {
			budgets := make([]models.DashboardBudget, len(dbBudgets))
			for i, dbb := range dbBudgets {
				budgets[i] = models.DashboardBudget{
					Year:  int(dbb.Year),
					Month: int(dbb.Month),
					Total: dbb.Total,
				}
			}
			summary.Budgets = budgets
		}
	}()

	// 7. Spending Breakdown, Monthly Trend & Top Destinations
	wg.Add(1)
	go func() {
		defer wg.Done()
		breakdown, monthly, topDest, err := r.getSpendingAnalytics(ctx, nullUserID)
		if err != nil {
			errMu.Lock()
			errs = append(errs, fmt.Errorf("getSpendingAnalytics: %w", err))
			errMu.Unlock()
		} else {
			summary.SpendingBreakdown = breakdown
			summary.MonthlyTrend = monthly
			summary.TopDestinations = topDest
		}
	}()

	// 8. Category Budgets (Dalkot, Luar Kota, Luar Negeri)
	wg.Add(1)
	go func() {
		defer wg.Done()
		catBudgets, err := r.getCategoryBudgets(ctx, nullUserID)
		if err != nil {
			errMu.Lock()
			errs = append(errs, fmt.Errorf("getCategoryBudgets: %w", err))
			errMu.Unlock()
		} else {
			summary.CategoryBudgets = catBudgets
		}
	}()

	wg.Wait()

	if len(errs) > 0 {
		fmt.Printf("[Dashboard Summary] Encountered %d errors during aggregation. Partial data will be returned. First error: %v\n", len(errs), errs[0])
	}

	return summary, nil
}

func (r *repository) getDashboardTripCounts(ctx context.Context, nullUserID uuid.NullUUID) (statusCompleted, statusInProgress, statusAssigned, statusRejected, reportCompleted, reportPending int64, err error) {
	var userParam interface{}
	if nullUserID.Valid {
		userParam = nullUserID.UUID
	}

	// 1. Perjalanan Luar Kota & Luar Negeri (dikelompokkan per SPD/kegiatan)
	trQuery := `
		WITH grouped AS (
			SELECT
				COALESCE(NULLIF(TRIM(spd_number), ''), id::text) AS trip_key,
				BOOL_AND(COALESCE(payment_status, '') = 'Paid') AS all_paid,
				BOOL_OR(COALESCE(status, '') = 'Rejected') AS any_rejected,
				BOOL_OR(COALESCE(status, '') IN ('Approved', 'Submitted') OR COALESCE(report_status, '') = 'Completed') AS any_in_progress,
				BOOL_AND(COALESCE(report_status, '') = 'Completed') AS all_report_completed
			FROM travel_records
			WHERE deleted_at IS NULL
			  AND ($1::uuid IS NULL OR employee_id = $1::uuid OR creator_id = $1::uuid)
			GROUP BY 1
		)
		SELECT
			COALESCE(SUM(CASE WHEN all_paid THEN 1 ELSE 0 END), 0)::BIGINT,
			COALESCE(SUM(CASE WHEN NOT all_paid AND NOT any_rejected AND any_in_progress THEN 1 ELSE 0 END), 0)::BIGINT,
			COALESCE(SUM(CASE WHEN NOT all_paid AND NOT any_rejected AND NOT any_in_progress THEN 1 ELSE 0 END), 0)::BIGINT,
			COALESCE(SUM(CASE WHEN NOT all_paid AND any_rejected THEN 1 ELSE 0 END), 0)::BIGINT,
			COALESCE(SUM(CASE WHEN all_report_completed THEN 1 ELSE 0 END), 0)::BIGINT,
			COALESCE(SUM(CASE WHEN NOT all_report_completed THEN 1 ELSE 0 END), 0)::BIGINT
		FROM grouped
	`
	if err = r.d.QueryRowContext(ctx, trQuery, userParam).Scan(
		&statusCompleted, &statusInProgress, &statusAssigned, &statusRejected, &reportCompleted, &reportPending,
	); err != nil {
		return 0, 0, 0, 0, 0, 0, err
	}

	// 2. Perjalanan Dalam Kota (dalkot_records, 1 baris = 1 kegiatan)
	var dCompleted, dInProgress, dAssigned, dRejected, dRepDone, dRepPend int64
	var dalkotQuery string
	var dErr error
	if nullUserID.Valid {
		dalkotQuery = `
			SELECT
				COALESCE(SUM(CASE WHEN COALESCE(dr.status, '') = 'Sukses' AND COALESCE(dr.payment_status, '') = 'Paid' THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(dr.status, '') = 'Pending' OR (COALESCE(dr.status, '') = 'Sukses' AND COALESCE(dr.payment_status, '') <> 'Paid') THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(dr.status, '') NOT IN ('Sukses', 'Pending', 'Ditolak') THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(dr.status, '') = 'Ditolak' THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(dr.status, '') IN ('Pending', 'Sukses') THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(dr.status, '') NOT IN ('Pending', 'Sukses') THEN 1 ELSE 0 END), 0)::BIGINT
			FROM dalkot_records dr
			WHERE EXISTS (
				SELECT 1 FROM dalkot_record_officers dro
				WHERE dro.dalkot_id = dr.id AND dro.employee_id = $1::uuid
			)
		`
		dErr = r.d.QueryRowContext(ctx, dalkotQuery, userParam).Scan(
			&dCompleted, &dInProgress, &dAssigned, &dRejected, &dRepDone, &dRepPend,
		)
	} else {
		dalkotQuery = `
			SELECT
				COALESCE(SUM(CASE WHEN COALESCE(status, '') = 'Sukses' AND COALESCE(payment_status, '') = 'Paid' THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(status, '') = 'Pending' OR (COALESCE(status, '') = 'Sukses' AND COALESCE(payment_status, '') <> 'Paid') THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(status, '') NOT IN ('Sukses', 'Pending', 'Ditolak') THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(status, '') = 'Ditolak' THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(status, '') IN ('Pending', 'Sukses') THEN 1 ELSE 0 END), 0)::BIGINT,
				COALESCE(SUM(CASE WHEN COALESCE(status, '') NOT IN ('Pending', 'Sukses') THEN 1 ELSE 0 END), 0)::BIGINT
			FROM dalkot_records
		`
		dErr = r.d.QueryRowContext(ctx, dalkotQuery).Scan(
			&dCompleted, &dInProgress, &dAssigned, &dRejected, &dRepDone, &dRepPend,
		)
	}
	if dErr == nil {
		statusCompleted += dCompleted
		statusInProgress += dInProgress
		statusAssigned += dAssigned
		statusRejected += dRejected
		reportCompleted += dRepDone
		reportPending += dRepPend
	}

	return statusCompleted, statusInProgress, statusAssigned, statusRejected, reportCompleted, reportPending, nil
}

func (r *repository) getCategoryBudgets(ctx context.Context, nullUserID uuid.NullUUID) ([]models.DashboardCategoryBudget, error) {
	var userParam interface{}
	if nullUserID.Valid {
		userParam = nullUserID.UUID
	}

	type catKey struct {
		category string
		year     int
		month    int
	}
	agg := make(map[catKey]*models.DashboardCategoryBudget)
	addEntry := func(cat string, year, month int, count int64, total float64) {
		k := catKey{category: cat, year: year, month: month}
		if existing, ok := agg[k]; ok {
			existing.Count += count
			existing.Total += total
		} else {
			agg[k] = &models.DashboardCategoryBudget{
				Category: cat,
				Year:     year,
				Month:    month,
				Count:    count,
				Total:    total,
			}
		}
	}

	// 1. Travel Records (Luar Kota, Luar Negeri, dan Dalam Kota bila ada di travel_records)
	trQuery := `
		SELECT
			CASE
				WHEN LOWER(TRIM(COALESCE(type, ''))) IN ('luar_negeri', 'luar negeri') THEN 'luar_negeri'
				WHEN LOWER(TRIM(COALESCE(type, ''))) IN ('dalam_kota', 'dalam kota', 'dalkot') THEN 'dalkot'
				ELSE 'luar_kota'
			END AS category,
			EXTRACT(YEAR FROM COALESCE(start_date, created_at))::INT AS year,
			EXTRACT(MONTH FROM COALESCE(start_date, created_at))::INT AS month,
			COUNT(DISTINCT COALESCE(NULLIF(TRIM(spd_number), ''), id::text))::BIGINT AS cnt,
			COALESCE(SUM(total_cost), 0)::FLOAT8 AS total
		FROM travel_records
		WHERE deleted_at IS NULL
		  AND status <> 'Rejected'
		  AND ($1::uuid IS NULL OR employee_id = $1::uuid OR creator_id = $1::uuid)
		GROUP BY 1, 2, 3
	`
	trRows, err := r.d.QueryContext(ctx, trQuery, userParam)
	if err != nil {
		return nil, err
	}
	defer trRows.Close()

	for trRows.Next() {
		var cat string
		var year, month int
		var cnt int64
		var total float64
		if err := trRows.Scan(&cat, &year, &month, &cnt, &total); err != nil {
			continue
		}
		addEntry(cat, year, month, cnt, total)
	}

	// 2. Dalkot Records (tabel khusus Perjadin Dalam Kota: Transport/SPJ + Uang Harian/Riil)
	var dalkotQuery string
	var dalkotRows *sql.Rows
	if nullUserID.Valid {
		dalkotQuery = `
			SELECT
				EXTRACT(YEAR FROM COALESCE(dr.service_date, dr.created_at::date))::INT AS year,
				EXTRACT(MONTH FROM COALESCE(dr.service_date, dr.created_at::date))::INT AS month,
				COUNT(DISTINCT dr.id)::BIGINT AS cnt,
				COALESCE(SUM(COALESCE(dr.total_spj_amount, 0) + COALESCE(dr.total_riil_amount, 0)), 0)::FLOAT8 AS total
			FROM dalkot_records dr
			WHERE COALESCE(dr.status, '') <> 'Ditolak'
			  AND EXISTS (
				SELECT 1 FROM dalkot_record_officers dro
				WHERE dro.dalkot_id = dr.id AND dro.employee_id = $1::uuid
			)
			GROUP BY 1, 2
		`
		dalkotRows, err = r.d.QueryContext(ctx, dalkotQuery, userParam)
	} else {
		dalkotQuery = `
			SELECT
				EXTRACT(YEAR FROM COALESCE(service_date, created_at::date))::INT AS year,
				EXTRACT(MONTH FROM COALESCE(service_date, created_at::date))::INT AS month,
				COUNT(*)::BIGINT AS cnt,
				COALESCE(SUM(COALESCE(total_spj_amount, 0) + COALESCE(total_riil_amount, 0)), 0)::FLOAT8 AS total
			FROM dalkot_records
			WHERE COALESCE(status, '') <> 'Ditolak'
			GROUP BY 1, 2
		`
		dalkotRows, err = r.d.QueryContext(ctx, dalkotQuery)
	}
	if err == nil {
		defer dalkotRows.Close()
		for dalkotRows.Next() {
			var year, month int
			var cnt int64
			var total float64
			if err := dalkotRows.Scan(&year, &month, &cnt, &total); err != nil {
				continue
			}
			addEntry("dalkot", year, month, cnt, total)
		}
	}

	result := make([]models.DashboardCategoryBudget, 0, len(agg))
	for _, v := range agg {
		result = append(result, *v)
	}
	return result, nil
}

func (r *repository) getSpendingAnalytics(ctx context.Context, nullUserID uuid.NullUUID) ([]models.SpendingCategory, []models.MonthlySpending, []models.DestinationSpending, error) {
	query := `
		SELECT
			COALESCE(EXTRACT(YEAR FROM tr.start_date)::int, 0),
			COALESCE(EXTRACT(MONTH FROM tr.start_date)::int, 0),
			COALESCE(NULLIF(TRIM(tr.province), ''), COALESCE(NULLIF(TRIM(tr.location), ''), 'Lainnya')),
			COALESCE(tr.total_cost, 0)::float8,
			COALESCE(tc.daily_allowance_days, 0),
			COALESCE(tc.daily_allowance_rate, 0)::float8,
			COALESCE(tc.hotel_days, 0),
			COALESCE(tc.hotel_rate, 0)::float8,
			COALESCE(tc.ticket_go, 0)::float8,
			COALESCE(tc.ticket_back, 0)::float8,
			COALESCE(tc.local_transport, 0)::float8,
			COALESCE(tc.regional_transport, 0)::float8,
			COALESCE(tc.transport_amount, 0)::float8,
			COALESCE(tc.other_cost, 0)::float8,
			tc.details,
			tc.additional_costs
		FROM travel_records tr
		LEFT JOIN travel_costs tc ON tc.travel_record_id = tr.id
		WHERE tr.deleted_at IS NULL
		  AND tr.status <> 'Rejected'
		  AND ($1::uuid IS NULL OR tr.employee_id = $1::uuid)
	`

	var userParam interface{}
	if nullUserID.Valid {
		userParam = nullUserID.UUID
	}

	rows, err := r.d.QueryContext(ctx, query, userParam)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rows.Close()

	var totalHarian, totalHotel, totalTiket, totalTransport, totalLainnya float64
	monthlyMap := make(map[string]*models.MonthlySpending)
	destMap := make(map[string]*models.DestinationSpending)
	monthNames := []string{"", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

	type costDetailJSON struct {
		TransportMode         string  `json:"transportMode"`
		RegionalTransportType string  `json:"regionalTransportType"`
		LocalTransportType    string  `json:"localTransportType"`
		TicketGo              float64 `json:"ticketGo"`
		TicketBack            float64 `json:"ticketBack"`
		HotelDays             int     `json:"hotelDays"`
		HotelRate             float64 `json:"hotelRate"`
		TransportAmount       float64 `json:"transportAmount"`
		LocalTransportAmount  float64 `json:"localTransportAmount"`
		AdditionalCosts       []struct {
			Name       string  `json:"name"`
			Category   string  `json:"category"`
			Amount     float64 `json:"amount"`
			TicketGo   float64 `json:"ticketGo"`
			TicketBack float64 `json:"ticketBack"`
			HotelDays  int     `json:"hotelDays"`
			HotelRate  float64 `json:"hotelRate"`
		} `json:"additionalCosts"`
	}

	for rows.Next() {
		var year, month int
		var province string
		var recordTotalCost float64
		var dailyDays, hotelDays int
		var dailyRate, hotelRate, ticketGo, ticketBack, localTrans, regTrans, transAmt, otherCost float64
		var detailsRaw, addCostsRaw []byte

		if err := rows.Scan(
			&year, &month, &province, &recordTotalCost,
			&dailyDays, &dailyRate, &hotelDays, &hotelRate,
			&ticketGo, &ticketBack, &localTrans, &regTrans, &transAmt, &otherCost,
			&detailsRaw, &addCostsRaw,
		); err != nil {
			return nil, nil, nil, err
		}

		harian := float64(dailyDays) * dailyRate
		var hotel, tiket, transport, lainnya float64

		var details []costDetailJSON
		if len(detailsRaw) > 0 {
			_ = json.Unmarshal(detailsRaw, &details)
		}

		if len(details) > 0 {
			for _, d := range details {
				hotel += float64(d.HotelDays) * d.HotelRate
				isCarMode := d.TransportMode == "Mobil"
				if !isCarMode {
					tiket += d.TicketGo + d.TicketBack
				}
				isRegionalAtCost := d.RegionalTransportType == "at_cost" || d.RegionalTransportType == "add_cost"
				if !isRegionalAtCost {
					transport += d.TransportAmount
				}
				for _, ac := range d.AdditionalCosts {
					switch ac.Name {
					case "Extend Penginapan":
						hotel += float64(ac.HotelDays) * ac.HotelRate
					case "Extend Tiket":
						if !isCarMode {
							tiket += ac.TicketGo + ac.TicketBack + ac.Amount
						}
					default:
						if ac.Category == "mobil" {
							if isCarMode {
								transport += ac.Amount
							}
						} else if isRegionalAtCost {
							transport += ac.Amount
						}
					}
				}
			}
			transport += localTrans + regTrans
			lainnya += otherCost
		} else {
			hotel = float64(hotelDays) * hotelRate
			tiket = ticketGo + ticketBack
			transport = localTrans + regTrans + transAmt
			lainnya = otherCost
			var addCosts []struct {
				Name       string  `json:"name"`
				Amount     float64 `json:"amount"`
				TicketGo   float64 `json:"ticketGo"`
				TicketBack float64 `json:"ticketBack"`
				HotelDays  int     `json:"hotelDays"`
				HotelRate  float64 `json:"hotelRate"`
			}
			if len(addCostsRaw) > 0 {
				_ = json.Unmarshal(addCostsRaw, &addCosts)
				for _, ac := range addCosts {
					lainnya += ac.Amount + ac.TicketGo + ac.TicketBack + (float64(ac.HotelDays) * ac.HotelRate)
				}
			}
		}

		componentSum := harian + hotel + tiket + transport + lainnya
		if componentSum == 0 && recordTotalCost > 0 {
			// Estimated trips before detailed cost input count toward Uang Harian
			harian = recordTotalCost
			componentSum = recordTotalCost
		}

		totalHarian += harian
		totalHotel += hotel
		totalTiket += tiket
		totalTransport += transport
		totalLainnya += lainnya

		if year > 0 && month >= 1 && month <= 12 {
			key := fmt.Sprintf("%04d-%02d", year, month)
			if _, ok := monthlyMap[key]; !ok {
				monthlyMap[key] = &models.MonthlySpending{
					Year:  year,
					Month: month,
					Label: fmt.Sprintf("%s %d", monthNames[month], year),
				}
			}
			m := monthlyMap[key]
			m.Total += componentSum
			m.Harian += harian
			m.Hotel += hotel
			m.Tiket += tiket
			m.Transport += transport
			m.Lainnya += lainnya
		}

		if _, ok := destMap[province]; !ok {
			destMap[province] = &models.DestinationSpending{Province: province}
		}
		destMap[province].Trips++
		destMap[province].Total += componentSum
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, err
	}

	grandTotal := totalHarian + totalHotel + totalTiket + totalTransport + totalLainnya
	pct := func(v float64) float64 {
		if grandTotal <= 0 {
			return 0
		}
		return float64(int((v/grandTotal)*1000+0.5)) / 10
	}

	breakdown := []models.SpendingCategory{
		{Category: "Uang Harian", Amount: totalHarian, Percent: pct(totalHarian)},
		{Category: "Penginapan / Hotel", Amount: totalHotel, Percent: pct(totalHotel)},
		{Category: "Tiket Perjalanan", Amount: totalTiket, Percent: pct(totalTiket)},
		{Category: "Transportasi Lokal", Amount: totalTransport, Percent: pct(totalTransport)},
		{Category: "Biaya Lainnya", Amount: totalLainnya, Percent: pct(totalLainnya)},
	}
	sort.Slice(breakdown, func(i, j int) bool {
		return breakdown[i].Amount > breakdown[j].Amount
	})

	monthly := make([]models.MonthlySpending, 0, len(monthlyMap))
	for _, m := range monthlyMap {
		monthly = append(monthly, *m)
	}
	sort.Slice(monthly, func(i, j int) bool {
		if monthly[i].Year != monthly[j].Year {
			return monthly[i].Year < monthly[j].Year
		}
		return monthly[i].Month < monthly[j].Month
	})
	if len(monthly) > 12 {
		monthly = monthly[len(monthly)-12:]
	}

	topDest := make([]models.DestinationSpending, 0, len(destMap))
	for _, d := range destMap {
		if d.Total > 0 {
			topDest = append(topDest, *d)
		}
	}
	sort.Slice(topDest, func(i, j int) bool {
		return topDest[i].Total > topDest[j].Total
	})
	if len(topDest) > 5 {
		topDest = topDest[:5]
	}

	return breakdown, monthly, topDest, nil
}

func (r *repository) GetOverlappingRecords(ctx context.Context, employeeID uuid.UUID, startDate, endDate time.Time) ([]models.TravelRecord, error) {
	dbrs, err := r.q.GetOverlappingRecords(ctx, db.GetOverlappingRecordsParams{
		EmployeeID:   employeeID,
		NewEndDate:   toNullTime(endDate),
		NewStartDate: toNullTime(startDate),
	})
	if err != nil {
		return nil, err
	}

	var records []models.TravelRecord
	for _, dbr := range dbrs {
		records = append(records, mapDBRecord(dbr))
	}
	return records, nil
}

func (r *repository) UpdateTravelRecord(ctx context.Context, record *models.TravelRecord) error {
	tx, err := r.d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback() //nolint:errcheck
	}()

	qtx := r.q.WithTx(tx)

	var oldSpdNull sql.NullString
	var oldBudgetNull sql.NullString
	var oldFinanceNull uuid.NullUUID
	if err := tx.QueryRowContext(
		ctx,
		`SELECT spd_number, budget_source, finance_source_id
		 FROM travel_records
		 WHERE id = $1 AND deleted_at IS NULL
		 FOR UPDATE`,
		record.ID,
	).Scan(&oldSpdNull, &oldBudgetNull, &oldFinanceNull); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("UpdateTravelRecord lookup original: %w", err)
	}
	oldSpdNumber := fromNullString(oldSpdNull)

	_, err = qtx.UpdateTravelRecord(ctx, db.UpdateTravelRecordParams{
		ID:               record.ID,
		SpdNumber:        toNullString(record.SPDNumber),
		EmployeeID:       record.EmployeeID,
		CreatorID:        record.CreatorID,
		StartDate:        toNullTime(record.StartDate),
		EndDate:          toNullTime(record.EndDate),
		Location:         toNullString(record.Location),
		Province:         toNullString(record.Province),
		Type:             toNullString(record.Type),
		Purpose:          toNullString(record.Purpose),
		Stakeholder:      toNullString(record.Stakeholder),
		Agenda:           toNullString(record.Agenda),
		Status:           toNullString(record.Status),
		IsViewed:         sql.NullBool{Bool: record.IsViewed, Valid: true},
		ReportStatus:     toNullString(record.ReportStatus),
		PaymentStatus:    toNullString(record.PaymentStatus),
		TotalCost:        toNullFloat(record.TotalCost),
		SuratTugasPath:   toNullString(record.SuratTugasPath),
		SuratTugasNumber: toNullString(record.SuratTugasNumber),
		SuratTugasDate:   toNullTime(record.SuratTugasDate),
	})
	if err != nil {
		return fmt.Errorf("UpdateTravelRecord: %w", err)
	}

	// Simpan jenis anggaran dan sumber dana. Keduanya berlaku untuk seluruh
	// pegawai dalam nomor SPD yang sama — namun hanya sinkronkan SPD-wide
	// saat kolom anggaran memang disentuh agar tidak memicu deadlock pada
	// update per-petugas yang paralel.
	var budgetSource interface{}
	if record.BudgetSource != "" {
		budgetSource = record.BudgetSource
	}

	var financeSource interface{}
	if record.FinanceSourceID != nil && *record.FinanceSourceID != uuid.Nil {
		financeSource = *record.FinanceSourceID
	}

	newBudgetStr := record.BudgetSource
	newFinStr := ""
	if record.FinanceSourceID != nil && *record.FinanceSourceID != uuid.Nil {
		newFinStr = record.FinanceSourceID.String()
	}
	oldBudgetStr := fromNullString(oldBudgetNull)
	oldFinStr := ""
	if oldFinanceNull.Valid {
		oldFinStr = oldFinanceNull.UUID.String()
	}

	budgetChanged := record.BudgetTouched || oldSpdNumber != record.SPDNumber ||
		(newBudgetStr != "" && (newBudgetStr != oldBudgetStr || newFinStr != oldFinStr))

	if budgetChanged {
		// Jika payload tidak menyentuh anggaran saat pindah SPD, jangan menimpa anggaran dengan NULL.
		applyBudget := record.BudgetTouched || newBudgetStr != ""
		if applyBudget {
			if record.SPDNumber != "" {
				if _, err := tx.ExecContext(
					ctx,
					`SELECT id FROM travel_records WHERE spd_number = $1 AND deleted_at IS NULL ORDER BY id FOR UPDATE`,
					record.SPDNumber,
				); err != nil {
					return fmt.Errorf("lock SPD records: %w", err)
				}
				if _, err := tx.ExecContext(
					ctx,
					`UPDATE travel_records
					 SET budget_source = $2, finance_source_id = $3
					 WHERE spd_number = $1 AND deleted_at IS NULL`,
					record.SPDNumber,
					budgetSource,
					financeSource,
				); err != nil {
					return fmt.Errorf("UpdateTravelRecord finance source by SPD: %w", err)
				}
			} else {
				if _, err := tx.ExecContext(
					ctx,
					`UPDATE travel_records
					 SET budget_source = $2, finance_source_id = $3
					 WHERE id = $1 AND deleted_at IS NULL`,
					record.ID,
					budgetSource,
					financeSource,
				); err != nil {
					return fmt.Errorf("UpdateTravelRecord finance source: %w", err)
				}
			}
		} else if record.SPDNumber != "" {
			if err := inheritSpdBudgetTx(ctx, tx, record.SPDNumber, []*models.TravelRecord{record}); err != nil {
				return fmt.Errorf("inherit SPD budget on rename: %w", err)
			}
		}
	}

	// Update locations (simpler to delete and recreate)
	if err := qtx.DeleteTravelLocationsByRecordID(ctx, record.ID); err != nil {
		return fmt.Errorf("DeleteTravelLocationsByRecordID: %w", err)
	}
	for i, loc := range record.Locations {
		// Always generate a new ID to prevent primary key conflict with the soft-deleted row
		loc.ID = uuid.New()
		record.Locations[i].ID = loc.ID

		_, err := qtx.CreateTravelLocation(ctx, db.CreateTravelLocationParams{
			ID:             loc.ID,
			TravelRecordID: record.ID,
			Location:       loc.Location,
			Province:       loc.Province,
			StartDate:      loc.StartDate,
			EndDate:        loc.EndDate,
		})
		if err != nil {
			return fmt.Errorf("CreateTravelLocation: %w", err)
		}
	}

	if record.Cost != nil {
		_, err := qtx.UpdateTravelCost(ctx, db.UpdateTravelCostParams{
			TravelRecordID:     record.ID,
			TicketGo:           toNullFloat(record.Cost.TicketGo),
			TicketBack:         toNullFloat(record.Cost.TicketBack),
			DailyAllowanceDays: toNullInt32(record.Cost.DailyAllowanceDays),
			DailyAllowanceRate: toNullFloat(record.Cost.DailyAllowanceRate),
			HotelDays:          toNullInt32(record.Cost.HotelDays),
			HotelRate:          toNullFloat(record.Cost.HotelRate),
			LocalTransport:     toNullFloat(record.Cost.LocalTransport),
			RegionalTransport:  toNullFloat(record.Cost.RegionalTransport),
			TransportMode:      toNullString(record.Cost.TransportMode),
			TransportAmount:    toNullFloat(record.Cost.TransportAmount),
			OtherCost:          toNullFloat(record.Cost.OtherCost),
			OtherCostDesc:      toNullString(record.Cost.OtherCostDesc),
			ReceiptFiles:       toJsonbArray(record.Cost.ReceiptFiles),
			TicketGoFile:       toJsonb(record.Cost.TicketGoFile),
			TicketBackFile:     toJsonb(record.Cost.TicketBackFile),
			BoardingPassFile:   toJsonb(record.Cost.BoardingPassFile),
			HotelFile:          toJsonb(record.Cost.HotelFile),
			TransportFile:      toJsonb(record.Cost.TransportFile),
			AdditionalCosts:    toJsonbArray(record.Cost.AdditionalCosts),
			Details:            toJsonbArray(record.Cost.Details),
		})
		if err != nil {
			_, err = qtx.CreateTravelCost(ctx, db.CreateTravelCostParams{
				TravelRecordID:     record.ID,
				TicketGo:           toNullFloat(record.Cost.TicketGo),
				TicketBack:         toNullFloat(record.Cost.TicketBack),
				DailyAllowanceDays: toNullInt32(record.Cost.DailyAllowanceDays),
				DailyAllowanceRate: toNullFloat(record.Cost.DailyAllowanceRate),
				HotelDays:          toNullInt32(record.Cost.HotelDays),
				HotelRate:          toNullFloat(record.Cost.HotelRate),
				LocalTransport:     toNullFloat(record.Cost.LocalTransport),
				RegionalTransport:  toNullFloat(record.Cost.RegionalTransport),
				TransportMode:      toNullString(record.Cost.TransportMode),
				TransportAmount:    toNullFloat(record.Cost.TransportAmount),
				OtherCost:          toNullFloat(record.Cost.OtherCost),
				OtherCostDesc:      toNullString(record.Cost.OtherCostDesc),
				ReceiptFiles:       toJsonbArray(record.Cost.ReceiptFiles),
				TicketGoFile:       toJsonb(record.Cost.TicketGoFile),
				TicketBackFile:     toJsonb(record.Cost.TicketBackFile),
				BoardingPassFile:   toJsonb(record.Cost.BoardingPassFile),
				HotelFile:          toJsonb(record.Cost.HotelFile),
				TransportFile:      toJsonb(record.Cost.TransportFile),
				AdditionalCosts:    toJsonbArray(record.Cost.AdditionalCosts),
				Details:            toJsonbArray(record.Cost.Details),
			})
			if err != nil {
				return fmt.Errorf("CreateTravelCost fallback: %w", err)
			}
		}
	}

	if record.Report != nil {
		_, err := qtx.UpdateTravelReport(ctx, db.UpdateTravelReportParams{
			TravelRecordID: record.ID,
			Text:           toNullString(record.Report.Text),
			SubmittedAt:    toNullTime(record.Report.SubmittedAt),
			Files:          toJsonbArray(record.Report.Files),
			SppdFile:       toJsonb(record.Report.SppdFile),
			SuratTugasFile: toJsonb(record.Report.SuratTugasFile),
			PpkName:        toNullString(record.Report.PPKName),
			PpkNip:         toNullString(record.Report.PPKNIP),
			BendaharaName:  toNullString(record.Report.BendaharaName),
			BendaharaNip:   toNullString(record.Report.BendaharaNIP),
			TanggalMerah:   toJsonb(record.Report.TanggalMerah),
		})
		if err != nil {
			_, err = qtx.CreateTravelReport(ctx, db.CreateTravelReportParams{
				TravelRecordID: record.ID,
				Text:           toNullString(record.Report.Text),
				SubmittedAt:    toNullTime(record.Report.SubmittedAt),
				Files:          toJsonbArray(record.Report.Files),
				SppdFile:       toJsonb(record.Report.SppdFile),
				SuratTugasFile: toJsonb(record.Report.SuratTugasFile),
				PpkName:        toNullString(record.Report.PPKName),
				PpkNip:         toNullString(record.Report.PPKNIP),
				BendaharaName:  toNullString(record.Report.BendaharaName),
				BendaharaNip:   toNullString(record.Report.BendaharaNIP),
				TanggalMerah:   toJsonb(record.Report.TanggalMerah),
			})
			if err != nil {
				return fmt.Errorf("CreateTravelReport fallback: %w", err)
			}
		}
	}

	// Sinkronkan realisasi ke Sumber Dana setelah status/total biaya terbaru
	// sudah tersimpan dalam transaksi ini.
	if oldSpdNumber != "" && oldSpdNumber != record.SPDNumber {
		if err := syncFinanceUsageBySpdTx(ctx, tx, oldSpdNumber); err != nil {
			return err
		}
	}
	if record.SPDNumber != "" {
		if err := syncFinanceUsageBySpdTx(ctx, tx, record.SPDNumber); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// syncFinanceUsageBySpdTx menjaga satu nomor SPD hanya mempunyai satu baris
// realisasi. Edit nominal, pindah GUP/LS, atau pindah sumber dana akan melakukan
// UPDATE pada baris yang sama sehingga tidak terjadi pemotongan ganda.
func syncFinanceUsageBySpdTx(ctx context.Context, tx *sql.Tx, spdNumber string) error {
	if spdNumber == "" {
		return nil
	}

	var budgetType sql.NullString
	var financeSourceID uuid.NullUUID
	err := tx.QueryRowContext(
		ctx,
		`SELECT budget_source, finance_source_id
		 FROM travel_records
		 WHERE spd_number = $1
		   AND deleted_at IS NULL
		   AND budget_source IS NOT NULL
		   AND finance_source_id IS NOT NULL
		 ORDER BY updated_at DESC
		 LIMIT 1`,
		spdNumber,
	).Scan(&budgetType, &financeSourceID)
	if errors.Is(err, sql.ErrNoRows) {
		_, deleteErr := tx.ExecContext(ctx, `DELETE FROM finance_usages WHERE spd_number = $1`, spdNumber)
		return deleteErr
	}
	if err != nil {
		return fmt.Errorf("read finance choice for SPD: %w", err)
	}

	if !budgetType.Valid || !financeSourceID.Valid {
		_, deleteErr := tx.ExecContext(ctx, `DELETE FROM finance_usages WHERE spd_number = $1`, spdNumber)
		return deleteErr
	}

	if budgetType.String != "GUP" && budgetType.String != "LS" {
		return fmt.Errorf("jenis anggaran %q tidak valid", budgetType.String)
	}

	var approvedTotal int64
	err = tx.QueryRowContext(
		ctx,
		`SELECT COALESCE(ROUND(SUM(total_cost)), 0)::BIGINT
		 FROM travel_records
		 WHERE spd_number = $1
		   AND deleted_at IS NULL
		   AND status = 'Approved'`,
		spdNumber,
	).Scan(&approvedTotal)
	if err != nil {
		return fmt.Errorf("calculate approved SPD cost: %w", err)
	}

	if approvedTotal <= 0 {
		_, deleteErr := tx.ExecContext(ctx, `DELETE FROM finance_usages WHERE spd_number = $1`, spdNumber)
		return deleteErr
	}

	// Lock sumber dana supaya dua approval bersamaan tidak bisa melampaui pagu.
	var isActive bool
	err = tx.QueryRowContext(
		ctx,
		`SELECT is_active FROM finance_sources WHERE id = $1 FOR UPDATE`,
		financeSourceID.UUID,
	).Scan(&isActive)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("sumber dana tidak ditemukan")
	}
	if err != nil {
		return fmt.Errorf("lock sumber dana: %w", err)
	}
	if !isActive {
		return fmt.Errorf("sumber dana yang dipilih sudah nonaktif")
	}

	var allocated int64
	err = tx.QueryRowContext(
		ctx,
		`SELECT COALESCE(SUM(amount), 0)::BIGINT
		 FROM finance_allocations
		 WHERE finance_source_id = $1 AND allocation_type = $2`,
		financeSourceID.UUID,
		budgetType.String,
	).Scan(&allocated)
	if err != nil {
		return fmt.Errorf("calculate finance allocation: %w", err)
	}
	if allocated <= 0 {
		return fmt.Errorf("sumber dana belum mempunyai alokasi %s", budgetType.String)
	}

	var usedOther int64
	err = tx.QueryRowContext(
		ctx,
		`SELECT COALESCE(SUM(amount), 0)::BIGINT
		 FROM finance_usages
		 WHERE finance_source_id = $1
		   AND budget_type = $2
		   AND spd_number <> $3`,
		financeSourceID.UUID,
		budgetType.String,
		spdNumber,
	).Scan(&usedOther)
	if err != nil {
		return fmt.Errorf("calculate finance usage: %w", err)
	}

	available := allocated - usedOther
	if approvedTotal > available {
		return fmt.Errorf(
			"saldo %s tidak mencukupi: kebutuhan Rp%d, saldo tersedia Rp%d",
			budgetType.String,
			approvedTotal,
			available,
		)
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO finance_usages (
			spd_number, finance_source_id, budget_type, amount
		 ) VALUES ($1, $2, $3, $4)
		 ON CONFLICT (spd_number)
		 DO UPDATE SET
			finance_source_id = EXCLUDED.finance_source_id,
			budget_type = EXCLUDED.budget_type,
			amount = EXCLUDED.amount,
			updated_at = CURRENT_TIMESTAMP`,
		spdNumber,
		financeSourceID.UUID,
		budgetType.String,
		approvedTotal,
	)
	if err != nil {
		return fmt.Errorf("save finance usage: %w", err)
	}

	return nil
}

func (r *repository) DeleteTravelRecord(ctx context.Context, id uuid.UUID) error {
	tx, err := r.d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var spdNumber sql.NullString
	if err := tx.QueryRowContext(
		ctx,
		`SELECT spd_number FROM travel_records WHERE id = $1`,
		id,
	).Scan(&spdNumber); err != nil {
		return err
	}

	qtx := r.q.WithTx(tx)
	if err := qtx.DeleteTravelRecord(ctx, id); err != nil {
		return err
	}

	if spdNumber.Valid && spdNumber.String != "" {
		if err := syncFinanceUsageBySpdTx(ctx, tx, spdNumber.String); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *repository) DeleteTravelRecordsBySpd(ctx context.Context, spd string) error {
	tx, err := r.d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback() //nolint:errcheck
	}()

	qtx := r.q.WithTx(tx)
	spdStr := toNullString(spd)

	if err := qtx.DeleteTravelLocationsBySpd(ctx, spdStr); err != nil {
		return err
	}

	if err := qtx.DeleteTravelRecordBySpd(ctx, spdStr); err != nil {
		return err
	}

	if spd != "" {
		if err := syncFinanceUsageBySpdTx(ctx, tx, spd); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *repository) SyncSpdSequence(ctx context.Context) error {
	return r.q.SyncSpdSequence(ctx)
}

func (r *repository) GetPaginatedRecords(ctx context.Context, params models.PaginatedParams) (*models.PaginatedResponse, error) {
	if params.Limit < 1 {
		params.Limit = 10
	}

	cursorData := decodeCursor(params.Cursor)
	offset := cursorData.Offset

	// 1. Build common WHERE clause and arguments
	whereClause := "WHERE travel_records.deleted_at IS NULL"
	var args []interface{}
	argId := 1

	if params.Status != "" {
		whereClause += fmt.Sprintf(" AND travel_records.status = $%d", argId)
		args = append(args, params.Status)
		argId++
	}
	if params.ReportStatus != "" {
		whereClause += fmt.Sprintf(" AND travel_records.report_status = $%d", argId)
		args = append(args, params.ReportStatus)
		argId++
	}
	if params.PaymentStatus != "" {
		whereClause += fmt.Sprintf(" AND travel_records.payment_status = $%d", argId)
		args = append(args, params.PaymentStatus)
		argId++
	}
	if typeFilter := strings.ToLower(strings.TrimSpace(params.Type)); typeFilter != "" {
		switch typeFilter {
		case "luar_negeri", "luar negeri":
			whereClause += " AND LOWER(TRIM(COALESCE(travel_records.type, ''))) IN ('luar_negeri', 'luar negeri')"
		case "luar_kota", "luar kota":
			whereClause += " AND LOWER(TRIM(COALESCE(travel_records.type, ''))) NOT IN ('luar_negeri', 'luar negeri', 'dalam_kota', 'dalam kota', 'dalkot')"
		default:
			whereClause += fmt.Sprintf(" AND LOWER(TRIM(COALESCE(travel_records.type, ''))) = $%d", argId)
			args = append(args, typeFilter)
			argId++
		}
	}

	joinClause := ""
	if params.Search != "" {
		joinClause = "LEFT JOIN users ON travel_records.employee_id = users.id"
		whereClause += fmt.Sprintf(` AND (
			travel_records.spd_number ILIKE '%%' || $%d || '%%'
			OR travel_records.location ILIKE '%%' || $%d || '%%'
			OR travel_records.province ILIKE '%%' || $%d || '%%'
			OR travel_records.purpose ILIKE '%%' || $%d || '%%'
			OR travel_records.stakeholder ILIKE '%%' || $%d || '%%'
			OR users.name ILIKE '%%' || $%d || '%%'
		)`, argId, argId, argId, argId, argId, argId)
		args = append(args, params.Search)
		argId++
	}

	if params.StartDate != nil {
		whereClause += fmt.Sprintf(" AND travel_records.start_date >= $%d", argId)
		args = append(args, params.StartDate)
		argId++
	}
	if params.EndDate != nil {
		whereClause += fmt.Sprintf(" AND travel_records.start_date <= $%d", argId)
		args = append(args, params.EndDate)
		argId++
	}
	if params.UserID != nil {
		whereClause += fmt.Sprintf(" AND (travel_records.employee_id = $%d OR travel_records.creator_id = $%d)", argId, argId)
		args = append(args, params.UserID)
		argId++
	}

	// 2. Prepare parallel queries
	var wg sync.WaitGroup
	var spdStrings []string
	var totalItems int64
	var totalRecords int64
	var errMain, errCountSPDs, errCountRecords error

	wg.Add(3)

	// A. Main Query (Get Paginated SPDs)
	go func() {
		defer wg.Done()

		mainWhereClause := whereClause
		mainArgs := append([]interface{}{}, args...)
		mainArgId := argId

		if cursorData.SPD != "" && isStandardSpdFormat(cursorData.SPD) && (params.SortBy == "spj-desc" || params.SortBy == "") {
			mainWhereClause += fmt.Sprintf(" AND COALESCE(CAST(SUBSTRING(travel_records.spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC), 0) < CAST(SUBSTRING($%d FROM 'ID-SPJ-([0-9]+)') AS NUMERIC)", mainArgId)
			mainArgs = append(mainArgs, cursorData.SPD)
			mainArgId++
			offset = 0 // Keyset Pagination: No offset needed
		} else if cursorData.SPD != "" && isStandardSpdFormat(cursorData.SPD) && params.SortBy == "spj-asc" {
			mainWhereClause += fmt.Sprintf(" AND COALESCE(CAST(SUBSTRING(travel_records.spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC), 0) > CAST(SUBSTRING($%d FROM 'ID-SPJ-([0-9]+)') AS NUMERIC)", mainArgId)
			mainArgs = append(mainArgs, cursorData.SPD)
			mainArgId++
			offset = 0 // Keyset Pagination: No offset needed
		}

		mainQuery := fmt.Sprintf(`
			SELECT travel_records.spd_number
			FROM travel_records
			%s
			%s
			GROUP BY travel_records.spd_number
		`, joinClause, mainWhereClause)

		// Sorting
		switch params.SortBy {
		case "spj-asc":
			mainQuery += " ORDER BY CAST(SUBSTRING(travel_records.spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC) ASC"
		case "spj-desc":
			mainQuery += " ORDER BY CAST(SUBSTRING(travel_records.spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC) DESC"
		case "date-asc":
			mainQuery += " ORDER BY MAX(travel_records.start_date) ASC, CAST(SUBSTRING(travel_records.spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC) ASC"
		case "date-desc":
			mainQuery += " ORDER BY MAX(travel_records.start_date) DESC, CAST(SUBSTRING(travel_records.spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC) DESC"
		case "cost-asc":
			mainQuery += " ORDER BY SUM(travel_records.total_cost) ASC, CAST(SUBSTRING(travel_records.spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC) ASC"
		case "cost-desc":
			mainQuery += " ORDER BY SUM(travel_records.total_cost) DESC, CAST(SUBSTRING(travel_records.spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC) DESC"
		default:
			mainQuery += " ORDER BY CAST(SUBSTRING(travel_records.spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC) DESC"
		}

		mainQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", mainArgId, mainArgId+1)
		mainArgs = append(mainArgs, params.Limit, offset)

		rows, err := r.d.QueryContext(ctx, mainQuery, mainArgs...)
		if err != nil {
			errMain = fmt.Errorf("dynamic GetPaginatedSPDs: %w", err)
			return
		}
		defer rows.Close()

		for rows.Next() {
			var spd sql.NullString
			if err := rows.Scan(&spd); err != nil {
				errMain = err
				return
			}
			if spd.Valid {
				spdStrings = append(spdStrings, spd.String)
			}
		}
		errMain = rows.Err()
	}()

	// B. Count Total SPDs
	go func() {
		defer wg.Done()
		countSPDsQuery := fmt.Sprintf(`
			SELECT COUNT(DISTINCT travel_records.spd_number)
			FROM travel_records
			%s
			%s
		`, joinClause, whereClause)

		errCountSPDs = r.d.QueryRowContext(ctx, countSPDsQuery, args...).Scan(&totalItems)
	}()

	// C. Count Total Records (Employees)
	go func() {
		defer wg.Done()
		countRecordsQuery := fmt.Sprintf(`
			SELECT COUNT(travel_records.id)
			FROM travel_records
			%s
			%s
		`, joinClause, whereClause)

		errCountRecords = r.d.QueryRowContext(ctx, countRecordsQuery, args...).Scan(&totalRecords)
	}()

	wg.Wait()

	// Check for any errors from parallel queries
	if errMain != nil {
		return nil, errMain
	}
	if errCountSPDs != nil {
		return nil, fmt.Errorf("count total items: %w", errCountSPDs)
	}
	if errCountRecords != nil {
		return nil, fmt.Errorf("count total records: %w", errCountRecords)
	}

	// 3. If no SPDs found, return empty early
	if len(spdStrings) == 0 {
		return &models.PaginatedResponse{
			Data:         []models.TravelRecord{},
			TotalItems:   totalItems,
			TotalRecords: totalRecords,
			NextCursor:   "",
			Limit:        params.Limit,
		}, nil
	}

	// Calculate NextCursor based on offset & last SPD
	nextCursor := ""
	if len(spdStrings) == params.Limit {
		nextCursorData := CursorData{
			SPD:    spdStrings[len(spdStrings)-1],
			Offset: cursorData.Offset + len(spdStrings),
			Sort:   params.SortBy,
		}
		nextCursor = encodeCursor(nextCursorData)
	}

	// 4. Fetch the actual records for those SPDs
	records, err := r.q.GetRecordsBySPDs(ctx, spdStrings)
	if err != nil {
		return nil, fmt.Errorf("GetRecordsBySPDs: %w", err)
	}

	// 5. Bulk Fetch Relationships to prevent N+1 Queries
	var recordIDs []uuid.UUID
	var userIDs []uuid.UUID
	userIDMap := make(map[uuid.UUID]bool)

	for _, rec := range records {
		recordIDs = append(recordIDs, rec.ID)

		if !userIDMap[rec.EmployeeID] {
			userIDs = append(userIDs, rec.EmployeeID)
			userIDMap[rec.EmployeeID] = true
		}
		if !userIDMap[rec.CreatorID] {
			userIDs = append(userIDs, rec.CreatorID)
			userIDMap[rec.CreatorID] = true
		}
	}

	// Fetch dynamic sequence numbers in bulk
	var seqNumbers []db.GetSequenceNumbersRow
	if len(recordIDs) > 0 {
		var errSeq error
		seqNumbers, errSeq = r.q.GetSequenceNumbers(ctx, recordIDs)
		if errSeq != nil {
			fmt.Printf("GetSequenceNumbers err: %v\n", errSeq)
		}
	}
	seqMap := make(map[uuid.UUID]int)
	for _, sq := range seqNumbers {
		seqMap[sq.ID] = int(sq.SequenceNumber)
	}

	// Fetch Users in Bulk
	var users []db.User
	if len(userIDs) > 0 {
		var errU error
		users, errU = r.q.GetUsersByIDs(ctx, userIDs)
		if errU != nil {
			fmt.Printf("GetUsersByIDs err: %v\n", errU)
		}
	}
	userMap := make(map[uuid.UUID]models.User)
	for _, u := range users {
		userMap[u.ID] = mapDBUser(u)
	}

	// Fetch Costs in Bulk
	var costs []db.TravelCost
	if len(recordIDs) > 0 {
		var errC error
		costs, errC = r.q.GetTravelCostsByRecordIDs(ctx, recordIDs)
		if errC != nil {
			fmt.Printf("GetTravelCosts err: %v\n", errC)
		}
	}
	costMap := make(map[uuid.UUID]*models.TravelCost)
	for _, c := range costs {
		mc := mapDBCost(c)

		// SECURITY & PERFORMANCE: DO NOT return huge Base64 PDF/Image files in the bulk list response!
		mc.TransportFile = nil
		mc.HotelFile = nil
		mc.BoardingPassFile = nil
		mc.TicketBackFile = nil
		mc.TicketGoFile = nil
		mc.ReceiptFiles = nil
		mc.AdditionalCosts = nil // Also contains base64 files!
		mc.Details = nil         // Also contains base64 files!

		costMap[c.TravelRecordID] = &mc
	}

	// Fetch Reports in Bulk
	var reports []db.TravelReport
	if len(recordIDs) > 0 {
		var errR error
		reports, errR = r.q.GetTravelReportsByRecordIDs(ctx, recordIDs)
		if errR != nil {
			fmt.Printf("GetTravelReports err: %v\n", errR)
		}
	}
	reportMap := make(map[uuid.UUID]*models.TravelReport)
	for _, rep := range reports {
		mr := mapDBReport(rep)
		// SECURITY & PERFORMANCE: DO NOT return huge Base64 PDF files in the paginated table response!
		// This prevents 200MB+ memory spikes and OOM Killer crashes.
		mr.Files = nil
		mr.SppdFile = nil
		mr.SuratTugasFile = nil
		mr.TanggalMerah = nil

		reportMap[rep.TravelRecordID] = &mr
	}

	// Fetch Locations in Bulk
	var locs []db.TravelLocation
	if len(recordIDs) > 0 {
		var errL error
		locs, errL = r.q.GetTravelLocationsByRecordIDs(ctx, recordIDs)
		if errL != nil {
			fmt.Printf("GetTravelLocations err: %v\n", errL)
		}
	}
	locMap := make(map[uuid.UUID][]models.TravelLocation)
	for _, l := range locs {
		locMap[l.TravelRecordID] = append(locMap[l.TravelRecordID], mapDBLocation(l))
	}

	budgetMap, finMap := r.loadBudgetFieldsByRecordIDs(ctx, recordIDs)

	// 6. Map to Domain Models in O(1) time
	var travelRecords []models.TravelRecord

	// Create a map to group records by SPD first
	recordsBySpd := make(map[string][]models.TravelRecord)
	for _, rec := range records {
		spdStr := fromNullString(rec.SpdNumber)
		tr := mapDBRecord(rec)

		if bs, ok := budgetMap[rec.ID]; ok {
			tr.BudgetSource = bs
		}
		if fs, ok := finMap[rec.ID]; ok {
			tr.FinanceSourceID = fs
		}

		if u, ok := userMap[rec.EmployeeID]; ok {
			tr.Employee = u
		}
		if u, ok := userMap[rec.CreatorID]; ok {
			tr.Creator = u
		}
		if c, ok := costMap[rec.ID]; ok {
			tr.Cost = c
		}
		if rep, ok := reportMap[rec.ID]; ok {
			tr.Report = rep
		}
		if strings.TrimSpace(tr.SuratTugasPath) != "" {
			if tr.Report == nil {
				tr.Report = &models.TravelReport{
					TravelRecordID:    tr.ID,
					HasSuratTugasFile: true,
				}
			} else {
				tr.Report.HasSuratTugasFile = true
			}
		}
		if l, ok := locMap[rec.ID]; ok {
			tr.Locations = l
		}

		if seq, ok := seqMap[rec.ID]; ok {
			tr.SequenceNumber = seq
		}

		recordsBySpd[spdStr] = append(recordsBySpd[spdStr], tr)
	}

	// Now append them to travelRecords strictly in the order of spdStrings
	for _, spd := range spdStrings {
		travelRecords = append(travelRecords, recordsBySpd[spd]...)
	}

	return &models.PaginatedResponse{
		Data:         travelRecords,
		TotalItems:   totalItems,
		TotalRecords: totalRecords,
		NextCursor:   nextCursor,
		Limit:        params.Limit,
	}, nil
}

func (r *repository) GetFactualSequenceNumber(ctx context.Context, id uuid.UUID, createdAt time.Time) (int, error) {
	query := `
		WITH ordered AS (
			SELECT id, ROW_NUMBER() OVER (
				ORDER BY 
					CAST(SUBSTRING(spd_number FROM 'ID-SPJ-([0-9]+)') AS NUMERIC) ASC, 
					sequence_number ASC,
					created_at ASC
			) as actual_rank 
			FROM travel_records 
			WHERE deleted_at IS NULL AND spd_number IS NOT NULL AND spd_number <> ''
		)
		SELECT actual_rank FROM ordered WHERE id = $1
	`
	var seq int
	err := r.d.QueryRowContext(ctx, query, id).Scan(&seq)
	if err != nil {
		// Fallback in case of parsing errors or missing
		return 0, err
	}
	return seq, nil
}
