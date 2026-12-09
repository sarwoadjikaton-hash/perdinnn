package dalkot

import (
	"context"
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Service interface {
	List(ctx context.Context, protocolUserID *uuid.UUID) (*ListResponse, error)
	GetRecap(ctx context.Context, filter RecapFilter) (*RecapResponse, error)
	GetMonthlySPJRecap(ctx context.Context, filter RecapFilter) (*MonthlySPJRecapResponse, error)
	GetMaster(ctx context.Context) (*MasterData, error)
	GetByID(ctx context.Context, id uuid.UUID, protocolUserID *uuid.UUID) (*Record, error)
	Create(ctx context.Context, input FormInput, protocolUserID *uuid.UUID) (*Record, error)
	Update(ctx context.Context, id uuid.UUID, input FormInput, protocolUserID *uuid.UUID) (*Record, error)
	Verify(ctx context.Context, id uuid.UUID, input VerifyInput, verifierID uuid.UUID) (*Record, error)
	Delete(ctx context.Context, id uuid.UUID, protocolUserID *uuid.UUID, role string) (*Record, error)
}

type service struct {
	repo      Repository
	uploadDir string
}

func NewService(repo Repository) Service {
	return &service{
		repo:      repo,
		uploadDir: filepath.Join("uploads", "dalkot"),
	}
}

func (s *service) List(ctx context.Context, protocolUserID *uuid.UUID) (*ListResponse, error) {
	rows, err := s.repo.List(ctx, protocolUserID)
	if err != nil {
		return nil, err
	}

	summary := Summary{TotalRecords: len(rows)}
	for _, row := range rows {
		summary.TotalOfficers += row.OfficerCount
		summary.TotalSPJAmount += row.TotalSPJAmount
		summary.TotalRiilAmount += row.TotalRiilAmount
	}

	return &ListResponse{Rows: rows, Summary: summary}, nil
}

func (s *service) GetRecap(ctx context.Context, filter RecapFilter) (*RecapResponse, error) {
	if err := validateRecapFilter(filter); err != nil {
		return nil, err
	}

	officerName := ""
	if filter.OfficerID != nil {
		users, err := s.repo.GetUsers(ctx)
		if err != nil {
			return nil, err
		}
		found := false
		for _, user := range users {
			if user.ID == *filter.OfficerID {
				officerName = user.Name
				found = true
				break
			}
		}
		if !found {
			return nil, validationError("Petugas Dalkot tidak ditemukan atau tidak aktif")
		}
	}

	rows, summary, err := s.repo.GetRecap(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &RecapResponse{
		Month:       filter.Month,
		Year:        filter.Year,
		OfficerID:   filter.OfficerID,
		OfficerName: officerName,
		Rows:        rows,
		Summary:     summary,
	}, nil
}

func (s *service) GetMonthlySPJRecap(ctx context.Context, filter RecapFilter) (*MonthlySPJRecapResponse, error) {
	filter.OfficerID = nil
	if err := validateRecapFilter(filter); err != nil {
		return nil, err
	}

	rows, err := s.repo.GetMonthlySPJRecap(ctx, filter)
	if err != nil {
		return nil, err
	}

	summary := MonthlySPJRecapSummary{TotalOfficers: len(rows)}
	for _, row := range rows {
		summary.TotalDays += row.TotalDays
		summary.TotalAmount += row.TotalAmount
	}

	return &MonthlySPJRecapResponse{
		Month:   filter.Month,
		Year:    filter.Year,
		Account: MonthlySPJAccount,
		Title:   MonthlySPJTitle,
		Rows:    rows,
		Summary: summary,
	}, nil
}

func validateRecapFilter(filter RecapFilter) error {
	if filter.Month < 1 || filter.Month > 12 {
		return validationError("Bulan rekap Dalkot tidak valid")
	}
	if filter.Year < 2020 || filter.Year > 2100 {
		return validationError("Tahun rekap Dalkot harus berada antara 2020 dan 2100")
	}
	if filter.OfficerID != nil && *filter.OfficerID == uuid.Nil {
		return validationError("ID Petugas Dalkot tidak valid")
	}
	return nil
}

var defaultOfficials = []MasterOption{
	{Value: "Dr. Cris Kuntadi, S.E., M.M. (Sekretaris Jenderal)", Label: "Dr. Cris Kuntadi, S.E., M.M. (Sekretaris Jenderal)"},
	{Value: "Dr. Ir. Herry Nugraha, S.Si., M.M., MPP (Staf Khusus Menteri)", Label: "Dr. Ir. Herry Nugraha, S.Si., M.M., MPP (Staf Khusus Menteri)"},
	{Value: "Prof. Dr. Sukro Wahab, M.Si (Staf Khusus Menteri)", Label: "Prof. Dr. Sukro Wahab, M.Si (Staf Khusus Menteri)"},
	{Value: "Firmanuddin, SE., Ak., CA., CGCAE., IIAP. (Staf Khusus Menteri)", Label: "Firmanuddin, SE., Ak., CA., CGCAE., IIAP. (Staf Khusus Menteri)"},
	{Value: "Muhammad Arfian, MBA. (Staf Khusus Menteri)", Label: "Muhammad Arfian, MBA. (Staf Khusus Menteri)"},
	{Value: "Indra, S.H., M.H. (Staf Khusus Menteri)", Label: "Indra, S.H., M.H. (Staf Khusus Menteri)"},
	{Value: "Drs. Aris Wahyudi (Staf Ahli Menteri Bidang Ekonomi Ketenagakerjaan)", Label: "Drs. Aris Wahyudi (Staf Ahli Menteri Bidang Ekonomi Ketenagakerjaan)"},
	{Value: "Estiarty Haryani, S.Pt., M.T. (Staf Ahli Menteri Bidang Hubungan Antar Lembaga)", Label: "Estiarty Haryani, S.Pt., M.T. (Staf Ahli Menteri Bidang Hubungan Antar Lembaga)"},
	{Value: "Agung Nur Rohmad, S.T., M.M. (Staf Ahli Menteri Bidang Hubungan Internasional)", Label: "Agung Nur Rohmad, S.T., M.M. (Staf Ahli Menteri Bidang Hubungan Internasional)"},
	{Value: "Dr. Agus Triyono, S.Si., M.Kes. (Staf Ahli Menteri Bidang Sosial, Politik, dan Kebijakan Publik)", Label: "Dr. Agus Triyono, S.Si., M.Kes. (Staf Ahli Menteri Bidang Sosial, Politik, dan Kebijakan Publik)"},
}

var legacyOfficialValues = []string{
	"Cris Kuntadi (Sekretaris Jenderal)",
	"Firmanuddin (Staf Khusus Menteri)",
	"Indra (Staf Khusus Menteri)",
	"Arfian (Staf Khusus Menteri)",
	"Herry (Staf Khusus Menteri)",
	"Sukro Wahab (Staf Khusus Menteri)",
	"Agung (Staf Ahli)",
	"Esty (Staf Ahli)",
	"Agus (Staf Ahli)",
}

func (s *service) getEffectiveOfficials(ctx context.Context) []MasterOption {
	if officials, err := s.repo.GetOfficials(ctx); err == nil && len(officials) > 0 {
		return officials
	}
	return defaultOfficials
}

func isTeamOperatorUser(u UserOption) bool {
	name := strings.ToLower(strings.TrimSpace(u.Name))
	email := strings.ToLower(strings.TrimSpace(u.Email))
	return strings.HasPrefix(name, "pendamping ") || strings.HasPrefix(email, "pendamping")
}

func (s *service) GetMaster(ctx context.Context) (*MasterData, error) {
	allUsers, err := s.repo.GetUsers(ctx)
	if err != nil {
		return nil, err
	}
	users := make([]UserOption, 0, len(allUsers))
	for _, u := range allUsers {
		if !isTeamOperatorUser(u) {
			users = append(users, u)
		}
	}

	return &MasterData{
		Users: users,
		Categories: []MasterOption{
			{Value: CategoryUangHarian, Label: CategoryUangHarian, Amount: UangHarianAmount},
			{Value: CategoryTransport, Label: CategoryTransport, Amount: TransportAmount},
			{Value: CategoryUangHarianTransport, Label: CategoryUangHarianTransport, Amount: UangHarianTransportAmount},
		},
		Officials: s.getEffectiveOfficials(ctx),
		Locations: []MasterOption{
			{Value: "Jakarta Pusat", Label: "Jakarta Pusat"},
			{Value: "Jakarta Utara", Label: "Jakarta Utara"},
			{Value: "Jakarta Selatan", Label: "Jakarta Selatan"},
			{Value: "Jakarta Timur", Label: "Jakarta Timur"},
			{Value: "Jakarta Barat", Label: "Jakarta Barat"},
		},
		SPJAmount:                 SPJAmount,
		TransportAmount:           TransportAmount,
		UangHarianAmount:          UangHarianAmount,
		UangHarianTransportAmount: UangHarianTransportAmount,
		JamKerjaAmount:            JamKerjaAmount,
		OvertimeAmount:            OvertimeAmount,
		HariLiburAmount:           HariLiburAmount,
	}, nil
}

func (s *service) GetByID(
	ctx context.Context,
	id uuid.UUID,
	protocolUserID *uuid.UUID,
) (*Record, error) {
	if id == uuid.Nil {
		return nil, validationError("ID Dalkot tidak valid")
	}

	record, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if protocolUserID != nil && !s.userHasRecordAccess(ctx, record, *protocolUserID) {
		// Kembalikan not found agar user tidak dapat mengetahui keberadaan
		// pengajuan Dalkot yang tidak mencantumkan dirinya sebagai petugas maupun pembuat.
		return nil, ErrNotFound
	}

	return record, nil
}

func (s *service) Create(
	ctx context.Context,
	input FormInput,
	protocolUserID *uuid.UUID,
) (*Record, error) {
	savedLetterFiles, err := s.prepareAssignmentLetters(ctx, &input)
	if err != nil {
		return nil, err
	}
	cleanupLetterFiles := func() {
		for _, fn := range savedLetterFiles {
			s.removeDocument(fn)
		}
	}

	if err := s.validateInput(ctx, input); err != nil {
		cleanupLetterFiles()
		return nil, err
	}

	if err := s.validateProtocolAssignment(ctx, input, protocolUserID); err != nil {
		cleanupLetterFiles()
		return nil, err
	}

	document, err := s.saveDocument(input.Document)
	if err != nil {
		cleanupLetterFiles()
		return nil, err
	}

	saveInput, err := s.buildSaveInput(ctx, input, document, nil)
	if err != nil {
		if document != nil {
			s.removeDocument(document.Filename)
		}
		cleanupLetterFiles()
		return nil, err
	}

	// Setiap pengajuan Dalkot baru masuk status Pending untuk verifikasi persetujuan.
	saveInput.Status = StatusPending
	saveInput.ActiveEmail = strings.ToLower(strings.TrimSpace(input.ActiveEmail))

	result, err := s.repo.Create(ctx, saveInput)
	if err != nil {
		if document != nil {
			s.removeDocument(document.Filename)
		}
		cleanupLetterFiles()
		return nil, err
	}

	return result, nil
}

func (s *service) Update(
	ctx context.Context,
	id uuid.UUID,
	input FormInput,
	protocolUserID *uuid.UUID,
) (*Record, error) {
	if id == uuid.Nil {
		return nil, validationError("ID Dalkot tidak valid")
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if protocolUserID != nil && !s.userHasRecordAccess(ctx, existing, *protocolUserID) {
		return nil, ErrNotFound
	}

	savedLetterFiles, err := s.prepareAssignmentLetters(ctx, &input)
	if err != nil {
		return nil, err
	}
	cleanupLetterFiles := func() {
		for _, fn := range savedLetterFiles {
			s.removeDocument(fn)
		}
	}

	hasExistingDocument := existing.DocumentFilename != ""
	if err := s.validateInputWithExisting(ctx, input, existing); err != nil {
		cleanupLetterFiles()
		return nil, err
	}

	if err := s.validateProtocolAssignment(ctx, input, protocolUserID); err != nil {
		cleanupLetterFiles()
		return nil, err
	}

	var document *DocumentMetadata
	if hasExistingDocument {
		document = &DocumentMetadata{
			Filename:     existing.DocumentFilename,
			OriginalName: existing.DocumentOriginalName,
			MIME:         existing.DocumentMIME,
			Size:         existing.DocumentSize,
		}
	}

	hasNewDocument := input.Document != nil
	if hasNewDocument {
		document, err = s.saveDocument(input.Document)
		if err != nil {
			cleanupLetterFiles()
			return nil, err
		}
	}

	saveInput, err := s.buildSaveInput(ctx, input, document, existing)
	if err != nil {
		if hasNewDocument && document != nil {
			s.removeDocument(document.Filename)
		}
		cleanupLetterFiles()
		return nil, err
	}

	saveInput.BusinessID = existing.BusinessID
	saveInput.ActiveEmail = existing.ActiveEmail
	saveInput.HasPimpinanReportContent = input.HasPimpinanReportContent

	// Jika pengajuan sudah dicairkan (Paid), kunci kategori & daftar petugas agar realisasi tidak berubah.
	if existing.PaymentStatus == "Paid" {
		if existingOfficersChanged(existing, saveInput) {
			if hasNewDocument && document != nil {
				s.removeDocument(document.Filename)
			}
			cleanupLetterFiles()
			return nil, validationError("Pengajuan Dalkot yang dananya sudah dicairkan tidak dapat diubah daftar petugas atau kategorinya")
		}
	}

	// Status pengajuan tidak diubah oleh form umum kecuali jika sebelumnya Ditolak
	// dan petugas mengajukan revisi ulang -> kembali ke Pending untuk verifikasi.
	prevStatus := normalizeRecordStatus(existing.Status)
	nextStatus := prevStatus
	if nextStatus == StatusDitolak || nextStatus == StatusDraft {
		nextStatus = StatusPending
	}
	saveInput.Status = nextStatus
	saveInput.PreserveOfficerStatuses = prevStatus != StatusDitolak && prevStatus != StatusDraft
	officerStatus := StatusPending
	if nextStatus == StatusSukses {
		officerStatus = StatusSukses
	}
	for i := range saveInput.Officers {
		saveInput.Officers[i].Status = officerStatus
	}

	result, err := s.repo.Update(ctx, id, saveInput)
	if err != nil {
		if hasNewDocument && document != nil {
			s.removeDocument(document.Filename)
		}
		cleanupLetterFiles()
		return nil, err
	}

	if hasNewDocument &&
		hasExistingDocument &&
		document != nil &&
		existing.DocumentFilename != document.Filename {
		s.removeDocument(existing.DocumentFilename)
	}

	return result, nil
}

func (s *service) prepareAssignmentLetters(_ context.Context, input *FormInput) ([]string, error) {
	if len(input.AssignmentLetters) == 0 {
		return nil, nil
	}

	savedFiles := make([]string, 0)
	normalized := make([]AssignmentLetterItem, 0, len(input.AssignmentLetters))
	purposes := make([]string, 0, len(input.AssignmentLetters))
	seenPurpose := make(map[string]bool)
	numbers := make([]string, 0, len(input.AssignmentLetters))
	seenNumber := make(map[string]bool)

	for i, item := range input.AssignmentLetters {
		label := strings.TrimSpace(item.Label)
		if label == "" {
			label = fmt.Sprintf("Surat Tugas %d", i+1)
		}
		number := strings.TrimSpace(item.Number)
		purpose := strings.TrimSpace(item.Purpose)
		dateStr := strings.TrimSpace(item.Date)
		if dateStr != "" {
			if len(dateStr) >= 10 {
				dateStr = dateStr[:10]
			}
			if _, err := time.Parse("2006-01-02", dateStr); err != nil {
				for _, fn := range savedFiles {
					s.removeDocument(fn)
				}
				return nil, validationError(fmt.Sprintf("Tanggal Surat Tugas #%d tidak valid", i+1))
			}
		}

		cleanIDs := make([]uuid.UUID, 0, len(item.EmployeeIDs))
		seenIDs := make(map[uuid.UUID]bool)
		for _, eid := range item.EmployeeIDs {
			if eid != uuid.Nil && !seenIDs[eid] {
				seenIDs[eid] = true
				cleanIDs = append(cleanIDs, eid)
			}
		}

		docFilename := strings.TrimSpace(item.DocumentFilename)
		if docFilename != "" {
			docFilename = filepath.Base(docFilename)
			if docFilename == "." || docFilename == "/" {
				docFilename = ""
			}
		}
		docOriginalName := strings.TrimSpace(item.DocumentOriginalName)
		docURL := ""
		if docFilename != "" {
			docURL = "/uploads/dalkot/" + docFilename
		}

		if fh, ok := input.AssignmentLetterFiles[i]; ok && fh != nil {
			meta, err := s.saveDocument(fh)
			if err != nil {
				for _, fn := range savedFiles {
					s.removeDocument(fn)
				}
				return nil, err
			}
			savedFiles = append(savedFiles, meta.Filename)
			docFilename = meta.Filename
			docOriginalName = meta.OriginalName
			docURL = "/uploads/dalkot/" + meta.Filename
		}

		if purpose != "" && !seenPurpose[strings.ToLower(purpose)] {
			seenPurpose[strings.ToLower(purpose)] = true
			purposes = append(purposes, purpose)
		}
		if number != "" && !seenNumber[strings.ToLower(number)] {
			seenNumber[strings.ToLower(number)] = true
			numbers = append(numbers, number)
		}
		if input.AssignmentLetterDate == nil && dateStr != "" {
			if parsed, err := time.Parse("2006-01-02", dateStr); err == nil {
				input.AssignmentLetterDate = &parsed
			}
		}

		normalized = append(normalized, AssignmentLetterItem{
			Label:                label,
			RoleScope:            strings.TrimSpace(item.RoleScope),
			Number:               number,
			Date:                 dateStr,
			Purpose:              purpose,
			EmployeeIDs:          cleanIDs,
			DocumentFilename:     docFilename,
			DocumentOriginalName: docOriginalName,
			DocumentURL:          docURL,
		})
	}

	input.AssignmentLetters = normalized
	if strings.TrimSpace(input.ActivityName) == "" && len(purposes) > 0 {
		input.ActivityName = strings.Join(purposes, " / ")
	}
	if strings.TrimSpace(input.AssignmentLetterNumber) == "" && len(numbers) > 0 {
		input.AssignmentLetterNumber = strings.Join(numbers, " ; ")
	}
	return savedFiles, nil
}

func (s *service) Verify(
	ctx context.Context,
	id uuid.UUID,
	input VerifyInput,
	verifierID uuid.UUID,
) (*Record, error) {
	if id == uuid.Nil {
		return nil, validationError("ID Dalkot tidak valid")
	}

	status := strings.TrimSpace(input.Status)
	switch status {
	case StatusSukses, StatusDitolak, StatusPending:
	default:
		return nil, validationError("Status verifikasi harus Sukses (Disetujui), Ditolak, atau Pending")
	}

	budgetSource := strings.ToUpper(strings.TrimSpace(input.BudgetSource))
	if budgetSource != "" && budgetSource != "GUP" && budgetSource != "LS" {
		return nil, validationError("Jenis anggaran harus GUP atau LS")
	}

	paymentStatus := strings.TrimSpace(input.PaymentStatus)
	if paymentStatus != "" && paymentStatus != "Paid" && paymentStatus != "Unpaid" {
		return nil, validationError("Status pembayaran harus Paid atau Unpaid")
	}

	normalized := VerifyInput{
		Status:          status,
		RejectionReason: strings.TrimSpace(input.RejectionReason),
		BudgetSource:    budgetSource,
		FinanceSourceID: input.FinanceSourceID,
		PaymentStatus:   paymentStatus,
	}

	return s.repo.UpdateStatus(ctx, id, normalized, verifierID)
}

func (s *service) Delete(ctx context.Context, id uuid.UUID, protocolUserID *uuid.UUID, role string) (*Record, error) {
	if id == uuid.Nil {
		return nil, validationError("ID Dalkot tidak valid")
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normRole := strings.ToLower(strings.TrimSpace(role))
	isFinanceAdmin := normRole == "super_admin" || normRole == "tim_keuangan" || normRole == "kasubag"
	if !isFinanceAdmin {
		if protocolUserID == nil || !s.userHasRecordAccess(ctx, existing, *protocolUserID) {
			return nil, echo.NewHTTPError(http.StatusForbidden, "Anda tidak memiliki izin menghapus pengajuan Dalkot ini")
		}
		if normalizeRecordStatus(existing.Status) == StatusSukses || existing.PaymentStatus == "Paid" {
			return nil, validationError("Pengajuan Dalkot yang sudah disetujui atau dicairkan tidak dapat dihapus")
		}
	} else if existing.PaymentStatus == "Paid" && normRole != "super_admin" {
		return nil, validationError("Pengajuan Dalkot yang dananya sudah dicairkan hanya dapat dihapus oleh Super Admin")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return nil, err
	}
	if existing.DocumentFilename != "" {
		s.removeDocument(existing.DocumentFilename)
	}
	return existing, nil
}

func mergeUniqueUUIDs(groups ...[]uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{})
	result := make([]uuid.UUID, 0)
	for _, grp := range groups {
		for _, id := range grp {
			if id == uuid.Nil {
				continue
			}
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				result = append(result, id)
			}
		}
	}
	return result
}

func resolveOfficerGroups(input FormInput) (spjIDs []uuid.UUID, riilIDs []uuid.UUID) {
	category := strings.TrimSpace(input.Category)
	switch category {
	case CategoryTransport:
		ids := mergeUniqueUUIDs(input.OfficerIDs, input.SPJOfficerIDs, input.RiilOfficerIDs)
		return ids, nil
	case CategoryUangHarian:
		ids := mergeUniqueUUIDs(input.OfficerIDs, input.RiilOfficerIDs, input.SPJOfficerIDs)
		return nil, ids
	case CategoryUangHarianTransport:
		ids := mergeUniqueUUIDs(input.OfficerIDs, input.SPJOfficerIDs, input.RiilOfficerIDs)
		return ids, ids
	default:
		// Legacy categories (Jam Kerja, Overtime, Hari Libur)
		if len(input.SPJOfficerIDs) > 0 || len(input.RiilOfficerIDs) > 0 {
			return input.SPJOfficerIDs, input.RiilOfficerIDs
		}
		return nil, mergeUniqueUUIDs(input.OfficerIDs)
	}
}

func (s *service) validateProtocolAssignment(ctx context.Context, input FormInput, protocolUserID *uuid.UUID) error {
	if protocolUserID == nil {
		return nil
	}

	// Akun operator tim (mis. Pendamping Sekjen) diperbolehkan mengajukan atas nama pegawai riil timnya
	if users, err := s.repo.GetUsersByIDs(ctx, []uuid.UUID{*protocolUserID}); err == nil && len(users) > 0 {
		if isTeamOperatorUser(users[0]) {
			return nil
		}
	}

	spjIDs, riilIDs := resolveOfficerGroups(input)
	if containsUUID(spjIDs, *protocolUserID) ||
		containsUUID(riilIDs, *protocolUserID) ||
		containsUUID(input.OfficerIDs, *protocolUserID) {
		return nil
	}

	return validationError(
		"Nama Anda wajib dipilih sebagai salah satu petugas perjalanan dinas",
	)
}

func (s *service) userHasRecordAccess(ctx context.Context, record *Record, userID uuid.UUID) bool {
	if recordContainsOfficer(record, userID) {
		return true
	}
	if record == nil || strings.TrimSpace(record.ActiveEmail) == "" || userID == uuid.Nil {
		return false
	}
	if users, err := s.repo.GetUsersByIDs(ctx, []uuid.UUID{userID}); err == nil && len(users) > 0 {
		return strings.EqualFold(strings.TrimSpace(users[0].Email), strings.TrimSpace(record.ActiveEmail))
	}
	return false
}

func recordContainsOfficer(record *Record, userID uuid.UUID) bool {
	if record == nil || userID == uuid.Nil {
		return false
	}

	for _, officer := range record.Officers {
		if officer.EmployeeID != nil && *officer.EmployeeID == userID {
			return true
		}
	}

	return false
}

func containsUUID(values []uuid.UUID, target uuid.UUID) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}

	return false
}

