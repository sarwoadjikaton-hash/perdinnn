package record

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/config"
	"github.com/kemnaker/perjadin-backend/internal/domain/master"
	"github.com/kemnaker/perjadin-backend/internal/domain/notification"
	"github.com/kemnaker/perjadin-backend/internal/domain/user"
	"github.com/kemnaker/perjadin-backend/internal/models"
	"github.com/kemnaker/perjadin-backend/internal/utils"
	"github.com/kemnaker/perjadin-backend/internal/utils/document"
	"github.com/kemnaker/perjadin-backend/internal/utils/terbilang"
	"github.com/labstack/echo/v4"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type Handler struct {
	svc       Service
	userRepo  user.Repository
	masterSvc master.Service
	cfg       *config.Config
	docGen    *document.Generator
	notifier  *notification.Service
}

func (h *Handler) SetNotifier(n *notification.Service) {
	h.notifier = n
}

func NewHandler(s Service, userRepo user.Repository, cfg *config.Config, masterSvc master.Service) *Handler {
	gotenbergURL := os.Getenv("GOTENBERG_URL")
	if gotenbergURL == "" {
		gotenbergURL = "http://gotenberg:3000"
	}

	return &Handler{
		svc:       s,
		userRepo:  userRepo,
		masterSvc: masterSvc,
		cfg:       cfg,
		docGen:    document.NewGenerator(gotenbergURL, "templates"),
	}
}

func (h *Handler) notifyEmployee(record *models.TravelRecord) {
	if h.cfg.Fonnte.Token == "" {
		return
	}

	u, err := h.userRepo.GetUserByID(record.EmployeeID)
	if err != nil || u == nil || u.NomorHP == "" {
		return
	}

	locationsStr := ""
	if len(record.Locations) > 0 {
		for _, loc := range record.Locations {
			locationsStr += fmt.Sprintf("\n📍 *Tujuan:* %s, %s\n📅 *Tanggal:* %s s/d %s",
				loc.Location, loc.Province, loc.StartDate.Format("02 Jan 2006"), loc.EndDate.Format("02 Jan 2006"))
		}
	} else {
		locationsStr = fmt.Sprintf("\n📍 *Tujuan:* %s, %s\n📅 *Tanggal:* %s s/d %s",
			record.Location, record.Province, record.StartDate.Format("02 Jan 2006"), record.EndDate.Format("02 Jan 2006"))
	}

	message := fmt.Sprintf("Halo *%s*,\n\nAnda telah ditugaskan untuk melaksanakan perjalanan dinas dengan rincian sebagai berikut:\n%s\n\n🎯 *Kegiatan:* %s\n\nHarap persiapkan diri Anda dan cek aplikasi untuk detail lebih lanjut.\n\n_Pesan ini dikirim otomatis oleh Sistem Perjadin Protokol Kemnaker RI_",
		u.Name, locationsStr, record.Purpose)

	err = utils.SendWhatsAppMessage(h.cfg, u.NomorHP, message)
	if err != nil {
		fmt.Printf("Failed to send WhatsApp message to %s: %v\n", u.NomorHP, err)
	} else {
		fmt.Printf("Successfully sent WhatsApp notification to %s\n", u.NomorHP)
	}
}

func addWorkingDays(t time.Time, days int, holidays []time.Time) time.Time {
	isHoliday := func(d time.Time) bool {
		for _, h := range holidays {
			if d.Year() == h.Year() && d.Month() == h.Month() && d.Day() == h.Day() {
				return true
			}
		}
		return false
	}

	for i := 0; i < days; i++ {
		t = t.AddDate(0, 0, 1)
		for t.Weekday() == time.Saturday || t.Weekday() == time.Sunday || isHoliday(t) {
			t = t.AddDate(0, 0, 1)
		}
	}
	return t
}

func (h *Handler) mapTravelToDocument(record *models.TravelRecord, localIndex int) map[string]interface{} {
	// spdSubNumber is the sequence number of the employee within the specific ID-SPJ group.
	// It is formatted as "001", "002", etc.
	titleCaser := cases.Title(language.Indonesian)
	days := 0
	if !record.StartDate.IsZero() && !record.EndDate.IsZero() {
		days = int(record.EndDate.Sub(record.StartDate).Hours()/24) + 1
	}

	formatRupiahWithRp := func(amount float64) string {
		if amount == 0 {
			return "-"
		}
		return fmt.Sprintf("Rp %s", utils.FormatRupiah(amount))
	}
	formatRupiahNoRp := func(amount float64) string {
		if amount == 0 {
			return "-"
		}
		return utils.FormatRupiah(amount)
	}
	formatNumber := func(n int) string {
		if n == 0 {
			return "-"
		}
		return fmt.Sprintf("%d", n)
	}

	dest := record.Location
	prov := record.Province
	if len(record.Locations) > 0 {
		var locs []string
		var provs []string
		seenProvs := make(map[string]bool)
		for _, l := range record.Locations {
			locs = append(locs, titleCaser.String(l.Location))
			pName := titleCaser.String(l.Province)
			if pName != "" && !seenProvs[pName] {
				provs = append(provs, pName)
				seenProvs[pName] = true
			}
		}
		dest = strings.Join(locs, " & ")
		prov = strings.Join(provs, " & ")
	}
	transportMode := ""
	if record.Cost != nil && record.Cost.TransportMode != "" {
		transportMode = record.Cost.TransportMode
	}
	spdSubNumber := fmt.Sprintf("%03d", localIndex)

	noSurat := strings.TrimSpace(record.SuratTugasNumber)
	tglSurat := record.SuratTugasDate
	numberGap := "\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0"
	dateGap := "\u00A0\u00A0\u00A0\u00A0\u00A0"

	extractNumericID := func(id string) string {
		if id == "" {
			return spdSubNumber
		}
		parts := strings.Split(id, "-")
		if len(parts) > 0 {
			suffix := parts[len(parts)-1]
			if len(suffix) < 3 {
				return fmt.Sprintf("%03s", suffix)
			}
			return suffix
		}
		return id
	}

	tanggalPerjalananDoc := ""
	if !record.StartDate.IsZero() && !record.EndDate.IsZero() {
		if record.StartDate.Year() == record.EndDate.Year() && record.StartDate.Month() == record.EndDate.Month() && record.StartDate.Day() == record.EndDate.Day() {
			tanggalPerjalananDoc = fmt.Sprintf("Tanggal %d %s %d", record.StartDate.Day(), utils.GetIndonesianMonths()[int(record.StartDate.Month())], record.StartDate.Year())
		} else {
			tanggalPerjalananDoc = fmt.Sprintf("Tanggal %d \u2013 %d %s %d", record.StartDate.Day(), record.EndDate.Day(), utils.GetIndonesianMonths()[int(record.StartDate.Month())], record.StartDate.Year())
			if record.StartDate.Month() != record.EndDate.Month() || record.StartDate.Year() != record.EndDate.Year() {
				tanggalPerjalananDoc = fmt.Sprintf("Tanggal %s \u2013 %s", utils.FormatIndonesianDate(record.StartDate), utils.FormatIndonesianDate(record.EndDate))
			}
		}
	}
	if noSurat == "" {
		noSurat = numberGap // Ruang kosong untuk diisi manual
	} else {
		groupID := extractNumericID(record.SPDNumber)
		if groupID != "" && groupID != spdSubNumber {
			noSurat = strings.Replace(noSurat, groupID, spdSubNumber, 1)
		}
	}
	noSpd := record.SPDNumber
	cleanMaksud := regexp.MustCompile(`\s+`).ReplaceAllString(record.Purpose, " ")
	reKunjungan := regexp.MustCompile(`(?i)\s*kunjungan kerja\s*`)
	cleanMaksud = strings.TrimSpace(reKunjungan.ReplaceAllString(cleanMaksud, " "))
	cleanStakeholder := regexp.MustCompile(`\s+`).ReplaceAllString(record.Stakeholder, " ")
	namaPpk := h.cfg.Signatory.PPKName
	nipPpk := h.cfg.Signatory.PPKNIP
	namaBendahara := h.cfg.Signatory.BendaharaName
	nipBendahara := h.cfg.Signatory.BendaharaNIP
	jabPpk := "Pejabat Pembuat Komitmen"
	jabBendahara := "Bendahara Pengeluaran Pembantu"
	if h.masterSvc != nil {
		gs, errGs := h.masterSvc.GetSettings(context.Background())
		if errGs == nil {
			if gs["ppk_name"] != "" {
				namaPpk = gs["ppk_name"]
			}
			if gs["ppk_nip"] != "" {
				nipPpk = gs["ppk_nip"]
			}
			if gs["bendahara_name"] != "" {
				namaBendahara = gs["bendahara_name"]
			}
			if gs["bendahara_nip"] != "" {
				nipBendahara = gs["bendahara_nip"]
			}
		}
	}
	if record.Report != nil {
		if record.Report.PPKName != "" {
			namaPpk = record.Report.PPKName
		}
		if record.Report.PPKNIP != "" {
			nipPpk = record.Report.PPKNIP
		}
		if record.Report.BendaharaName != "" {
			namaBendahara = record.Report.BendaharaName
		}
		if record.Report.BendaharaNIP != "" {
			nipBendahara = record.Report.BendaharaNIP
		}
	}
	if record.Cost == nil {
		record.Cost = &models.TravelCost{DailyAllowanceRate: 0, DailyAllowanceDays: days}
	}
	tglCetak := tglSurat
	if tglCetak.IsZero() {
		tglCetak = time.Now()
	}
	tanggalMulaiStr := "-"
	if !record.StartDate.IsZero() && !record.EndDate.IsZero() {
		if record.StartDate.Month() == record.EndDate.Month() && record.StartDate.Year() == record.EndDate.Year() {
			if record.StartDate.Day() == record.EndDate.Day() {
				tanggalMulaiStr = ""
			} else {
				tanggalMulaiStr = fmt.Sprintf("%d", record.StartDate.Day())
			}
		} else {
			tanggalMulaiStr = utils.FormatIndonesianDate(record.StartDate)
		}
	}
	isiLaporan := "-"
	if record.Report != nil && record.Report.Text != "" {
		isiLaporan = record.Report.Text
	}

	terbilangHari := "-"
	if days > 0 {
		terbilangHari = strings.ToLower(terbilang.FormatTerbilang(days))
	}

	tingkatBiaya := record.Employee.TingkatBiaya
	if tingkatBiaya == "" {
		tingkatBiaya = "C"
	}

	pejabatBerwenang := "KPA Biro Umum Sekretariat Jenderal Kemnaker"
	instansi := "Kementerian Ketenagakerjaan RI"
	akunAnggaran := "-" // Can be updated if database field is added

	pangkat := record.Employee.Pangkat
	if pangkat == "" {
		pangkat = "-"
	}
	golongan := record.Employee.Golongan
	if golongan == "" {
		golongan = "-"
	}

	now := time.Now()
	refDate := now
	tanggalLaporan := now
	tanggalRincian := now

	var holidays []time.Time
	if record.Report != nil && len(record.Report.TanggalMerah) > 0 {
		var dateStrings []string
		if err := json.Unmarshal(record.Report.TanggalMerah, &dateStrings); err == nil {
			for _, ds := range dateStrings {
				if t, err := time.Parse("2006-01-02", ds); err == nil {
					holidays = append(holidays, t)
				}
			}
		}
	}

	if !record.StartDate.IsZero() {
		refDate = record.StartDate
	}
	if !tglSurat.IsZero() {
		refDate = tglSurat
	}
	if !record.EndDate.IsZero() {
		tanggalLaporan = addWorkingDays(record.EndDate, 1, holidays)
		tanggalRincian = addWorkingDays(record.EndDate, 3, holidays)
	}

	tanggalNoSuratStr := fmt.Sprintf("%s %s %d", dateGap, utils.GetIndonesianMonths()[int(refDate.Month())], refDate.Year())
	bulanRomawiST := utils.GetRomanMonths()[int(refDate.Month())]
	tahunST := refDate.Year()
	if !tglSurat.IsZero() {
		tanggalNoSuratStr = utils.FormatIndonesianDate(tglSurat)
		bulanRomawiST = utils.GetRomanMonths()[int(tglSurat.Month())]
		tahunST = tglSurat.Year()
	}

	vars := map[string]interface{}{
		"bulan_romawi_st": bulanRomawiST,
		"tahun_st":        tahunST,
		"no_spd":          spdSubNumber, "id_spj": noSpd, "no_surat": noSurat,
		"pejabat_berwenang":   pejabatBerwenang,
		"tingkat_biaya":       tingkatBiaya,
		"instansi":            instansi,
		"akun_anggaran":       akunAnggaran,
		"tempat_berangkat":    "Jakarta",
		"tempat_tujuan":       dest,
		"kota_atau_kabupaten": dest,
		"keterangan":          "-",
		"lama_perjalanan":     formatNumber(days),
		"nama_stakeholder":    cleanStakeholder,
		"bulan_no_surat":      utils.GetRomanMonths()[int(refDate.Month())], "tahun_no_surat": refDate.Year(),
		"bulan_romawi":     utils.GetRomanMonths()[int(refDate.Month())],
		"tanggal_no_surat": tanggalNoSuratStr, "bulan_pembayaran": utils.GetIndonesianMonths()[int(refDate.Month())],
		"tahun_pembayaran": refDate.Year(), "tahun_saat_ini": fmt.Sprintf("%d", refDate.Year()),
		"nama": record.Employee.Name, "nama_petugas": record.Employee.Name, "nip": record.Employee.NIP, "nip_petugas": record.Employee.NIP,
		"pangkat": pangkat, "golongan": golongan,
		"pangkat_gol": fmt.Sprintf("%s (%s)", pangkat, golongan), "jabatan": record.Employee.Jabatan,
		"maksud_perjalanan": cleanMaksud, "tujuan_perjalanan": cleanMaksud, "stakeholder": cleanStakeholder,
		"tujuan": dest, "kota": dest, "provinsi": prov, "transportasi": transportMode, "mode_transportasi": transportMode,
		"tanggal_berangkat": utils.FormatIndonesianDate(record.StartDate), "tanggal_mulai": tanggalMulaiStr,
		"tanggal_selesai": utils.FormatIndonesianDate(record.EndDate), "lama_hari": formatNumber(days),
		"tanggal_perjalanan_doc": tanggalPerjalananDoc,
		"terbilang":              terbilangHari,
		"bulan":                  utils.GetIndonesianMonths()[int(record.StartDate.Month())], "tahun": fmt.Sprintf("%d", record.StartDate.Year()),
		"tgl_cetak": utils.FormatIndonesianDate(tglCetak), "nama_ppk": namaPpk, "nip_ppk": nipPpk,
		"nama_bendahara": namaBendahara, "nip_bendahara": nipBendahara, "jabatan_ppk": jabPpk, "jabatan_bendahara": jabBendahara,
		"isi_laporan": isiLaporan, "tanggal_dikeluarkan": utils.FormatIndonesianDate(tglCetak),
		"tanggal_laporan": utils.FormatIndonesianDate(tanggalLaporan), "tanggal_rincian": utils.FormatIndonesianDate(tanggalRincian),
		"tanggal_spd": utils.FormatIndonesianDate(tglCetak), "tgl_spd": utils.FormatIndonesianDate(tglCetak),
		"tanggal_st": utils.FormatIndonesianDate(tglSurat), "tgl_st": utils.FormatIndonesianDate(tglSurat),
	}
	type Detail struct {
		TransportMode         string `json:"transportMode"`
		RegionalTransportType string `json:"regionalTransportType"`
		LocalTransportType    string `json:"localTransportType"`
		AdditionalCosts       []struct {
			Name       string  `json:"name"`
			Category   string  `json:"category"`
			Amount     float64 `json:"amount"`
			TicketGo   float64 `json:"ticketGo"`
			TicketBack float64 `json:"ticketBack"`
			HotelDays  int     `json:"hotelDays"`
			HotelRate  float64 `json:"hotelRate"`
		} `json:"additionalCosts"`
		TicketGo             float64 `json:"ticketGo"`
		TicketBack           float64 `json:"ticketBack"`
		HotelDays            int     `json:"hotelDays"`
		HotelRate            float64 `json:"hotelRate"`
		TransportAmount      float64 `json:"transportAmount"`
		LocalTransportAmount float64 `json:"localTransportAmount"`
	}
	var costDetails []Detail
	if record.Cost != nil && len(record.Cost.Details) > 0 {
		if errUm := json.Unmarshal(record.Cost.Details, &costDetails); errUm != nil {
			fmt.Printf("Unmarshal Cost.Details err: %v\n", errUm)
		}
	}
	ordinals := []string{"satu", "dua", "tiga", "empat", "lima", "enam", "tujuh", "delapan", "sembilan", "sepuluh"}
	for i, ordinal := range ordinals {
		if i < len(record.Locations) {
			loc := record.Locations[i]
			locDays := int(loc.EndDate.Sub(loc.StartDate).Hours()/24) + 1
			vars[fmt.Sprintf("tujuan_%s", ordinal)] = titleCaser.String(loc.Location)
			vars[fmt.Sprintf("hari_%s", ordinal)] = formatNumber(locDays)
			var sbmRate float64
			if record.Cost != nil {
				sbmRate = record.Cost.DailyAllowanceRate
			}
			vars[fmt.Sprintf("sbm_rate_%s", ordinal)] = formatRupiahNoRp(sbmRate)
			if i < len(costDetails) {
				cd := costDetails[i]
				vars[fmt.Sprintf("hotel_rate_%s", ordinal)] = formatRupiahNoRp(cd.HotelRate)
				vars[fmt.Sprintf("tiket_%s", ordinal)] = formatRupiahNoRp(cd.TicketGo + cd.TicketBack)
			}
		}
	}
	if record.Cost != nil {
		var aggTicket, aggLokal, aggHotel, aggTambahan float64
		var totalDays, hotelDays int
		for _, cd := range costDetails {
			isCarMode := cd.TransportMode == "Mobil"
			if !isCarMode {
				aggTicket += cd.TicketGo + cd.TicketBack
			}
			isRegionalAtCost := cd.RegionalTransportType == "at_cost" || cd.RegionalTransportType == "add_cost"
			if !isRegionalAtCost {
				aggLokal += cd.TransportAmount
			}
			aggHotel += float64(cd.HotelDays) * cd.HotelRate
			hotelDays += cd.HotelDays
			for _, ac := range cd.AdditionalCosts {
				switch ac.Name {
				case "Extend Tiket":
					if !isCarMode {
						aggTicket += ac.TicketGo + ac.TicketBack
						aggTambahan += ac.Amount
					}
				case "Extend Penginapan":
					aggHotel += float64(ac.HotelDays) * ac.HotelRate
					hotelDays += ac.HotelDays
				default:
					if ac.Category == "mobil" {
						if isCarMode {
							aggLokal += ac.Amount
						}
					} else if isRegionalAtCost {
						aggLokal += ac.Amount
					}
				}
			}
		}
		for _, loc := range record.Locations {
			d := int(loc.EndDate.Sub(loc.StartDate).Hours()/24) + 1
			totalDays += d
		}
		if aggTicket == 0 {
			aggTicket = record.Cost.TicketGo + record.Cost.TicketBack
		}
		if aggLokal == 0 {
			aggLokal = record.Cost.LocalTransport
		}
		if aggHotel == 0 {
			aggHotel = record.Cost.HotelRate * float64(record.Cost.HotelDays)
		}
		if hotelDays == 0 {
			hotelDays = record.Cost.HotelDays
		}
		aggSbm := record.Cost.DailyAllowanceRate * float64(totalDays)
		totalAgg := aggTicket + aggLokal + aggSbm + aggHotel + aggTambahan

		penginapanRate := record.Cost.HotelRate
		if hotelDays > 0 {
			penginapanRate = aggHotel / float64(hotelDays)
		}

		vars["total_biaya"] = formatRupiahWithRp(totalAgg)
		vars["biaya_hotel"] = formatRupiahWithRp(aggHotel)
		vars["biaya_pesawat"] = formatRupiahWithRp(aggTicket)
		if totalAgg > 0 {
			vars["terbilang_biaya"] = fmt.Sprintf("%s RUPIAH", strings.ToUpper(terbilang.FormatTerbilang(int(totalAgg))))
		} else {
			vars["terbilang_biaya"] = "-"
		}

		// Rincian specific variables
		vars["tiket_pesawat"] = formatRupiahNoRp(aggTicket)
		vars["transport_lokal"] = formatRupiahNoRp(aggTambahan)
		vars["transport_daerah"] = formatRupiahNoRp(aggLokal)
		vars["sbm"] = formatRupiahNoRp(record.Cost.DailyAllowanceRate)
		vars["total_sbm"] = formatRupiahNoRp(aggSbm)

		if hotelDays > 0 {
			vars["durasi_hotel"] = hotelDays
		} else {
			vars["durasi_hotel"] = "-"
		}

		vars["p"] = formatRupiahNoRp(penginapanRate)
		vars["total_penginapan"] = formatRupiahNoRp(aggHotel)
		vars["total"] = formatRupiahNoRp(totalAgg)

		if totalAgg > 0 {
			vars["total_terbilang"] = strings.ToUpper(terbilang.FormatTerbilang(int(totalAgg))) + " RUPIAH"
		} else {
			vars["total_terbilang"] = "-"
		}
	}
	return vars
}