func (s *service) validateInput(ctx context.Context, input FormInput) error {
	return s.validateInputWithExisting(ctx, input, nil)
}

func (s *service) validateInputWithExisting(ctx context.Context, input FormInput, existing *Record) error {
	if input.ServiceDate.IsZero() {
		return validationError("Tanggal Pelaksanaan Dinas wajib diisi")
	}
	if !isValidCategory(input.Category) {
		return validationError("Kategori Dalkot wajib dipilih")
	}
	officialAllowed := s.isValidOfficial(ctx, input.AccompaniedOfficial)
	if !officialAllowed && existing != nil && strings.EqualFold(strings.TrimSpace(existing.AccompaniedOfficial), strings.TrimSpace(input.AccompaniedOfficial)) {
		officialAllowed = true
	}
	if !officialAllowed {
		return validationError("Pimpinan yang Didampingi tidak valid")
	}
	spjIDs, riilIDs := resolveOfficerGroups(input)
	if len(spjIDs) == 0 && len(riilIDs) == 0 {
		return validationError("Pilih minimal satu petugas perjalanan dinas")
	}
	if err := validateUniqueOfficerIDs(spjIDs, "Transport/SPJ"); err != nil {
		return err
	}
	if err := validateUniqueOfficerIDs(riilIDs, "Uang Harian/Riil"); err != nil {
		return err
	}

	// Tidak ada validasi silang antara SPJ dan RIIL. User Protokol yang sama
	// memang boleh dipilih pada kedua dropdown sekaligus.
	if strings.TrimSpace(input.ActivityName) == "" {
		return validationError("Nama Kegiatan wajib diisi")
	}
	if strings.TrimSpace(input.Location) == "" {
		return validationError("Lokasi wajib dipilih")
	}

	// Isi Laporan dan Dokumentasi bersifat opsional saat pengajuan;
	// dapat dilengkapi setelah perjalanan dinas selesai (sama seperti Luar Kota).

	if !isValidRecordStatus(input.Status) {
		return validationError("Status Pengajuan Dalkot tidak valid")
	}
	return nil
}

func validateUniqueOfficerIDs(ids []uuid.UUID, groupName string) error {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			return validationError("ID Petugas " + groupName + " tidak valid")
		}
		if _, exists := seen[id]; exists {
			return validationError("Petugas " + groupName + " tidak boleh dipilih lebih dari satu kali")
		}
		seen[id] = struct{}{}
	}
	return nil
}

func existingOfficersChanged(existing *Record, saveInput SaveInput) bool {
	if existing == nil {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(existing.Category), strings.TrimSpace(saveInput.Category)) {
		return true
	}
	if existing.TotalSPJAmount != saveInput.TotalSPJAmount || existing.TotalRiilAmount != saveInput.TotalRiilAmount {
		return true
	}
	return false
}

func (s *service) lookupUsersWithFallback(ctx context.Context, ids []uuid.UUID, existing *Record) ([]UserOption, error) {
	if len(ids) == 0 {
		return []UserOption{}, nil
	}
	users, err := s.repo.GetUsersByIDs(ctx, ids)
	if err == nil || existing == nil {
		return users, err
	}
	// Fallback to existing officer snapshot if a previously assigned user was later deactivated/role-changed
	existingMap := make(map[uuid.UUID]UserOption)
	for _, off := range existing.Officers {
		if off.EmployeeID != nil && *off.EmployeeID != uuid.Nil {
			existingMap[*off.EmployeeID] = UserOption{
				ID:       *off.EmployeeID,
				Name:     off.Name,
				NIP:      off.NIP,
				Position: off.Position,
				Grade:    off.Grade,
			}
		}
	}
	activeUsers, _ := s.repo.GetUsers(ctx)
	activeMap := make(map[uuid.UUID]UserOption, len(activeUsers))
	for _, u := range activeUsers {
		activeMap[u.ID] = u
	}
	out := make([]UserOption, 0, len(ids))
	for _, id := range ids {
		if u, ok := activeMap[id]; ok {
			out = append(out, u)
		} else if snap, ok := existingMap[id]; ok {
			out = append(out, snap)
		} else {
			return nil, err
		}
	}
	return out, nil
}