func (h *Handler) ExportSpdPDF(c echo.Context) error {
	return h.exportDocument(c, "Berkas Luar Kota - SPD.docx", "SPD")
}

func (h *Handler) ExportSpdDocx(c echo.Context) error {
	return h.exportDocumentDocx(c, "Berkas Luar Kota - SPD.docx", "SPD")
}

func normalizeBaseNameForMatch(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	if idx := strings.Index(s, ","); idx != -1 {
		s = s[:idx]
	}
	reTitle := regexp.MustCompile(`\b(prof|dr|drs|dra|ir|h|hj)\.?\s*`)
	s = reTitle.ReplaceAllString(s, "")
	return strings.Join(strings.Fields(s), " ")
}

func isPimpinanTravelRecord(r *models.TravelRecord) bool {
	if r == nil {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(r.Employee.Role), "pimpinan") {
		return true
	}
	pim := ExtractPimpinan(r.Stakeholder)
	if strings.TrimSpace(pim.Nama) == "" || strings.EqualFold(strings.TrimSpace(r.Stakeholder), "Tanpa Pimpinan") {
		return false
	}
	empBase := normalizeBaseNameForMatch(r.Employee.Name)
	pimBase := normalizeBaseNameForMatch(pim.Nama)
	return empBase != "" && pimBase != "" && (empBase == pimBase || strings.Contains(empBase, pimBase) || strings.Contains(pimBase, empBase))
}