func (s *service) buildSaveInput(
	ctx context.Context,
	input FormInput,
	document *DocumentMetadata,
	existing *Record,
) (SaveInput, error) {
	spjIDs, riilIDs := resolveOfficerGroups(input)

	spjUsers, err := s.lookupUsersWithFallback(ctx, spjIDs, existing)
	if err != nil {
		return SaveInput{}, err
	}
	riilUsers, err := s.lookupUsersWithFallback(ctx, riilIDs, existing)
	if err != nil {
		return SaveInput{}, err
	}

	riilAmount := calculateRiilAmount(input.Category)
	if len(riilUsers) > 0 && riilAmount <= 0 {
		return SaveInput{}, validationError("Nominal Kategori Dalkot tidak valid")
	}

	officers := make([]OfficerSaveInput, 0, len(spjUsers)+len(riilUsers))
	sortOrder := 1
	for _, user := range spjUsers {
		officers = append(officers, OfficerSaveInput{
			EmployeeID:   user.ID,
			OfficerGroup: OfficerGroupSPJ,
			Name:         strings.TrimSpace(user.Name),
			NIP:          strings.TrimSpace(user.NIP),
			Position:     strings.TrimSpace(user.Position),
			Grade:        strings.TrimSpace(user.Grade),
			Amount:       TransportAmount,
			Status:       StatusPending,
			SortOrder:    sortOrder,
		})
		sortOrder++
	}
	for _, user := range riilUsers {
		officers = append(officers, OfficerSaveInput{
			EmployeeID:   user.ID,
			OfficerGroup: OfficerGroupRiil,
			Name:         strings.TrimSpace(user.Name),
			NIP:          strings.TrimSpace(user.NIP),
			Position:     strings.TrimSpace(user.Position),
			Grade:        strings.TrimSpace(user.Grade),
			Amount:       riilAmount,
			Status:       StatusPending,
			SortOrder:    sortOrder,
		})
		sortOrder++
	}

	dalkotType := TypeKebijakanProtokol
	if len(spjUsers) > 0 {
		dalkotType = TypeSPJRill
	}

	result := SaveInput{
		ServiceDate:            input.ServiceDate,
		Category:               strings.TrimSpace(input.Category),
		AccompaniedOfficial:    strings.TrimSpace(input.AccompaniedOfficial),
		DalkotType:             dalkotType,
		PolicyCategory:         categoryToPolicyCode(input.Category),
		AssignmentLetterNumber: strings.TrimSpace(input.AssignmentLetterNumber),
		AssignmentLetterDate:   input.AssignmentLetterDate,
		ActivityName:           strings.TrimSpace(input.ActivityName),
		Location:               strings.TrimSpace(input.Location),
		ReportContent:          strings.TrimSpace(input.ReportContent),
		PimpinanReportContent:  strings.TrimSpace(input.PimpinanReportContent),
		Status:                 normalizeRecordStatus(input.Status),
		TotalSPJAmount:         int64(len(spjUsers)) * TransportAmount,
		TotalRiilAmount:        int64(len(riilUsers)) * riilAmount,
		Officers:               officers,
		AssignmentLetters:      input.AssignmentLetters,
		HasAssignmentLetters:   input.HasAssignmentLetters,
		ReportMeta:             input.ReportMeta,
		HasReportMeta:          input.HasReportMeta,
	}
	if !result.HasReportMeta && existing != nil && len(existing.ReportMeta) > 0 {
		result.ReportMeta = existing.ReportMeta
	}

	if document != nil {
		result.DocumentFilename = document.Filename
		result.DocumentOriginalName = document.OriginalName
		result.DocumentMIME = document.MIME
		result.DocumentSize = document.Size
	}
	return result, nil
}