func (h *Handler) prepareLaporanVarsAndImages(c echo.Context, record *models.TravelRecord, spdGroupRecords []models.TravelRecord, seqIndex int) (string, string, map[string]interface{}, map[string]document.ImageData, [][]byte) {
	format := strings.ToLower(strings.TrimSpace(c.QueryParam("format")))
	isPimpinan := format == "pimpinan"

	templateName := "laporan dinas pendamping.docx"
	prefixName := "Laporan_Pendamping"
	if isPimpinan {
		templateName = "laporan dinas pimpinan.docx"
		prefixName = "Laporan_Pimpinan"
	}

	// Pisahkan sumber isi laporan & foto antara Pimpinan vs Staf/Pendamping
	reportSource := record
	if isPimpinan {
		for i := range spdGroupRecords {
			cand := &spdGroupRecords[i]
			if isPimpinanTravelRecord(cand) {
				if cand.Report != nil && (strings.TrimSpace(cand.Report.Text) != "" || len(cand.Report.Files) > 2) {
					reportSource = cand
					break
				}
				if !isPimpinanTravelRecord(reportSource) {
					reportSource = cand
				}
			}
		}
	} else {
		if isPimpinanTravelRecord(reportSource) {
			for i := range spdGroupRecords {
				cand := &spdGroupRecords[i]
				if !isPimpinanTravelRecord(cand) {
					reportSource = cand
					if cand.Report != nil && (strings.TrimSpace(cand.Report.Text) != "" || len(cand.Report.Files) > 2) {
						break
					}
				}
			}
		}
	}

	vars := h.mapTravelToDocument(reportSource, seqIndex)
	vars["tanggal_dikeluarkan"] = vars["tanggal_laporan"]
	vars["tgl_cetak"] = vars["tanggal_laporan"]

	// Common dates
	tglPerjalanan := ""
	if !record.StartDate.IsZero() && !record.EndDate.IsZero() {
		if record.StartDate.Year() == record.EndDate.Year() && record.StartDate.Month() == record.EndDate.Month() && record.StartDate.Day() == record.EndDate.Day() {
			tglPerjalanan = fmt.Sprintf("%d %s %d", record.StartDate.Day(), utils.GetIndonesianMonths()[int(record.StartDate.Month())], record.StartDate.Year())
		} else if record.StartDate.Year() == record.EndDate.Year() && record.StartDate.Month() == record.EndDate.Month() {
			tglPerjalanan = fmt.Sprintf("%d \u2013 %d %s %d", record.StartDate.Day(), record.EndDate.Day(), utils.GetIndonesianMonths()[int(record.StartDate.Month())], record.StartDate.Year())
		} else {
			tglPerjalanan = fmt.Sprintf("%s \u2013 %s", utils.FormatIndonesianDate(record.StartDate), utils.FormatIndonesianDate(record.EndDate))
		}
	}

	var tempatPerjalanan string
	if len(record.Locations) > 0 {
		var parts []string
		for _, l := range record.Locations {
			loc := strings.TrimSpace(l.Location)
			prov := strings.TrimSpace(l.Province)
			if loc != "" && prov != "" && !strings.Contains(strings.ToLower(loc), strings.ToLower(prov)) {
				parts = append(parts, fmt.Sprintf("%s, %s", loc, prov))
			} else if loc != "" {
				parts = append(parts, loc)
			} else if prov != "" {
				parts = append(parts, prov)
			}
		}
		tempatPerjalanan = strings.Join(parts, " & ")
	} else {
		dest := strings.TrimSpace(record.Location)
		prov := strings.TrimSpace(record.Province)
		tempatPerjalanan = dest
		if prov != "" && !strings.Contains(strings.ToLower(dest), strings.ToLower(prov)) {
			if dest != "" {
				tempatPerjalanan = fmt.Sprintf("%s, %s", dest, prov)
			} else {
				tempatPerjalanan = prov
			}
		}
	}

	refDate := time.Now()
	if !record.StartDate.IsZero() {
		refDate = record.StartDate
	}
	if !record.SuratTugasDate.IsZero() {
		refDate = record.SuratTugasDate
	}
	tahunST := refDate.Year()
	bulanRomawiST := utils.GetRomanMonths()[int(refDate.Month())]
	bulanNamaST := utils.GetIndonesianMonths()[int(refDate.Month())]

	rawNoST := strings.TrimSpace(record.SuratTugasNumber)
	noSTDisplay := fmt.Sprintf("1/\u00A0\u00A0\u00A0\u00A0/UM.06.02/%s/%d", bulanRomawiST, tahunST)
	if rawNoST != "" {
		if strings.Contains(rawNoST, "/") {
			noSTDisplay = rawNoST
		} else {
			noSTDisplay = fmt.Sprintf("1/%s/UM.06.02/%s/%d", rawNoST, bulanRomawiST, tahunST)
		}
	}
	tglSTDisplay := fmt.Sprintf("\u00A0\u00A0\u00A0\u00A0 %s %d", bulanNamaST, tahunST)
	if !record.SuratTugasDate.IsZero() {
		tglSTDisplay = utils.FormatIndonesianDate(record.SuratTugasDate)
	}

	pimpinan := ExtractPimpinan(record.Stakeholder)

	vars["no_st_display"] = noSTDisplay
	vars["tgl_st_display"] = tglSTDisplay
	vars["tujuan_perjalanan_dinas"] = vars["maksud_perjalanan"]
	if vars["tujuan_perjalanan_dinas"] == "" || vars["tujuan_perjalanan_dinas"] == "-" {
		vars["tujuan_perjalanan_dinas"] = record.Purpose
	}
	vars["tanggal_perjalanan_dinas"] = tglPerjalanan
	vars["tempat_perjalanan_dinas"] = tempatPerjalanan
	vars["isi_laporan_dinas"] = vars["isi_laporan"]
	vars["tanggal_laporan_dinas"] = vars["tanggal_laporan"]
	vars["bulan_tahun_st"] = fmt.Sprintf("%s %d", bulanNamaST, tahunST)

	// Pimpinan variables
	vars["nama_pimpinan"] = pimpinan.Nama
	vars["jabatan_pimpinan"] = pimpinan.Jabatan
	if strings.TrimSpace(pimpinan.Nama) == "" || strings.EqualFold(strings.TrimSpace(record.Stakeholder), "Tanpa Pimpinan") {
		vars["nama_pimpinan"] = "-"
		vars["jabatan_pimpinan"] = "Pelaksana Perjalanan Dinas"
	}

	// Muat data pengguna terbaru dari Manajemen Pengguna (tabel users) agar NIP & Jabatan selalu sinkron
	userByID := make(map[uuid.UUID]*models.User)
	userByEmail := make(map[string]*models.User)
	userByName := make(map[string]*models.User)
	var allUsers []*models.User
	normalizeUserKey := func(s string) string {
		return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(s)), " "))
	}
	if h.userRepo != nil {
		if users, uErr := h.userRepo.GetUsers(); uErr == nil {
			for i := range users {
				u := &users[i]
				allUsers = append(allUsers, u)
				userByID[u.ID] = u
				if em := strings.ToLower(strings.TrimSpace(u.Email)); em != "" {
					userByEmail[em] = u
				}
				if nm := normalizeUserKey(u.Name); nm != "" {
					userByName[nm] = u
				}
			}
		}
	}
	lookupUser := func(id uuid.UUID, email, name string) *models.User {
		if id != uuid.Nil {
			if u, ok := userByID[id]; ok {
				return u
			}
		}
		if em := strings.ToLower(strings.TrimSpace(email)); em != "" {
			if u, ok := userByEmail[em]; ok {
				return u
			}
		}
		norm := normalizeUserKey(name)
		if norm != "" {
			if u, ok := userByName[norm]; ok {
				return u
			}
			// Fallback: cocokkan nama tanpa gelar (sebelum tanda koma)
			baseTarget := strings.TrimSpace(strings.Split(norm, ",")[0])
			for _, u := range allUsers {
				uBase := strings.TrimSpace(strings.Split(normalizeUserKey(u.Name), ",")[0])
				if uBase != "" && uBase == baseTarget {
					return u
				}
			}
		}
		return nil
	}
	formatNIPDisplay := func(raw string) string {
		nip := strings.TrimSpace(raw)
		if nip == "" || nip == "-" || strings.EqualFold(nip, "NIP. -") || strings.EqualFold(nip, "NIP.") {
			return "-"
		}
		if !strings.HasPrefix(strings.ToLower(nip), "nip") {
			return "NIP. " + nip
		}
		return nip
	}

	// Pendamping variables (kecualikan Pimpinan agar TTD Laporan Pendamping hanya memuat Staf/Pendamping)
	type PendampingInfo struct {
		Name    string
		NIP     string
		Jabatan string
	}
	var pendampings []PendampingInfo
	var staffGroupRecords []models.TravelRecord
	for _, r := range spdGroupRecords {
		if isPimpinanTravelRecord(&r) {
			continue
		}
		staffGroupRecords = append(staffGroupRecords, r)
		emp := r.Employee
		if emp.Name != "" {
			u := lookupUser(r.EmployeeID, emp.Email, emp.Name)
			rawNIP := emp.NIP
			jab := emp.Jabatan
			if u != nil {
				if strings.TrimSpace(u.NIP) != "" {
					rawNIP = u.NIP
				}
				if strings.TrimSpace(u.Jabatan) != "" {
					jab = u.Jabatan
				}
			}
			if strings.TrimSpace(jab) == "" {
				jab = "Pelaksana Biro Umum"
			}
			pendampings = append(pendampings, PendampingInfo{
				Name:    emp.Name,
				NIP:     formatNIPDisplay(rawNIP),
				Jabatan: jab,
			})
		}
	}

	for idx := 1; idx <= 10; idx++ {
		i := idx - 1
		if i < len(pendampings) {
			vars[fmt.Sprintf("nama_pendamping_%d", idx)] = pendampings[i].Name
			vars[fmt.Sprintf("nip_pendamping_%d", idx)] = formatNIPDisplay(pendampings[i].NIP)
			vars[fmt.Sprintf("jabatan_pendamping_%d", idx)] = pendampings[i].Jabatan
		} else {
			vars[fmt.Sprintf("nama_pendamping_%d", idx)] = "__REMOVE_ROW__"
			vars[fmt.Sprintf("nip_pendamping_%d", idx)] = ""
			vars[fmt.Sprintf("jabatan_pendamping_%d", idx)] = ""
		}
	}

	// Backwards compatibility for legacy template if ever used
	ordinals := []string{"satu", "dua", "tiga", "empat", "lima", "enam", "tujuh", "delapan", "sembilan", "sepuluh"}
	for i, ordinal := range ordinals {
		if i < len(staffGroupRecords) {
			emp := staffGroupRecords[i].Employee
			rawNIP := emp.NIP
			if u := lookupUser(staffGroupRecords[i].EmployeeID, emp.Email, emp.Name); u != nil && strings.TrimSpace(u.NIP) != "" {
				rawNIP = u.NIP
			}
			nipPlain := strings.TrimSpace(rawNIP)
			if nipPlain == "" {
				nipPlain = "-"
			}
			vars[fmt.Sprintf("nama_petugas_%s", ordinal)] = emp.Name
			vars[fmt.Sprintf("nip_petugas_%s", ordinal)] = nipPlain
			vars[fmt.Sprintf("no_urut_%s", ordinal)] = fmt.Sprintf("%d.", i+1)
		} else {
			vars[fmt.Sprintf("nama_petugas_%s", ordinal)] = "__REMOVE_ROW__"
			vars[fmt.Sprintf("nip_petugas_%s", ordinal)] = ""
			vars[fmt.Sprintf("no_urut_%s", ordinal)] = ""
		}
	}

	fotoOrdinals := []string{"satu", "dua", "tiga", "empat"}
	images := make(map[string]document.ImageData)
	var pdfAttachments [][]byte
	lampiranIndex := 1
	fotoIndex := 0

	addLamp := func(data, path, mime string, isFoto bool) {
		if data == "" && path != "" {
			cleanPath := strings.TrimPrefix(path, "/")
			cleanPath = strings.TrimPrefix(cleanPath, "uploads/")
			cleanPath = strings.TrimPrefix(cleanPath, "/")

			content, err := os.ReadFile(filepath.Join("uploads", cleanPath))
			if err == nil {
				data = base64.StdEncoding.EncodeToString(content)
			}
		}
		if data == "" {
			return
		}
		if strings.HasPrefix(mime, "image/") {
			if isFoto {
				if fotoIndex < 4 {
					fotoKey := fmt.Sprintf("foto_%d", fotoIndex+1)
					images[fotoKey] = document.ImageData{Data: data, MimeType: mime}
					images[fmt.Sprintf("foto_dokumentasi_%s", fotoOrdinals[fotoIndex])] = document.ImageData{Data: data, MimeType: mime}
					fotoIndex++
				}
			} else {
				if lampiranIndex <= 100 {
					images[fmt.Sprintf("lampiran_%d", lampiranIndex)] = document.ImageData{Data: data, MimeType: mime}
					lampiranIndex++
				}
			}
		} else if mime == "application/pdf" {
			raw := data
			if i := strings.Index(raw, ","); i != -1 {
				raw = raw[i+1:]
			}
			b, decErr := base64.StdEncoding.DecodeString(raw)
			if decErr == nil {
				pdfAttachments = append(pdfAttachments, b)
			}
		}
	}

	type FileObj struct {
		Data string `json:"data"`
		Type string `json:"type"`
		Path string `json:"path"`
	}
	processedFoto := false
	// Prioritaskan foto dokumentasi milik scope laporan yang dicetak (Pimpinan vs Staf/Pendamping)
	if reportSource != nil && reportSource.Report != nil && len(reportSource.Report.Files) > 0 {
		var files []FileObj
		if umErr := json.Unmarshal(reportSource.Report.Files, &files); umErr == nil && len(files) > 0 {
			for _, f := range files {
				addLamp(f.Data, f.Path, f.Type, true)
			}
			processedFoto = true
		}
	}
	if !processedFoto {
		for _, r := range spdGroupRecords {
			if isPimpinan != isPimpinanTravelRecord(&r) {
				continue
			}
			if !processedFoto && r.Report != nil && len(r.Report.Files) > 0 {
				var files []FileObj
				if umErr := json.Unmarshal(r.Report.Files, &files); umErr == nil && len(files) > 0 {
					for _, f := range files {
						addLamp(f.Data, f.Path, f.Type, true)
					}
					processedFoto = true
				}
			}
		}
	}
	// Fallback kompatibilitas untuk perjalanan lama yang belum punya record Pimpinan terpisah
	if !processedFoto {
		for _, r := range spdGroupRecords {
			if !processedFoto && r.Report != nil && len(r.Report.Files) > 0 {
				var files []FileObj
				if umErr := json.Unmarshal(r.Report.Files, &files); umErr == nil && len(files) > 0 {
					for _, f := range files {
						addLamp(f.Data, f.Path, f.Type, true)
					}
					processedFoto = true
				}
			}
		}
	}

	if fotoIndex == 0 {
		vars["foto_section_title"] = "__REMOVE_P__"
		vars["foto_1"] = "__REMOVE_P__"
		vars["foto_sep_12"] = ""
		vars["foto_2"] = ""
		vars["foto_3"] = "__REMOVE_P__"
		vars["foto_sep_34"] = ""
		vars["foto_4"] = ""
	} else {
		vars["foto_section_title"] = "Foto Kegiatan Perjalanan Dinas"
		if fotoIndex >= 2 {
			vars["foto_sep_12"] = "\u00A0\u00A0\u00A0"
		} else {
			vars["foto_sep_12"] = ""
		}
		if fotoIndex <= 2 {
			vars["foto_3"] = "__REMOVE_P__"
			vars["foto_sep_34"] = ""
			vars["foto_4"] = ""
		} else if fotoIndex >= 4 {
			vars["foto_sep_34"] = "\u00A0\u00A0\u00A0"
		} else {
			vars["foto_sep_34"] = ""
		}
		for i := 1; i <= 4; i++ {
			key := fmt.Sprintf("foto_%d", i)
			if _, ok := images[key]; !ok {
				if _, preset := vars[key]; !preset {
					vars[key] = ""
				}
			}
		}
	}

	for _, ordinal := range fotoOrdinals {
		key := fmt.Sprintf("foto_dokumentasi_%s", ordinal)
		if _, ok := images[key]; !ok {
			vars[key] = "__REMOVE_ROW__"
		}
	}

	for i := 1; i <= 100; i++ {
		key := fmt.Sprintf("lampiran_%d", i)
		if _, ok := images[key]; !ok {
			vars[key] = "__REMOVE_P__"
		}
	}

	return templateName, prefixName, vars, images, pdfAttachments
}

func (h *Handler) ExportLaporanPDF(c echo.Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("panic: %v", r))
		}
	}()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid record ID")
	}
	record, err := h.svc.GetRecordByID(c.Request().Context(), id)
	if err != nil || record == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Record not found")
	}

	spdGroupRecords := h.getGroupRecordsSorted(record.SPDNumber)

	seqIndex := 0
	if noSpdStr := c.QueryParam("no_spd"); noSpdStr != "" {
		fmt.Sscanf(noSpdStr, "%d", &seqIndex)
	}
	if seqIndex == 0 {
		seqIndex, _ = h.svc.GetFactualSequenceNumber(c.Request().Context(), record.ID, record.CreatedAt)
	}

	templateName, prefixName, vars, images, pdfAttachments := h.prepareLaporanVarsAndImages(c, record, spdGroupRecords, seqIndex)

	payload := document.DocumentRequest{TemplateName: templateName, Variables: vars}
	pdfBytes, err := h.docGen.GenerateWithImages(c.Request().Context(), payload, images)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if len(pdfAttachments) > 0 {
		merged, err := h.docGen.MergePDFs(c.Request().Context(), append([][]byte{pdfBytes}, pdfAttachments...))
		if err == nil {
			pdfBytes = merged
		}
	}

	filename := fmt.Sprintf("%s_%s_%s.pdf", prefixName, record.Employee.Name, record.SPDNumber)
	c.Response().Header().Set(echo.HeaderContentDisposition, fmt.Sprintf("attachment; filename=\"%s\"", filename))
	return c.Blob(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *Handler) ExportLaporanDocx(c echo.Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("panic: %v", r))
		}
	}()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid record ID")
	}
	record, err := h.svc.GetRecordByID(c.Request().Context(), id)
	if err != nil || record == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Record not found")
	}

	spdGroupRecords := h.getGroupRecordsSorted(record.SPDNumber)

	seqIndex := 0
	if noSpdStr := c.QueryParam("no_spd"); noSpdStr != "" {
		fmt.Sscanf(noSpdStr, "%d", &seqIndex)
	}
	if seqIndex == 0 {
		seqIndex, _ = h.svc.GetFactualSequenceNumber(c.Request().Context(), record.ID, record.CreatedAt)
	}

	templateName, prefixName, vars, images, _ := h.prepareLaporanVarsAndImages(c, record, spdGroupRecords, seqIndex)

	payload := document.DocumentRequest{TemplateName: templateName, Variables: vars}
	docxBytes, errD := h.docGen.GenerateDocxWithImages(c.Request().Context(), payload, images)
	if errD != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, errD.Error())
	}
	filename := fmt.Sprintf("%s_%s_%s.docx", prefixName, record.Employee.Name, record.SPDNumber)
	c.Response().Header().Set(echo.HeaderContentDisposition, fmt.Sprintf("attachment; filename=\"%s\"", filename))
	return c.Blob(http.StatusOK, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", docxBytes)
}