func calculateRiilAmount(category string) int64 {
	switch strings.TrimSpace(category) {
	case CategoryUangHarian, CategoryUangHarianTransport:
		return UangHarianAmount
	case CategoryTransport:
		return 0
	case CategoryJamKerja:
		return JamKerjaAmount
	case CategoryOvertime:
		return OvertimeAmount
	case CategoryHariLibur:
		return HariLiburAmount
	default:
		return 0
	}
}

func categoryToPolicyCode(category string) string {
	switch strings.TrimSpace(category) {
	case CategoryUangHarian:
		return "UANG_HARIAN"
	case CategoryTransport:
		return "TRANSPORT"
	case CategoryUangHarianTransport:
		return "UANG_HARIAN_TRANSPORT"
	case CategoryJamKerja:
		return "JAM_KERJA"
	case CategoryOvertime:
		return "OVERTIME"
	case CategoryHariLibur:
		return "HARI_LIBUR"
	default:
		return ""
	}
}

func isValidCategory(value string) bool {
	switch strings.TrimSpace(value) {
	case CategoryUangHarian, CategoryTransport, CategoryUangHarianTransport,
		CategoryJamKerja, CategoryOvertime, CategoryHariLibur:
		return true
	default:
		return false
	}
}

func (s *service) isValidOfficial(ctx context.Context, value string) bool {
	trimmed := strings.TrimSpace(value)
	// Tanpa Pimpinan diperbolehkan (sama seperti form pengajuan Luar Kota)
	if trimmed == "" {
		return true
	}
	for _, opt := range s.getEffectiveOfficials(ctx) {
		if strings.EqualFold(opt.Value, trimmed) {
			return true
		}
	}
	for _, opt := range defaultOfficials {
		if strings.EqualFold(opt.Value, trimmed) {
			return true
		}
	}
	for _, legacy := range legacyOfficialValues {
		if strings.EqualFold(legacy, trimmed) {
			return true
		}
	}
	return false
}