func (h *Handler) ExportRincianPDF(c echo.Context) error {
	return h.exportDocument(c, "Berkas Luar Kota - rincian pembayaran.docx", "Rincian")
}

func (h *Handler) ExportRincianDocx(c echo.Context) error {
	return h.exportDocumentDocx(c, "Berkas Luar Kota - rincian pembayaran.docx", "Rincian")
}

type SuratTugasPreviewRequest struct {
	NoST              string `json:"no_st"`
	BulanST           string `json:"bulan_st"`
	TahunST           string `json:"tahun_st"`
	IsiMenimbang      string `json:"isi_menimbang"`
	Dasar4            string `json:"dasar_4"`
	SuratUndangan     string `json:"surat_undangan"`
	NamaPimpinan      string `json:"nama_pimpinan"`
	JabatanPimpinan   string `json:"jabatan_pimpinan"`
	Untuk1            string `json:"untuk_1"`
	UntukDilaksanakan string `json:"untuk_dilaksanakan"`
	TanggalST         string `json:"tanggal_st"`
}

func parseSuratTugasParts(rawNumber string, date time.Time) (noST, bulanST, tahunST string) {
	if date.IsZero() {
		date = time.Now()
	}
	bulanST = utils.GetRomanMonths()[int(date.Month())]
	tahunST = fmt.Sprintf("%d", date.Year())
	if tahunST == "0" || date.Year() < 2020 {
		tahunST = "2026"
	}

	clean := strings.TrimSpace(rawNumber)
	if clean == "" {
		return "-", bulanST, tahunST
	}

	parts := strings.Split(clean, "/")
	if len(parts) >= 4 {
		noST = strings.TrimSpace(parts[1])
		if len(parts) >= 5 {
			b := strings.TrimSpace(parts[3])
			if b != "" {
				bulanST = b
			}
			y := strings.TrimSpace(parts[4])
			if y != "" {
				tahunST = y
			}
		}
		return noST, bulanST, tahunST
	}

	isNum := true
	for _, r := range clean {
		if r < '0' || r > '9' {
			isNum = false
			break
		}
	}
	if isNum {
		return clean, bulanST, tahunST
	}

	return clean, bulanST, tahunST
}

func (h *Handler) prepareSuratTugasVars(ctx context.Context, record *models.TravelRecord) (map[string]interface{}, error) {
	settings, _ := h.masterSvc.GetSettings(ctx)
	if settings == nil {
		settings = make(map[string]string)
	}

	refDate := time.Now()
	if !record.StartDate.IsZero() {
		refDate = record.StartDate
	}
	if !record.SuratTugasDate.IsZero() {
		refDate = record.SuratTugasDate
	}

	noST, bulanST, tahunST := parseSuratTugasParts(record.SuratTugasNumber, refDate)

	var pimpinan PimpinanInfo
	if strings.TrimSpace(record.Stakeholder) != "" {
		pimpinan = ExtractPimpinan(record.Stakeholder)
	}

	tglPerjalanan := utils.FormatIndonesianDate(record.StartDate)
	if !record.EndDate.IsZero() && record.EndDate != record.StartDate {
		tglPerjalanan = fmt.Sprintf("%s s.d %s", utils.FormatIndonesianDate(record.StartDate), utils.FormatIndonesianDate(record.EndDate))
	}

	tempat := record.Location
	if len(record.Locations) > 0 {
		var parts []string
		for _, l := range record.Locations {
			city := strings.TrimSpace(l.Location)
			p := strings.TrimSpace(l.Province)
			switch {
			case city != "" && p != "" && !strings.Contains(strings.ToLower(city), strings.ToLower(p)):
				parts = append(parts, fmt.Sprintf("%s, %s", city, p))
			case city != "":
				parts = append(parts, city)
			case p != "":
				parts = append(parts, p)
			}
		}
		if len(parts) > 0 {
			tempat = strings.Join(parts, " & ")
		}
	} else if record.Province != "" && !strings.Contains(strings.ToLower(tempat), strings.ToLower(record.Province)) {
		if tempat != "" {
			tempat = fmt.Sprintf("%s, %s", tempat, record.Province)
		} else {
			tempat = record.Province
		}
	}

	isiMenimbang := settings["st_isi_menimbang"]
	if isiMenimbang == "" {
		isiMenimbang = "di bidang keprotokolan dan pendampingan pimpinan"
	}

	dasar4 := settings["st_dasar_4"]
	if strings.TrimSpace(dasar4) == "" {
		dasar4 = "__REMOVE_P__"
	}

	suratUndangan := settings["st_surat_undangan"]
	if strings.TrimSpace(suratUndangan) == "" {
		suratUndangan = "__REMOVE_P__"
	}

	untuk1 := record.Purpose
	if untuk1 == "" || untuk1 == "-" {
		if strings.TrimSpace(record.Stakeholder) != "" {
			untuk1 = "melaksanakan pendampingan kunjungan kerja pimpinan dalam rangka koordinasi pelaksanaan program ketenagakerjaan dan dialog dengan stakeholder daerah"
		} else {
			untuk1 = "melaksanakan perjalanan dinas luar kota dalam rangka koordinasi pelaksanaan program ketenagakerjaan dan dialog dengan stakeholder daerah"
		}
	}

	untukDilaksanakan := fmt.Sprintf("dilaksanakan pada tanggal %s bertempat di %s", tglPerjalanan, tempat)

	tglST := utils.FormatIndonesianDate(refDate)

	vars := map[string]interface{}{
		"no_st":              noST,
		"bulan_st":           bulanST,
		"tahun_st":           tahunST,
		"isi_menimbang":      isiMenimbang,
		"dasar_4":            dasar4,
		"surat_undangan":     suratUndangan,
		"nama_pimpinan":      pimpinan.Nama,
		"jabatan_pimpinan":   pimpinan.Jabatan,
		"untuk_1":            untuk1,
		"untuk_dilaksanakan": untukDilaksanakan,
		"tanggal_st":         tglST,
	}

	return vars, nil
}

func (h *Handler) ExportSuratTugasPDF(c echo.Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("panic: %v", r))
		}
	}()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid record ID")
	}
	record, err := h.svc.GetRecordByID(c.Request().Context(), id)
	if err != nil || record == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Record not found")
	}

	vars, err := h.prepareSuratTugasVars(c.Request().Context(), record)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	payload := document.DocumentRequest{TemplateName: "Surat Tugas.docx", Variables: vars}
	pdfBytes, err := h.docGen.Generate(c.Request().Context(), payload)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	filename := fmt.Sprintf("Surat_Tugas_%s.pdf", record.SPDNumber)
	c.Response().Header().Set(echo.HeaderContentDisposition, fmt.Sprintf("attachment; filename=\"%s\"", filename))
	return c.Blob(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *Handler) ExportSuratTugasDocx(c echo.Context) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("panic: %v", r))
		}
	}()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid record ID")
	}
	record, err := h.svc.GetRecordByID(c.Request().Context(), id)
	if err != nil || record == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Record not found")
	}

	vars, err := h.prepareSuratTugasVars(c.Request().Context(), record)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	payload := document.DocumentRequest{TemplateName: "Surat Tugas.docx", Variables: vars}
	docxBytes, err := h.docGen.GenerateDocx(c.Request().Context(), payload)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	filename := fmt.Sprintf("Surat_Tugas_%s.docx", record.SPDNumber)
	c.Response().Header().Set(echo.HeaderContentDisposition, fmt.Sprintf("attachment; filename=\"%s\"", filename))
	return c.Blob(http.StatusOK, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", docxBytes)
}