func isValidRecordStatus(value string) bool {
	switch strings.TrimSpace(value) {
	case "", StatusDraft, StatusPending, StatusSukses, StatusDitolak:
		return true
	default:
		return false
	}
}

func normalizeRecordStatus(value string) string {
	switch strings.TrimSpace(value) {
	case StatusPending:
		return StatusPending
	case StatusSukses:
		return StatusSukses
	case StatusDitolak:
		return StatusDitolak
	case StatusDraft:
		return StatusDraft
	default:
		return StatusPending
	}
}

func validationError(message string) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, message)
}

func (s *service) saveDocument(header *multipart.FileHeader) (*DocumentMetadata, error) {
	if header == nil {
		return nil, nil
	}
	if header.Size <= 0 {
		return nil, validationError("Dokumentasi kosong atau tidak valid")
	}
	if header.Size > MaxDocumentSize {
		return nil, validationError("Ukuran dokumentasi maksimal 5 MB")
	}

	source, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("gagal membuka dokumentasi Dalkot: %w", err)
	}
	defer source.Close()

	headerBytes := make([]byte, 512)
	readLength, readErr := source.Read(headerBytes)
	if readErr != nil && readErr != io.EOF {
		return nil, fmt.Errorf("gagal membaca dokumentasi Dalkot: %w", readErr)
	}
	if readLength == 0 {
		return nil, validationError("Dokumentasi kosong atau tidak valid")
	}

	mimeType := http.DetectContentType(headerBytes[:readLength])
	allowedTypes := map[string]string{
		"application/pdf": "pdf",
		"image/jpeg":      "jpg",
		"image/png":       "png",
	}
	extension, allowed := allowedTypes[mimeType]
	if !allowed {
		return nil, validationError("Dokumentasi hanya boleh berupa PDF, JPG, JPEG, atau PNG")
	}
	if mimeType == "application/pdf" && !strings.HasPrefix(string(headerBytes[:readLength]), "%PDF-") {
		return nil, validationError("File PDF tidak valid")
	}

	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("gagal membaca ulang dokumentasi Dalkot: %w", err)
	}
	switch mimeType {
	case "image/jpeg":
		if _, err := jpeg.DecodeConfig(source); err != nil {
			return nil, validationError("File JPG atau JPEG tidak valid")
		}
	case "image/png":
		if _, err := png.DecodeConfig(source); err != nil {
			return nil, validationError("File PNG tidak valid")
		}
	}
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("gagal membaca ulang dokumentasi Dalkot: %w", err)
	}

	if err := os.MkdirAll(s.uploadDir, 0o755); err != nil {
		return nil, fmt.Errorf("gagal membuat folder dokumentasi Dalkot: %w", err)
	}
	filename := "dalkot_" + uuid.NewString() + "." + extension
	targetPath := filepath.Join(s.uploadDir, filename)
	target, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat dokumentasi Dalkot: %w", err)
	}

	written, copyErr := io.Copy(target, io.LimitReader(source, MaxDocumentSize+1))
	closeErr := target.Close()
	if copyErr != nil {
		_ = os.Remove(targetPath)
		return nil, fmt.Errorf("gagal menyimpan dokumentasi Dalkot: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(targetPath)
		return nil, fmt.Errorf("gagal menutup dokumentasi Dalkot: %w", closeErr)
	}
	if written > MaxDocumentSize {
		_ = os.Remove(targetPath)
		return nil, validationError("Ukuran dokumentasi maksimal 5 MB")
	}

	return &DocumentMetadata{
		Filename:     filename,
		OriginalName: sanitizeOriginalFilename(header.Filename, extension),
		MIME:         mimeType,
		Size:         written,
	}, nil
}

func sanitizeOriginalFilename(filename, fallbackExtension string) string {
	normalized := strings.ReplaceAll(filename, "\\", "/")
	originalName := filepath.Base(normalized)
	originalName = strings.Map(func(character rune) rune {
		if character < 32 || character == 127 {
			return -1
		}
		return character
	}, originalName)
	originalName = strings.TrimSpace(originalName)
	if originalName == "" || originalName == "." {
		originalName = "dokumentasi." + fallbackExtension
	}
	nameRunes := []rune(originalName)
	if len(nameRunes) > 240 {
		originalName = string(nameRunes[:240])
	}
	return originalName
}

func (s *service) removeDocument(filename string) {
	safeFilename := filepath.Base(filename)
	if safeFilename == "" || safeFilename == "." {
		return
	}
	_ = os.Remove(filepath.Join(s.uploadDir, safeFilename))
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

func IsInvalidInput(err error) bool {
	return errors.Is(err, ErrInvalidInput)
}