func (h *Handler) PreviewSuratTugasDocx(c echo.Context) error {
	var req SuratTugasPreviewRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	dasar4 := req.Dasar4
	if strings.TrimSpace(dasar4) == "" {
		dasar4 = "__REMOVE_P__"
	}
	suratUndangan := req.SuratUndangan
	if strings.TrimSpace(suratUndangan) == "" {
		suratUndangan = "__REMOVE_P__"
	}

	vars := map[string]interface{}{
		"no_st":              req.NoST,
		"bulan_st":           req.BulanST,
		"tahun_st":           req.TahunST,
		"isi_menimbang":      req.IsiMenimbang,
		"dasar_4":            dasar4,
		"surat_undangan":     suratUndangan,
		"nama_pimpinan":      req.NamaPimpinan,
		"jabatan_pimpinan":   req.JabatanPimpinan,
		"untuk_1":            req.Untuk1,
		"untuk_dilaksanakan": req.UntukDilaksanakan,
		"tanggal_st":         req.TanggalST,
	}

	payload := document.DocumentRequest{TemplateName: "Surat Tugas.docx", Variables: vars}
	docxBytes, err := h.docGen.GenerateDocx(c.Request().Context(), payload)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	c.Response().Header().Set(echo.HeaderContentDisposition, "attachment; filename=\"Surat_Tugas_Preview.docx\"")
	return c.Blob(http.StatusOK, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", docxBytes)
}

func (h *Handler) PreviewSuratTugasPDF(c echo.Context) error {
	var req SuratTugasPreviewRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	dasar4 := req.Dasar4
	if strings.TrimSpace(dasar4) == "" {
		dasar4 = "__REMOVE_P__"
	}
	suratUndangan := req.SuratUndangan
	if strings.TrimSpace(suratUndangan) == "" {
		suratUndangan = "__REMOVE_P__"
	}

	vars := map[string]interface{}{
		"no_st":              req.NoST,
		"bulan_st":           req.BulanST,
		"tahun_st":           req.TahunST,
		"isi_menimbang":      req.IsiMenimbang,
		"dasar_4":            dasar4,
		"surat_undangan":     suratUndangan,
		"nama_pimpinan":      req.NamaPimpinan,
		"jabatan_pimpinan":   req.JabatanPimpinan,
		"untuk_1":            req.Untuk1,
		"untuk_dilaksanakan": req.UntukDilaksanakan,
		"tanggal_st":         req.TanggalST,
	}

	payload := document.DocumentRequest{TemplateName: "Surat Tugas.docx", Variables: vars}
	pdfBytes, err := h.docGen.Generate(c.Request().Context(), payload)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	c.Response().Header().Set(echo.HeaderContentDisposition, "inline; filename=\"Surat_Tugas_Preview.pdf\"")
	return c.Blob(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *Handler) exportDocument(c echo.Context, templateName, prefix string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("panic: %v", r))
		}
	}()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid record ID")
	}
	record, err := h.svc.GetRecordByID(c.Request().Context(), id)
	if err != nil || record == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Record not found")
	}

	seqIndex := 0
	if noSpdStr := c.QueryParam("no_spd"); noSpdStr != "" {
		fmt.Sscanf(noSpdStr, "%d", &seqIndex)
	}
	if seqIndex == 0 {
		seqIndex, _ = h.svc.GetFactualSequenceNumber(c.Request().Context(), record.ID, record.CreatedAt)
	}
	vars := h.mapTravelToDocument(record, seqIndex)
	switch prefix {
	case "Laporan":
		vars["tanggal_dikeluarkan"] = vars["tanggal_laporan"]
		vars["tgl_cetak"] = vars["tanggal_laporan"]
		vars["tanggal_no_surat"] = vars["tanggal_laporan"]
	case "Rincian":
		vars["tanggal_dikeluarkan"] = vars["tanggal_rincian"]
		vars["tgl_cetak"] = vars["tanggal_rincian"]
		vars["tanggal_no_surat"] = vars["tanggal_rincian"]
		vars["bulan"] = ""
		vars["tahun"] = ""
	case "SPD":
		if record.SuratTugasDate.IsZero() {
			vars["tanggal_dikeluarkan"] = "\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0"
		} else {
			vars["tanggal_dikeluarkan"] = utils.FormatIndonesianDate(record.SuratTugasDate)
		}
	}
	payload := document.DocumentRequest{TemplateName: templateName, Variables: vars}
	pdfBytes, err := h.docGen.Generate(c.Request().Context(), payload)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	filename := fmt.Sprintf("%s_%s_%s.pdf", prefix, record.Employee.Name, record.SPDNumber)
	c.Response().Header().Set(echo.HeaderContentDisposition, fmt.Sprintf("attachment; filename=\"%s\"", filename))
	return c.Blob(http.StatusOK, "application/pdf", pdfBytes)
}

func (h *Handler) exportDocumentDocx(c echo.Context, templateName string, prefix string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("panic: %v", r))
		}
	}()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid record ID")
	}
	record, err := h.svc.GetRecordByID(c.Request().Context(), id)
	if err != nil || record == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Record not found")
	}

	seqIndex := 0
	if noSpdStr := c.QueryParam("no_spd"); noSpdStr != "" {
		fmt.Sscanf(noSpdStr, "%d", &seqIndex)
	}
	if seqIndex == 0 {
		seqIndex, _ = h.svc.GetFactualSequenceNumber(c.Request().Context(), record.ID, record.CreatedAt)
	}
	vars := h.mapTravelToDocument(record, seqIndex)
	switch prefix {
	case "Laporan":
		vars["tanggal_dikeluarkan"] = vars["tanggal_laporan"]
		vars["tgl_cetak"] = vars["tanggal_laporan"]
		vars["tanggal_no_surat"] = vars["tanggal_laporan"]
	case "Rincian":
		vars["tanggal_dikeluarkan"] = vars["tanggal_rincian"]
		vars["tgl_cetak"] = vars["tanggal_rincian"]
		vars["tanggal_no_surat"] = vars["tanggal_rincian"]
		vars["bulan"] = ""
		vars["tahun"] = ""
	case "SPD":
		if record.SuratTugasDate.IsZero() {
			vars["tanggal_dikeluarkan"] = "\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0\u00A0"
		} else {
			vars["tanggal_dikeluarkan"] = utils.FormatIndonesianDate(record.SuratTugasDate)
		}
	}
	payload := document.DocumentRequest{TemplateName: templateName, Variables: vars}
	docxBytes, errD := h.docGen.GenerateDocx(c.Request().Context(), payload)
	if errD != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, errD.Error())
	}
	filename := fmt.Sprintf("%s_%s_%s.docx", prefix, record.Employee.Name, record.SPDNumber)
	c.Response().Header().Set(echo.HeaderContentDisposition, fmt.Sprintf("attachment; filename=\"%s\"", filename))
	return c.Blob(http.StatusOK, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", docxBytes)
}

func (h *Handler) UploadFile(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "No file provided")
	}

	// SECURITY: Validasi ekstensi yang diizinkan untuk mencegah Upload Vulnerability
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true,
		".pdf": true, ".docx": true, ".xlsx": true, ".xls": true, ".doc": true,
	}
	if !allowed[ext] {
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Invalid file extension: '%s' (Filename: %s)", ext, file.Filename))
	}

	src, errS := file.Open()
	if errS != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membuka file")
	}
	defer src.Close()
	filename := uuid.New().String() + "_" + filepath.Base(file.Filename)
	dst, errD := os.Create(filepath.Join("uploads", filename))
	if errD != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membuat file")
	}
	defer dst.Close()

	// BACKEND COMPRESSION: If it's an image, decode and re-encode it with high compression
	if ext == ".jpg" || ext == ".jpeg" || ext == ".png" {
		img, _, errImg := image.Decode(src)
		if errImg == nil {
			errEncode := jpeg.Encode(dst, img, &jpeg.Options{Quality: 60})
			if errEncode == nil {
				_ = dst.Close()
				if ext == ".png" {
					jpgFilename := strings.TrimSuffix(filename, filepath.Ext(filename)) + ".jpg"
					if renameErr := os.Rename(filepath.Join("uploads", filename), filepath.Join("uploads", jpgFilename)); renameErr == nil {
						filename = jpgFilename
					}
				}
				return c.JSON(http.StatusOK, map[string]string{"path": filename})
			}
			_, _ = dst.Seek(0, io.SeekStart)
			_ = dst.Truncate(0)
		}
		if seeker, ok := src.(io.Seeker); ok {
			_, _ = seeker.Seek(0, io.SeekStart)
		}
	}

	if _, errC := io.Copy(dst, src); errC != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal menyimpan file")
	}
	return c.JSON(http.StatusOK, map[string]string{"path": filename})
}

func (h *Handler) CreateRecord(c echo.Context) error {
	var r models.TravelRecord
	if err := c.Bind(&r); err != nil {
		fmt.Printf("Error binding record: %v\n", err)
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	// SECURITY: Sanitasi XSS dasar untuk input string
	r.Purpose = strings.ReplaceAll(strings.ReplaceAll(r.Purpose, "<", ""), ">", "")
	r.Stakeholder = strings.ReplaceAll(strings.ReplaceAll(r.Stakeholder, "<", ""), ">", "")
	r.Location = strings.ReplaceAll(strings.ReplaceAll(r.Location, "<", ""), ">", "")
	r.Province = strings.ReplaceAll(strings.ReplaceAll(r.Province, "<", ""), ">", "")
	for i := range r.Locations {
		r.Locations[i].Location = strings.ReplaceAll(strings.ReplaceAll(r.Locations[i].Location, "<", ""), ">", "")
		r.Locations[i].Province = strings.ReplaceAll(strings.ReplaceAll(r.Locations[i].Province, "<", ""), ">", "")
	}

	if creatorIDStr, ok := c.Get("user_id").(string /*nolint:errcheck*/); ok && creatorIDStr != "" {
		if cid, err := uuid.Parse(creatorIDStr); err == nil {
			r.CreatorID = cid
		}
	}

	empGroup := make(map[uuid.UUID]models.SuratTugasGroupInput)
	for i := range r.SuratTugasGroups {
		grp := r.SuratTugasGroups[i]
		grp.Label = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(grp.Label), "<", ""), ">", "")
		grp.SuratTugasNumber = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(grp.SuratTugasNumber), "<", ""), ">", "")
		grp.Purpose = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(grp.Purpose), "<", ""), ">", "")
		grp.Agenda = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(grp.Agenda), "<", ""), ">", "")
		grp.SuratTugasPath = strings.TrimSpace(grp.SuratTugasPath)
		for _, eid := range grp.EmployeeIDs {
			if eid != uuid.Nil {
				empGroup[eid] = grp
			}
		}
	}

	// Bulk path: all employees share the same SPD and are inserted atomically.
	// A failure for any one employee rolls back the entire batch.
	// Ensure the submitting staff (CreatorID) is placed first so they receive berkas #1.
	if len(r.EmployeeIDs) > 0 {
		orderedIDs := make([]uuid.UUID, 0, len(r.EmployeeIDs))
		seenIDs := make(map[uuid.UUID]bool, len(r.EmployeeIDs))
		if r.CreatorID != uuid.Nil {
			for _, eid := range r.EmployeeIDs {
				if eid == r.CreatorID && !seenIDs[eid] {
					seenIDs[eid] = true
					orderedIDs = append(orderedIDs, eid)
					break
				}
			}
		}
		for _, eid := range r.EmployeeIDs {
			if eid != uuid.Nil && !seenIDs[eid] {
				seenIDs[eid] = true
				orderedIDs = append(orderedIDs, eid)
			}
		}

		batch := make([]*models.TravelRecord, 0, len(orderedIDs))
		for _, eid := range orderedIDs {
			nr := r
			nr.ID = uuid.Nil
			nr.EmployeeID = eid
			if r.Report != nil {
				repCopy := *r.Report
				nr.Report = &repCopy
			}
			if len(r.SuratTugasGroups) > 0 {
				if grp, ok := empGroup[eid]; ok {
					nr.SuratTugasNumber = grp.SuratTugasNumber
					nr.SuratTugasPath = grp.SuratTugasPath
					if grp.SuratTugasDate != nil && !grp.SuratTugasDate.IsZero() {
						nr.SuratTugasDate = *grp.SuratTugasDate
					} else {
						nr.SuratTugasDate = time.Time{}
					}
					if grp.Purpose != "" {
						nr.Purpose = grp.Purpose
					}
					if grp.Agenda != "" {
						nr.Agenda = grp.Agenda
					}
				}
			}
			if strings.TrimSpace(nr.SuratTugasPath) != "" {
				if nr.Report == nil {
					nr.Report = &models.TravelReport{}
				}
				if !hasJSONObjectFile(nr.Report.SuratTugasFile) {
					nr.Report.SuratTugasFile = buildSuratTugasFileJSON(nr.SuratTugasPath)
					nr.Report.HasSuratTugasFile = true
				}
			}
			batch = append(batch, &nr)
		}
		if err := h.svc.CreateRecordsBulk(c.Request().Context(), batch); err != nil {
			fmt.Printf("Error creating bulk records: %v\n", err)
			return echo.NewHTTPError(classifyRecordServiceError(err), err.Error())
		}
		if h.notifier != nil && len(batch) > 0 {
			mentionedIDs := make([]uuid.UUID, 0, len(batch))
			for _, rec := range batch {
				mentionedIDs = append(mentionedIDs, rec.EmployeeID)
			}
			spd := batch[0].SPDNumber
			loc := batch[0].Location
			dateRange := fmt.Sprintf("%s s/d %s", batch[0].StartDate.Format("02 Jan 2006"), batch[0].EndDate.Format("02 Jan 2006"))
			notifType := "luar_kota_mention"
			notifTitle := "Penugasan Perjadin Luar Kota"
			tripLabel := "Perjadin Luar Kota"
			if strings.EqualFold(strings.TrimSpace(batch[0].Type), "luar_negeri") {
				notifType = "luar_negeri_mention"
				notifTitle = "Penugasan Perjadin Luar Negeri"
				tripLabel = "Perjadin Luar Negeri"
			}
			msg := fmt.Sprintf("Anda ditambahkan pada %s %s ke %s (%s).", tripLabel, spd, loc, dateRange)
			h.notifier.NotifyMentionedUsers(
				c.Request().Context(),
				mentionedIDs,
				r.CreatorID,
				"",
				notifType,
				notifTitle,
				msg,
				"/dashboard/laporan/"+spd,
			)
		}
		return c.JSON(http.StatusCreated, batch)
	}

	// Single employee path — apply matching ST group if provided.
	if r.EmployeeID == uuid.Nil {
		r.EmployeeID = r.CreatorID
	}
	if len(r.SuratTugasGroups) > 0 {
		grp, ok := empGroup[r.EmployeeID]
		if !ok {
			grp = r.SuratTugasGroups[0]
		}
		if strings.TrimSpace(r.SuratTugasNumber) == "" && strings.TrimSpace(grp.SuratTugasNumber) != "" {
			r.SuratTugasNumber = strings.TrimSpace(grp.SuratTugasNumber)
		}
		if r.SuratTugasDate.IsZero() && grp.SuratTugasDate != nil && !grp.SuratTugasDate.IsZero() {
			r.SuratTugasDate = *grp.SuratTugasDate
		}
		if strings.TrimSpace(r.SuratTugasPath) == "" && strings.TrimSpace(grp.SuratTugasPath) != "" {
			r.SuratTugasPath = strings.TrimSpace(grp.SuratTugasPath)
		}
		if strings.TrimSpace(r.Purpose) == "" && strings.TrimSpace(grp.Purpose) != "" {
			r.Purpose = strings.TrimSpace(grp.Purpose)
		}
		if strings.TrimSpace(r.Agenda) == "" && strings.TrimSpace(grp.Agenda) != "" {
			r.Agenda = strings.TrimSpace(grp.Agenda)
		}
	}
	if strings.TrimSpace(r.SuratTugasPath) != "" {
		if r.Report == nil {
			r.Report = &models.TravelReport{}
		}
		if !hasJSONObjectFile(r.Report.SuratTugasFile) {
			r.Report.SuratTugasFile = buildSuratTugasFileJSON(r.SuratTugasPath)
			r.Report.HasSuratTugasFile = true
		}
	}

	if err := h.svc.CreateRecord(c.Request().Context(), &r); err != nil {
		fmt.Printf("Error creating record: %v\n", err)
		return echo.NewHTTPError(classifyRecordServiceError(err), err.Error())
	}
	if h.notifier != nil && r.EmployeeID != r.CreatorID {
		dateRange := fmt.Sprintf("%s s/d %s", r.StartDate.Format("02 Jan 2006"), r.EndDate.Format("02 Jan 2006"))
		notifType := "luar_kota_mention"
		notifTitle := "Penugasan Perjadin Luar Kota"
		tripLabel := "Perjadin Luar Kota"
		if strings.EqualFold(strings.TrimSpace(r.Type), "luar_negeri") {
			notifType = "luar_negeri_mention"
			notifTitle = "Penugasan Perjadin Luar Negeri"
			tripLabel = "Perjadin Luar Negeri"
		}
		msg := fmt.Sprintf("Anda ditambahkan pada %s %s ke %s (%s).", tripLabel, r.SPDNumber, r.Location, dateRange)
		h.notifier.NotifyMentionedUsers(
			c.Request().Context(),
			[]uuid.UUID{r.EmployeeID},
			r.CreatorID,
			"",
			notifType,
			notifTitle,
			msg,
			"/dashboard/laporan/"+r.SPDNumber,
		)
	}
	return c.JSON(http.StatusCreated, r)
}

func classifyRecordServiceError(err error) int {
	if err == nil {
		return http.StatusOK
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "already assigned") || strings.Contains(msg, "sudah terdaftar") || strings.Contains(msg, "sudah digunakan") || strings.Contains(msg, "sudah berisi"):
		return http.StatusConflict
	case strings.Contains(msg, "saldo") || strings.Contains(msg, "sumber dana") || strings.Contains(msg, "jenis anggaran") ||
		strings.Contains(msg, "alokasi") || strings.Contains(msg, "nonaktif") || strings.Contains(msg, "format nomor") ||
		strings.Contains(msg, "tidak boleh 0") || strings.Contains(msg, "ganda") || strings.Contains(msg, "required") ||
		strings.Contains(msg, "end date") || strings.Contains(msg, "wajib"):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

func (h *Handler) GetRecords(c echo.Context) error {
	role := c.Get("role").(string)         //nolint:errcheck
	userIDStr := c.Get("user_id").(string) //nolint:errcheck

	filters := map[string]interface{}{}
	if status := c.QueryParam("status"); status != "" {
		filters["status"] = status
	}
	if spd := c.QueryParam("spd"); spd != "" {
		filters["spd"] = spd
	}
	if limit := c.QueryParam("limit"); limit != "" {
		filters["limit"] = limit
	}

	recs, err := h.svc.GetRecords(c.Request().Context(), filters)
	if err != nil {
		fmt.Printf("[ERROR] GetRecords service failed: %v\n", err)
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if role == "protokol" || role == "staf" || role == "pimpinan" {
		uid, err := uuid.Parse(userIDStr)
		if err != nil {
			fmt.Printf("[ERROR] Failed to parse userID from context: %v\n", err)
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid User ID")
		}

		// Optimization: If a specific SPD is requested, check if the user has access to it
		if spd := c.QueryParam("spd"); spd != "" {
			hasAccess := false
			for _, r := range recs {
				if r.EmployeeID == uid || r.CreatorID == uid {
					hasAccess = true
					break
				}
			}
			if !hasAccess {
				return c.JSON(http.StatusOK, []models.TravelRecord{})
			}
			// If has access to the SPD, they can see all records in it
			return c.JSON(http.StatusOK, recs)
		}

		// Otherwise, filter normally (e.g. for a global list)
		spds := make(map[string]bool)
		for _, r := range recs {
			if r.EmployeeID == uid || r.CreatorID == uid {
				spds[r.SPDNumber] = true
			}
		}

		res := make([]models.TravelRecord, 0)
		for _, r := range recs {
			if spds[r.SPDNumber] {
				res = append(res, r)
			}
		}
		return c.JSON(http.StatusOK, res)
	}

	return c.JSON(http.StatusOK, recs)
}

func (h *Handler) GetPaginatedRecords(c echo.Context) error {
	var params models.PaginatedParams
	if err := c.Bind(&params); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid pagination parameters")
	}

	role := c.Get("role").(string)         //nolint:errcheck
	userIDStr := c.Get("user_id").(string) //nolint:errcheck

	// If the user is a protokol (employee), they can only see their own records.
	// If the user is super_admin or kasubag, they can see all.
	if role == "protokol" || role == "staf" || role == "pimpinan" {
		uid, err := uuid.Parse(userIDStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "Invalid User ID")
		}
		params.UserID = &uid
	}

	res, err := h.svc.GetPaginatedRecords(c.Request().Context(), params)
	if err != nil {
		fmt.Printf("[ERROR] GetPaginatedRecords failed: %v\n", err)
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, res)
}

func (h *Handler) GetRecordByID(c echo.Context) error {
	id, errI := uuid.Parse(c.Param("id"))
	if errI != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}
	r, errR := h.svc.GetRecordByID(c.Request().Context(), id)
	if errR != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Data tidak ditemukan")
	}
	return c.JSON(http.StatusOK, r)
}

func (h *Handler) UpdateRecord(c echo.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "ID tidak valid")
	}

	// Read body once for debugging if needed, but Bind is preferred
	r, err := h.svc.GetRecordByID(c.Request().Context(), id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Data tidak ditemukan")
	}

	// SECURITY: IDOR Protection, verifikasi pemilik atau petugas yang ditugaskan
	userIDStr := c.Get("user_id").(string) //nolint:errcheck
	userRole := c.Get("role").(string)     //nolint:errcheck

	hasAccess := false
	switch {
	case userRole == "super_admin" || userRole == "tim_keuangan" || userRole == "kasubag":
		hasAccess = true
	case r.CreatorID.String() == userIDStr:
		hasAccess = true
	case r.EmployeeID.String() == userIDStr:
		hasAccess = true
	case userRole == "protokol" || userRole == "staf" || userRole == "pimpinan":
		// Staff/Protokol/Pimpinan can edit records of other employees IF they are in the same SPD group
		allRecords, err := h.svc.GetRecords(c.Request().Context(), map[string]interface{}{"spd": r.SPDNumber})
		if err == nil {
			for _, rec := range allRecords {
				if rec.SPDNumber == r.SPDNumber && rec.EmployeeID.String() == userIDStr {
					hasAccess = true
					break
				}
			}
		}
	}

	if !hasAccess {
		return echo.NewHTTPError(http.StatusForbidden, "Anda tidak memiliki akses untuk mengubah data ini")
	}

	// 1. Baca raw JSON ke map untuk memastikan kita tidak kehilangan nested fields seperti json.RawMessage
	bodyBytes, errB := io.ReadAll(c.Request().Body)
	if errB != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal membaca body")
	}

	rawFields := map[string]json.RawMessage{}
	_ = json.Unmarshal(bodyBytes, &rawFields)

	// Normalize empty string / zero-UUID financeSourceId before Echo Bind so uuid parsing doesn't 400.
	bindBytes := bodyBytes
	if rawFS, ok := rawFields["financeSourceId"]; ok {
		trimmedFS := strings.Trim(strings.TrimSpace(string(rawFS)), `"`)
		if trimmedFS == "" || trimmedFS == uuid.Nil.String() || string(bytes.TrimSpace(rawFS)) == "null" {
			rawFields["financeSourceId"] = json.RawMessage("null")
			if normalized, errM := json.Marshal(rawFields); errM == nil {
				bindBytes = normalized
			}
			r.FinanceSourceID = nil
		}
	}
	c.Request().Body = io.NopCloser(bytes.NewBuffer(bindBytes))

	origStatus := r.Status
	origPaymentStatus := r.PaymentStatus
	origBudgetSource := r.BudgetSource
	origFinanceSourceID := r.FinanceSourceID

	var partialMap struct {
		ReportData struct {
			TanggalMerah json.RawMessage `json:"tanggalMerah"`
		} `json:"reportData"`
	}
	var explicitTanggalMerah []byte
	var hasExplicitTanggalMerah bool

	if errUm := json.Unmarshal(bodyBytes, &partialMap); errUm == nil {
		if partialMap.ReportData.TanggalMerah != nil {
			hasExplicitTanggalMerah = true
			if string(partialMap.ReportData.TanggalMerah) == "null" {
				explicitTanggalMerah = []byte("[]")
			} else {
				explicitTanggalMerah = partialMap.ReportData.TanggalMerah
			}
		}
	}

	// 2. Lakukan Bind bawaan
	if err := c.Bind(r); err != nil {
		fmt.Printf("UpdateRecord Bind Error: %v\n", err)
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Gagal memproses data: %v", err))
	}

	if r.FinanceSourceID != nil && *r.FinanceSourceID == uuid.Nil {
		r.FinanceSourceID = nil
	}
	_, hasReportField := rawFields["reportData"]
	r.SyncReport = hasReportField && string(bytes.TrimSpace(rawFields["reportData"])) != "null"
	if rawSync, hasSyncField := rawFields["syncReport"]; hasSyncField {
		var syncFlag bool
		if errSync := json.Unmarshal(rawSync, &syncFlag); errSync == nil {
			r.SyncReport = syncFlag
		}
	}
	if rawDate, hasDateField := rawFields["suratTugasDate"]; hasDateField {
		trimmedDate := strings.TrimSpace(string(rawDate))
		if trimmedDate == "null" || trimmedDate == `""` {
			r.SuratTugasDate = time.Time{}
		}
	}
	_, hasBudgetField := rawFields["budgetSource"]
	_, hasFinanceField := rawFields["financeSourceId"]
	r.BudgetTouched = hasBudgetField || hasFinanceField

	if _, hasLocs := rawFields["locations"]; !hasLocs && len(r.Locations) == 1 {
		if rawFields["startDate"] != nil {
			r.Locations[0].StartDate = r.StartDate
		}
		if rawFields["endDate"] != nil {
			r.Locations[0].EndDate = r.EndDate
		}
	}

	// Authorization & Paid record protection
	isVerifier := userRole == "super_admin" || userRole == "tim_keuangan"
	if !isVerifier {
		if (r.Status == "Approved" || r.Status == "Rejected") && r.Status != origStatus {
			return echo.NewHTTPError(http.StatusForbidden, "Hanya tim keuangan atau admin yang dapat memverifikasi atau menolak pengajuan")
		}
		r.PaymentStatus = origPaymentStatus
		r.BudgetSource = origBudgetSource
		r.FinanceSourceID = origFinanceSourceID
		r.BudgetTouched = false
		if origStatus == "Approved" || origPaymentStatus == "Paid" {
			r.Status = origStatus
		}
	}
	if origPaymentStatus == "Paid" && r.Status == "Rejected" {
		return echo.NewHTTPError(http.StatusBadRequest, "Perjalanan yang dananya sudah dicairkan tidak dapat ditolak")
	}

	// 3. Kembalikan secara paksa nilai TanggalMerah jika Frontend mengirimnya
	if hasExplicitTanggalMerah && r.Report != nil {
		r.Report.TanggalMerah = explicitTanggalMerah
	}

	// SECURITY: Sanitasi XSS
	r.Purpose = strings.ReplaceAll(strings.ReplaceAll(r.Purpose, "<", ""), ">", "")
	r.Stakeholder = strings.ReplaceAll(strings.ReplaceAll(r.Stakeholder, "<", ""), ">", "")
	r.Location = strings.ReplaceAll(strings.ReplaceAll(r.Location, "<", ""), ">", "")

	r.ID = id // Ensure ID stays correct

	if err := h.svc.UpdateRecord(c.Request().Context(), r); err != nil {
		fmt.Printf("UpdateRecord Service Error: %v\n", err)
		code := classifyRecordServiceError(err)
		if code == http.StatusInternalServerError {
			return echo.NewHTTPError(code, fmt.Sprintf("Gagal menyimpan ke database: %v", err))
		}
		return echo.NewHTTPError(code, err.Error())
	}

	// PERFORMANCE: Jangan serialize dan kirim ulang payload base64 yang masif (hingga belasan MB)
	r.Report = nil
	r.Cost = nil

	return c.JSON(http.StatusOK, r)
}

func (h *Handler) DeleteRecord(c echo.Context) error {
	id, errI := uuid.Parse(c.Param("id"))
	if errI != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	// SECURITY: IDOR Protection
	r, err := h.svc.GetRecordByID(c.Request().Context(), id)
	if err != nil || r == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Data tidak ditemukan")
	}
	userIDStr := c.Get("user_id").(string) //nolint:errcheck
	userRole := c.Get("role").(string)     //nolint:errcheck
	if r.PaymentStatus == "Paid" && userRole != "super_admin" {
		return echo.NewHTTPError(http.StatusBadRequest, "Data perjalanan yang dananya sudah dicairkan tidak dapat dihapus")
	}
	canDelete := userRole == "super_admin" || userRole == "tim_keuangan" || userRole == "kasubag" || r.CreatorID.String() == userIDStr
	if !canDelete && isPimpinanTravelRecord(r) {
		// Izinkan pendamping/staf yang tergabung dalam SPD yang sama menghapus biaya Pimpinan jika Pimpinan batal berangkat (selama belum disetujui/cair)
		for _, member := range h.getGroupRecordsSorted(r.SPDNumber) {
			if member.EmployeeID.String() == userIDStr || member.CreatorID.String() == userIDStr {
				canDelete = true
				break
			}
		}
	}
	if !canDelete {
		return echo.NewHTTPError(http.StatusForbidden, "Anda tidak memiliki izin menghapus data ini")
	}
	if (r.Status == "Approved" || r.PaymentStatus == "Paid") && userRole != "super_admin" && userRole != "tim_keuangan" {
		return echo.NewHTTPError(http.StatusForbidden, "Biaya yang sudah disetujui atau dicairkan hanya dapat dihapus oleh admin atau tim keuangan")
	}

	if err := h.svc.DeleteRecord(c.Request().Context(), id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("Gagal menghapus data: %v", err))
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) DeleteRecordsBySpd(c echo.Context) error {
	userRole, _ := c.Get("role").(string)
	userIDStr, _ := c.Get("user_id").(string)
	spd := c.Param("spd")

	isFinance := userRole == "super_admin" || userRole == "tim_keuangan" || userRole == "kasubag"
	if !isFinance {
		recs, err := h.svc.GetRecords(c.Request().Context(), map[string]interface{}{"spd": spd})
		if err != nil || len(recs) == 0 {
			return echo.NewHTTPError(http.StatusForbidden, "Anda tidak memiliki izin menghapus SPD ini")
		}
		isCreator := false
		for _, rec := range recs {
			if rec.CreatorID.String() == userIDStr {
				isCreator = true
			}
			if rec.Status == "Approved" || rec.PaymentStatus == "Paid" {
				return echo.NewHTTPError(http.StatusForbidden, "SPD yang sudah disetujui atau dicairkan tidak dapat dihapus oleh pembuat")
			}
		}
		if !isCreator {
			return echo.NewHTTPError(http.StatusForbidden, "Hanya admin, tim keuangan, atau pembuat pengajuan yang dapat menghapus SPD ini")
		}
	} else if userRole != "super_admin" {
		recs, err := h.svc.GetRecords(c.Request().Context(), map[string]interface{}{"spd": spd})
		if err == nil {
			for _, rec := range recs {
				if rec.PaymentStatus == "Paid" {
					return echo.NewHTTPError(http.StatusBadRequest, "SPD yang dananya sudah dicairkan hanya dapat dihapus oleh Super Admin")
				}
			}
		}
	}

	if err := h.svc.DeleteRecordsBySpd(c.Request().Context(), spd); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, fmt.Sprintf("Gagal menghapus SPD: %v", err))
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "deleted"})
}

func (h *Handler) GetDashboardSummary(c echo.Context) error {
	role := c.Get("role").(string)         //nolint:errcheck
	userIDStr := c.Get("user_id").(string) //nolint:errcheck

	summary, err := h.svc.GetDashboardSummary(c.Request().Context(), role, userIDStr)
	if err != nil {
		fmt.Printf("GetDashboardSummary Error: %v\n", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal mengambil data dashboard")
	}
	return c.JSON(http.StatusOK, summary)
}
