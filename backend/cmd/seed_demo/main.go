package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/config"
	"github.com/kemnaker/perjadin-backend/internal/domain/dalkot"
	"github.com/kemnaker/perjadin-backend/internal/domain/financereport"
	"github.com/kemnaker/perjadin-backend/internal/domain/fundsource"
	"github.com/kemnaker/perjadin-backend/internal/domain/record"
	"github.com/kemnaker/perjadin-backend/internal/models"
	_ "github.com/lib/pq"
)

type demoFile struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Data      string `json:"data"`
	Timestamp string `json:"timestamp"`
}

func makeSamplePNGDataURI(r, g, b uint8) string {
	img := image.NewRGBA(image.Rect(0, 0, 320, 200))
	bg := color.RGBA{R: 248, G: 250, B: 252, A: 255}
	accent := color.RGBA{R: r, G: g, B: b, A: 255}
	line := color.RGBA{R: 203, G: 213, B: 225, A: 255}

	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			switch {
			case y < 44:
				img.Set(x, y, accent)
			case y >= 68 && y <= 76 && x >= 24 && x <= 220:
				img.Set(x, y, line)
			case y >= 92 && y <= 100 && x >= 24 && x <= 280:
				img.Set(x, y, line)
			case y >= 116 && y <= 124 && x >= 24 && x <= 250:
				img.Set(x, y, line)
			case y >= 146 && y <= 170 && x >= 24 && x <= 140:
				img.Set(x, y, accent)
			default:
				img.Set(x, y, bg)
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func marshalRaw(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage("{}")
	}
	return json.RawMessage(b)
}

func mustDate(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("Gagal seeding data demo: %v", err)
	}
}

func run() error {
	ctx := context.Background()
	cfg := config.LoadConfig()

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.Port,
		cfg.Database.SSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}

	log.Println("Terhubung ke database. Membersihkan data perjadin & dalkot lama...")
	clearTables := []string{
		"travel_finance_report_meta",
		"finance_usages",
		"telegram_reminder_log",
		"telegram_report_sessions",
		"telegram_input_sessions",
		"notifications",
		"travel_reports",
		"travel_costs",
		"travel_locations",
		"travel_records",
		"dalkot_record_officers",
		"dalkot_records",
		"dalkot_assignments",
		"dalkot_documents",
		"dalkot",
	}
	for _, tbl := range clearTables {
		if _, err := db.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s", tbl)); err != nil {
			log.Printf("Catatan skip clear %s: %v", tbl, err)
		}
	}
	_, _ = db.ExecContext(ctx, "ALTER SEQUENCE IF EXISTS spd_number_seq RESTART WITH 1")

	// 1. Ambil akun admin & staf/protokol yang ada di DB
	adminID, err := findAdminUser(ctx, db)
	if err != nil {
		return err
	}

	dalkotRepo := dalkot.NewRepository(db)
	dalkotSvc := dalkot.NewService(dalkotRepo)
	staffUsers, err := dalkotRepo.GetUsers(ctx)
	if err != nil {
		return fmt.Errorf("ambil user staf/protokol: %w", err)
	}
	if len(staffUsers) == 0 {
		return fmt.Errorf("tidak ada user staf/protokol aktif di database")
	}

	// Prioritaskan pendampingsekjen sebagai user utama agar akun demo Staf langsung melihat data lengkap
	staffUsers = prioritizePrimaryDemoStaff(staffUsers)
	pickStaff := func(idx int) dalkot.UserOption {
		return staffUsers[idx%len(staffUsers)]
	}

	// 2. Pastikan Sumber Dana 2026 (DIPA) dengan alokasi GUP & LS tersedia
	financeSourceID, err := ensureFinanceSource(ctx, db, 2026)
	if err != nil {
		return fmt.Errorf("siapkan sumber dana 2026: %w", err)
	}

	// 3. Ambil daftar Pimpinan dari master Dalkot/DB
	masterData, err := dalkotSvc.GetMaster(ctx)
	if err != nil {
		return fmt.Errorf("ambil master dalkot: %w", err)
	}
	pickOfficial := func(idx int) string {
		if len(masterData.Officials) == 0 {
			return "Cris Kuntadi (Sekretaris Jenderal)"
		}
		return masterData.Officials[idx%len(masterData.Officials)].Value
	}

	// 4. Seed 10 Data Perjalanan Dinas Luar Kota (Perjadin) + Meta SPM/DRPP
	recordRepo := record.NewRepository(db)
	frRepo := financereport.NewRepository(db)
	if err := frRepo.EnsureTable(ctx); err != nil {
		return fmt.Errorf("ensure finance report meta table: %w", err)
	}
	if err := seedPerjadinDemo(ctx, recordRepo, frRepo, adminID, financeSourceID, pickStaff, pickOfficial); err != nil {
		return fmt.Errorf("seed perjadin: %w", err)
	}

	if err := recordRepo.SyncSpdSequence(ctx); err != nil {
		log.Printf("Warning SyncSpdSequence: %v", err)
	}
	if _, err := recordRepo.RecalculateSequenceNumbers(ctx); err != nil {
		log.Printf("Warning RecalculateSequenceNumbers: %v", err)
	}

	// 5. Seed 10 Data Perjalanan Dalam Kota (Dalkot)
	if err := seedDalkotDemo(ctx, dalkotSvc, pickStaff, pickOfficial); err != nil {
		return fmt.Errorf("seed dalkot: %w", err)
	}

	log.Println("SUKSES: 10 data dummy Perjadin Luar Kota & 10 data dummy Dalkot berhasil dibuat!")
	return nil
}

func findAdminUser(ctx context.Context, db *sql.DB) (uuid.UUID, error) {
	var id uuid.UUID
	err := db.QueryRowContext(
		ctx,
		`SELECT id FROM users WHERE role IN ('super_admin', 'tim_keuangan', 'kasubag') ORDER BY CASE role WHEN 'super_admin' THEN 1 WHEN 'tim_keuangan' THEN 2 ELSE 3 END LIMIT 1`,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("cari user admin: %w", err)
	}
	return id, nil
}

func prioritizePrimaryDemoStaff(users []dalkot.UserOption) []dalkot.UserOption {
	var primary []dalkot.UserOption
	var others []dalkot.UserOption
	for _, u := range users {
		emailLower := strings.ToLower(u.Email)
		if emailLower == "pendampingsekjen" || strings.Contains(emailLower, "pendamping.criskuntadi") {
			primary = append(primary, u)
		} else {
			others = append(others, u)
		}
	}
	return append(primary, others...)
}

func ensureFinanceSource(ctx context.Context, db *sql.DB, year int) (uuid.UUID, error) {
	fsRepo := fundsource.NewRepository(db)
	fsSvc := fundsource.NewService(fsRepo)

	dash, err := fsSvc.GetDashboard(ctx, year)
	if err == nil {
		for _, src := range dash.Sources {
			if src.IsActive && src.AllocatedGUP >= 25_000_000 && src.AllocatedLS >= 10_000_000 {
				log.Printf("Menggunakan Sumber Dana aktif: %s - %s (GUP: Rp%d, LS: Rp%d)", src.Code, src.Name, src.AllocatedGUP, src.AllocatedLS)
				return src.ID, nil
			}
		}
		if len(dash.Sources) > 0 && dash.Sources[0].IsActive {
			src := dash.Sources[0]
			if src.AllocatedGUP < 30_000_000 && src.Available >= 30_000_000 {
				_, _ = fsSvc.CreateAllocation(ctx, fundsource.SaveAllocationRequest{
					FinanceSourceID: src.ID,
					AllocationType:  "GUP",
					Amount:          30_000_000,
					Notes:           "Alokasi GUP Demo",
				})
			}
			if src.AllocatedLS < 15_000_000 && src.Available >= 15_000_000 {
				_, _ = fsSvc.CreateAllocation(ctx, fundsource.SaveAllocationRequest{
					FinanceSourceID: src.ID,
					AllocationType:  "LS",
					Amount:          15_000_000,
					Notes:           "Alokasi LS Demo",
				})
			}
			return src.ID, nil
		}
	}

	created, err := fsSvc.CreateSource(ctx, fundsource.SaveSourceRequest{
		Year:     year,
		Code:     "DIPA-01",
		Name:     "DIPA Sekretariat Jenderal Kemnaker RI",
		Amount:   100_000_000,
		Notes:    "Sumber dana operasional perjalanan dinas tahun 2026",
		IsActive: true,
	})
	if err != nil {
		return uuid.Nil, err
	}
	if _, err := fsSvc.CreateAllocation(ctx, fundsource.SaveAllocationRequest{
		FinanceSourceID: created.ID,
		AllocationType:  "GUP",
		Amount:          50_000_000,
		Notes:           "Alokasi awal GUP",
	}); err != nil {
		return uuid.Nil, err
	}
	if _, err := fsSvc.CreateAllocation(ctx, fundsource.SaveAllocationRequest{
		FinanceSourceID: created.ID,
		AllocationType:  "LS",
		Amount:          25_000_000,
		Notes:           "Alokasi awal LS",
	}); err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

type perjadinSpec struct {
	spd          string
	stNumber     string
	stDate       string
	startDate    string
	endDate      string
	city         string
	province     string
	purpose      string
	agenda       string
	officialIdx  int
	staffIdx     int
	status       string // Draft, Submitted, Approved
	reportStatus string // Pending, Completed
	payStatus    string // Pending, Paid
	budgetSource string // "", GUP, LS
	withReport   bool
	withCosts    bool
	ticketGo     float64
	ticketBack   float64
	hotelDays    int
	hotelRate    float64
	dailyDays    int
	dailyRate    float64
	transportAmt float64
	localTrans   float64
	reportText   string
	spmNumber    string
	spmDate      string
	drppNumber   string
	carrier      string
	hotelName    string
	ticketGoNo   string
	ticketBackNo string
}

func seedPerjadinDemo(
	ctx context.Context,
	repo record.Repository,
	frRepo *financereport.Repository,
	adminID uuid.UUID,
	financeSourceID uuid.UUID,
	pickStaff func(int) dalkot.UserOption,
	pickOfficial func(int) string,
) error {
	docImg := makeSamplePNGDataURI(29, 78, 216)
	receiptImg := makeSamplePNGDataURI(5, 150, 105)
	photoImg := makeSamplePNGDataURI(3, 105, 161)

	specs := []perjadinSpec{
		// 1. Pengajuan Baru / Draft (Akan Datang)
		{
			spd:          "ID-SPJ-001",
			stNumber:     "ST/101/SETJEN/XII/2026",
			stDate:       "2026-12-01",
			startDate:    "2026-12-08",
			endDate:      "2026-12-10",
			city:         "Semarang",
			province:     "Jawa Tengah",
			purpose:      "Rapat Koordinasi Penguatan Balai Pelatihan Vokasi dan Produktivitas",
			agenda:       "Pendampingan kunjungan kerja Sekjen ke BPVP Semarang & dialog industri manufaktur",
			officialIdx:  0,
			staffIdx:     0,
			status:       "Draft",
			reportStatus: "Pending",
			payStatus:    "Pending",
			dailyDays:    3,
			dailyRate:    370000,
		},
		// 2. Pengajuan Baru / Butuh Verifikasi (Akan Datang, belum isi laporan)
		{
			spd:          "ID-SPJ-002",
			stNumber:     "ST/102/SETJEN/XII/2026",
			stDate:       "2026-12-01",
			startDate:    "2026-12-04",
			endDate:      "2026-12-06",
			city:         "Bandung",
			province:     "Jawa Barat",
			purpose:      "Monitoring Program Pemagangan Nasional dan Penyerapan Tenaga Kerja",
			agenda:       "Koordinasi bersama Dinas Tenaga Kerja Provinsi Jawa Barat & asosiasi pengusaha",
			officialIdx:  1,
			staffIdx:     1,
			status:       "Submitted",
			reportStatus: "Pending",
			payStatus:    "Pending",
			dailyDays:    3,
			dailyRate:    430000,
		},
		// 3. Sedang Berjalan Hari Ini (1 Des 2026) — Belum Isi Laporan
		{
			spd:          "ID-SPJ-003",
			stNumber:     "ST/099/SETJEN/XI/2026",
			stDate:       "2026-11-28",
			startDate:    "2026-11-30",
			endDate:      "2026-12-02",
			city:         "Surabaya",
			province:     "Jawa Timur",
			purpose:      "Evaluasi Hubungan Industrial dan Kepatuhan Norma K3 Kawasan Industri",
			agenda:       "Kunjungan lapangan kawasan SIER Surabaya & forum tripartit daerah",
			officialIdx:  0,
			staffIdx:     0,
			status:       "Submitted",
			reportStatus: "Pending",
			payStatus:    "Pending",
			dailyDays:    3,
			dailyRate:    410000,
		},
		// 4. Perjalanan Sudah Selesai, Laporan Belum Lengkap (Cocok Demo Tombol "Ingatkan Staf")
		{
			spd:          "ID-SPJ-004",
			stNumber:     "ST/096/SETJEN/XI/2026",
			stDate:       "2026-11-21",
			startDate:    "2026-11-24",
			endDate:      "2026-11-26",
			city:         "Yogyakarta",
			province:     "DI Yogyakarta",
			purpose:      "Bimbingan Teknis Tata Kelola Layanan Digital Ketenagakerjaan",
			agenda:       "Pendampingan narasumber & rapat evaluasi integrasi SIAPkerja daerah",
			officialIdx:  2,
			staffIdx:     0,
			status:       "Submitted",
			reportStatus: "Pending",
			payStatus:    "Pending",
			dailyDays:    3,
			dailyRate:    420000,
		},
		// 5. Sudah Isi Laporan Lengkap & Rincian Biaya — Menunggu Verifikasi Keuangan (Siap Demo Approve!)
		{
			spd:          "ID-SPJ-005",
			stNumber:     "ST/092/SETJEN/XI/2026",
			stDate:       "2026-11-18",
			startDate:    "2026-11-20",
			endDate:      "2026-11-22",
			city:         "Denpasar",
			province:     "Bali",
			purpose:      "Forum Kerja Sama Penempatan dan Pelindungan Pekerja Migran Indonesia",
			agenda:       "Pendampingan Sekjen pada dialog bilateral ketenagakerjaan sektor pariwisata & hospitality",
			officialIdx:  0,
			staffIdx:     0,
			status:       "Submitted",
			reportStatus: "Completed",
			payStatus:    "Pending",
			withReport:   true,
			withCosts:    true,
			ticketGo:     1480000,
			ticketBack:   1520000,
			hotelDays:    2,
			hotelRate:    950000,
			dailyDays:    3,
			dailyRate:    480000,
			transportAmt: 420000,
			localTrans:   180000,
			carrier:      "Garuda Indonesia",
			hotelName:    "Grand Hyatt Bali",
			ticketGoNo:   "GA-404/20NOV26",
			ticketBackNo: "GA-409/22NOV26",
			reportText:   "Kegiatan Forum Kerja Sama Penempatan dan Pelindungan PMI di Denpasar berjalan lancar selama 3 hari (20-22 November 2026). Sekretaris Jenderal memimpin sesi pleno bersama BP3MI Bali, pemerintah daerah, dan perwakilan LPK pariwisata. Dihasilkan 3 kesepakatan operasional percepatan sertifikasi kompetensi serta integrasi data pelindungan PMI. Seluruh dokumentasi kegiatan, SPPD bertanda tangan, dan bukti biaya perjalanan telah dilampirkan lengkap.",
		},
		// 6. Sudah Isi Laporan Lengkap & Rincian Biaya — Menunggu Verifikasi Keuangan (2)
		{
			spd:          "ID-SPJ-006",
			stNumber:     "ST/089/SETJEN/XI/2026",
			stDate:       "2026-11-14",
			startDate:    "2026-11-17",
			endDate:      "2026-11-19",
			city:         "Medan",
			province:     "Sumatera Utara",
			purpose:      "Rapat Teknis Percepatan Sertifikasi Kompetensi dan Pelatihan Kerja",
			agenda:       "Kunjungan kerja ke BBPVP Medan dan koordinasi dengan Disnaker Provinsi Sumatera Utara",
			officialIdx:  3,
			staffIdx:     2,
			status:       "Submitted",
			reportStatus: "Completed",
			payStatus:    "Pending",
			withReport:   true,
			withCosts:    true,
			ticketGo:     1560000,
			ticketBack:   1610000,
			hotelDays:    2,
			hotelRate:    860000,
			dailyDays:    3,
			dailyRate:    370000,
			transportAmt: 380000,
			localTrans:   150000,
			carrier:      "Citilink",
			hotelName:    "JW Marriott Hotel Medan",
			ticketGoNo:   "QG-914/17NOV26",
			ticketBackNo: "QG-915/19NOV26",
			reportText:   "Pelaksanaan rapat teknis percepatan sertifikasi kompetensi di BBPVP Medan terlaksana sesuai jadwal. Tim melakukan peninjauan fasilitas workshop otomotif dan manufaktur serta menyusun tindak lanjut target pelatihan triwulan IV 2026. Laporan pelaksanaan beserta SPPD dan seluruh bukti pertanggungjawaban biaya telah diunggah lengkap.",
		},
		// 7. Sudah Diverifikasi Keuangan (Approved - GUP), Menunggu Pembayaran (Pending)
		{
			spd:          "ID-SPJ-007",
			stNumber:     "ST/084/SETJEN/XI/2026",
			stDate:       "2026-11-09",
			startDate:    "2026-11-11",
			endDate:      "2026-11-13",
			city:         "Makassar",
			province:     "Sulawesi Selatan",
			purpose:      "Koordinasi Pengembangan Ekosistem Ketenagakerjaan Wilayah Indonesia Timur",
			agenda:       "Pendampingan Staf Khusus Menteri dalam rapat koordinasi regional ketenagakerjaan",
			officialIdx:  4,
			staffIdx:     1,
			status:       "Approved",
			reportStatus: "Completed",
			payStatus:    "Pending",
			budgetSource: "GUP",
			withReport:   true,
			withCosts:    true,
			ticketGo:     1720000,
			ticketBack:   1690000,
			hotelDays:    2,
			hotelRate:    890000,
			dailyDays:    3,
			dailyRate:    430000,
			transportAmt: 370000,
			localTrans:   0,
			spmNumber:    "00118/SPM/XI/2026",
			spmDate:      "2026-11-18",
			drppNumber:   "DRPP-018/SETJEN/XI/2026",
			carrier:      "Garuda Indonesia",
			hotelName:    "Claro Hotel Makassar",
			ticketGoNo:   "GA-604/11NOV26",
			ticketBackNo: "GA-609/13NOV26",
			reportText:   "Rapat koordinasi pengembangan ekosistem ketenagakerjaan wilayah timur di Makassar dihadiri perwakilan 6 provinsi. Fokus pembahasan meliputi sinkronisasi data pasar kerja, perluasan kesempatan kerja, dan kesiapan balai pelatihan daerah. Berkas laporan dan rincian biaya telah diverifikasi Tim Keuangan dengan sumber anggaran GUP.",
		},
		// 8. Proses Selesai 100% (Approved & Paid - GUP)
		{
			spd:          "ID-SPJ-008",
			stNumber:     "ST/079/SETJEN/XI/2026",
			stDate:       "2026-11-01",
			startDate:    "2026-11-03",
			endDate:      "2026-11-05",
			city:         "Balikpapan",
			province:     "Kalimantan Timur",
			purpose:      "Kunjungan Kerja Persiapan Infrastruktur Layanan Ketenagakerjaan Penyangga IKN",
			agenda:       "Pendampingan Sekjen pada rapat lintas kementerian & peninjauan fasilitas vokasi Kalimantan Timur",
			officialIdx:  0,
			staffIdx:     0,
			status:       "Approved",
			reportStatus: "Completed",
			payStatus:    "Paid",
			budgetSource: "GUP",
			withReport:   true,
			withCosts:    true,
			ticketGo:     1850000,
			ticketBack:   1820000,
			hotelDays:    2,
			hotelRate:    980000,
			dailyDays:    3,
			dailyRate:    430000,
			transportAmt: 500000,
			localTrans:   0,
			spmNumber:    "00112/SPM/XI/2026",
			spmDate:      "2026-11-10",
			drppNumber:   "DRPP-015/SETJEN/XI/2026",
			carrier:      "Garuda Indonesia",
			hotelName:    "Novotel Balikpapan",
			ticketGoNo:   "GA-562/03NOV26",
			ticketBackNo: "GA-567/05NOV26",
			reportText:   "Kunjungan kerja persiapan layanan ketenagakerjaan penyangga IKN di Balikpapan berlangsung sukses. Sekretaris Jenderal meninjau kesiapan pusat pelatihan vokasi serta memimpin rapat koordinasi pemetaan kebutuhan tenaga kerja konstruksi dan digital. Seluruh proses pertanggungjawaban dan pembayaran GUP telah selesai.",
		},
		// 9. Proses Selesai 100% (Approved & Paid - LS)
		{
			spd:          "ID-SPJ-009",
			stNumber:     "ST/071/SETJEN/X/2026",
			stDate:       "2026-10-19",
			startDate:    "2026-10-22",
			endDate:      "2026-10-24",
			city:         "Batam",
			province:     "Kepulauan Riau",
			purpose:      "Dialog Nasional Produktivitas Industri Manufaktur dan Kawasan Ekonomi Khusus",
			agenda:       "Pendampingan Staf Ahli dalam kunjungan perusahaan padat karya & forum serikat pekerja Batam",
			officialIdx:  6,
			staffIdx:     3,
			status:       "Approved",
			reportStatus: "Completed",
			payStatus:    "Paid",
			budgetSource: "LS",
			withReport:   true,
			withCosts:    true,
			ticketGo:     1640000,
			ticketBack:   1620000,
			hotelDays:    2,
			hotelRate:    920000,
			dailyDays:    3,
			dailyRate:    370000,
			transportAmt: 540000,
			localTrans:   0,
			spmNumber:    "00097/SPM/X/2026",
			spmDate:      "2026-10-29",
			drppNumber:   "DRPP-011/SETJEN/X/2026",
			carrier:      "Batik Air",
			hotelName:    "Radisson Golf & Convention Center Batam",
			ticketGoNo:   "ID-6862/22OKT26",
			ticketBackNo: "ID-6863/24OKT26",
			reportText:   "Dialog nasional produktivitas di Batam mempertemukan perwakilan manajemen kawasan industri, serikat pekerja, dan pemerintah daerah. Dihasilkan rekomendasi peningkatan program upskilling tenaga kerja lokal sektor elektronik dan galangan kapal. Proses verifikasi dan pencairan dana LS telah tuntas.",
		},
		// 10. Proses Selesai 100% (Approved & Paid - GUP)
		{
			spd:          "ID-SPJ-010",
			stNumber:     "ST/065/SETJEN/X/2026",
			stDate:       "2026-10-09",
			startDate:    "2026-10-12",
			endDate:      "2026-10-14",
			city:         "Palembang",
			province:     "Sumatera Selatan",
			purpose:      "Supervisi Pelaksanaan Program Perluasan Kesempatan Kerja dan Padat Karya",
			agenda:       "Monitoring lokasi penerima manfaat program tenaga kerja mandiri di Sumatera Selatan",
			officialIdx:  7,
			staffIdx:     4,
			status:       "Approved",
			reportStatus: "Completed",
			payStatus:    "Paid",
			budgetSource: "GUP",
			withReport:   true,
			withCosts:    true,
			ticketGo:     1280000,
			ticketBack:   1310000,
			hotelDays:    2,
			hotelRate:    840000,
			dailyDays:    3,
			dailyRate:    380000,
			transportAmt: 570000,
			localTrans:   0,
			spmNumber:    "00089/SPM/X/2026",
			spmDate:      "2026-10-19",
			drppNumber:   "DRPP-008/SETJEN/X/2026",
			carrier:      "Garuda Indonesia",
			hotelName:    "The Alts Hotel Palembang",
			ticketGoNo:   "GA-110/12OKT26",
			ticketBackNo: "GA-115/14OKT26",
			reportText:   "Supervisi lapangan program perluasan kesempatan kerja dan tenaga kerja mandiri di Palembang menunjukkan realisasi kegiatan mencapai 94%. Tim mencatat masukan teknis untuk penyempurnaan pendampingan usaha mikro tahun anggaran berikutnya. Seluruh laporan, bukti biaya, dan pembayaran GUP telah selesai.",
		},
	}

	for i, sp := range specs {
		staff := pickStaff(sp.staffIdx)
		official := pickOfficial(sp.officialIdx)
		startDt := mustDate(sp.startDate)
		endDt := mustDate(sp.endDate)
		stDt := mustDate(sp.stDate)
		nowISO := endDt.Add(24 * time.Hour).Format(time.RFC3339)

		dailyTotal := float64(sp.dailyDays) * sp.dailyRate
		hotelTotal := float64(sp.hotelDays) * sp.hotelRate
		totalCost := 0.0
		if sp.withCosts {
			totalCost = sp.ticketGo + sp.ticketBack + hotelTotal + dailyTotal + sp.transportAmt + sp.localTrans
		}

		var costModel *models.TravelCost
		if sp.withCosts {
			ticketGoFile := demoFile{Name: fmt.Sprintf("Tiket_Berangkat_%s.png", sp.spd), Type: "image/png", Data: receiptImg, Timestamp: nowISO}
			ticketBackFile := demoFile{Name: fmt.Sprintf("Tiket_Pulang_%s.png", sp.spd), Type: "image/png", Data: receiptImg, Timestamp: nowISO}
			hotelFile := demoFile{Name: fmt.Sprintf("Bill_Hotel_%s.png", sp.spd), Type: "image/png", Data: receiptImg, Timestamp: nowISO}
			transportFile := demoFile{Name: fmt.Sprintf("Bukti_Taksi_%s.png", sp.spd), Type: "image/png", Data: receiptImg, Timestamp: nowISO}
			bpFile := demoFile{Name: fmt.Sprintf("Boarding_Pass_%s.png", sp.spd), Type: "image/png", Data: receiptImg, Timestamp: nowISO}

			detailsPayload := []map[string]any{
				{
					"transportMode":     "Pesawat/Kendaraan Umum",
					"ticketGo":          sp.ticketGo,
					"ticketBack":        sp.ticketBack,
					"hotelDays":         sp.hotelDays,
					"hotelRate":         sp.hotelRate,
					"transportAmount":   sp.transportAmt,
					"additionalCosts":   []any{},
					"ticketGoFile":      ticketGoFile,
					"ticketBackFile":    ticketBackFile,
					"hotelFile":         hotelFile,
					"transportFile":     transportFile,
					"boardingPassFiles": []demoFile{bpFile},
				},
			}

			costModel = &models.TravelCost{
				TicketGo:           sp.ticketGo,
				TicketBack:         sp.ticketBack,
				DailyAllowanceDays: sp.dailyDays,
				DailyAllowanceRate: sp.dailyRate,
				HotelDays:          sp.hotelDays,
				HotelRate:          sp.hotelRate,
				LocalTransport:     sp.localTrans,
				TransportMode:      "Pesawat/Kendaraan Umum",
				TransportAmount:    sp.transportAmt,
				ReceiptFiles:       marshalRaw([]demoFile{ticketGoFile, hotelFile}),
				TicketGoFile:       marshalRaw(ticketGoFile),
				TicketBackFile:     marshalRaw(ticketBackFile),
				BoardingPassFile:   marshalRaw(bpFile),
				HotelFile:          marshalRaw(hotelFile),
				TransportFile:      marshalRaw(transportFile),
				AdditionalCosts:    json.RawMessage("[]"),
				Details:            marshalRaw(detailsPayload),
			}
		} else {
			costModel = &models.TravelCost{
				DailyAllowanceDays: sp.dailyDays,
				DailyAllowanceRate: sp.dailyRate,
				TransportMode:      "Pesawat/Kendaraan Umum",
				ReceiptFiles:       json.RawMessage("[]"),
				AdditionalCosts:    json.RawMessage("[]"),
				Details:            json.RawMessage("[]"),
			}
		}

		var reportModel *models.TravelReport
		if sp.withReport {
			sppdFile := demoFile{Name: fmt.Sprintf("SPPD_TTD_%s.png", sp.spd), Type: "image/png", Data: docImg, Timestamp: nowISO}
			stFile := demoFile{Name: fmt.Sprintf("Surat_Tugas_%s.png", sp.spd), Type: "image/png", Data: docImg, Timestamp: nowISO}
			photo1 := demoFile{Name: fmt.Sprintf("Dokumentasi_Kegiatan_1_%s.png", sp.spd), Type: "image/png", Data: photoImg, Timestamp: nowISO}
			photo2 := demoFile{Name: fmt.Sprintf("Dokumentasi_Kegiatan_2_%s.png", sp.spd), Type: "image/png", Data: photoImg, Timestamp: nowISO}

			reportModel = &models.TravelReport{
				Text:           sp.reportText,
				SubmittedAt:    endDt.Add(24 * time.Hour),
				Files:          marshalRaw([]demoFile{photo1, photo2}),
				SppdFile:       marshalRaw(sppdFile),
				SuratTugasFile: marshalRaw(stFile),
				PPKName:        "Drs. Hendra Wijaya, M.Si.",
				PPKNIP:         "19750412 200003 1 002",
				BendaharaName:  "Siti Rahmawati, S.E.",
				BendaharaNIP:   "19840819 200901 2 005",
				TanggalMerah:   json.RawMessage("[]"),
			}
		} else {
			reportModel = &models.TravelReport{
				Files:        json.RawMessage("[]"),
				TanggalMerah: json.RawMessage("[]"),
			}
		}

		rec := &models.TravelRecord{
			Base: models.Base{
				ID: uuid.New(),
			},
			SPDNumber:        sp.spd,
			EmployeeID:       staff.ID,
			CreatorID:        adminID,
			StartDate:        startDt,
			EndDate:          endDt,
			Location:         sp.city,
			Province:         sp.province,
			Type:             "Luar Kota",
			Purpose:          sp.purpose,
			Stakeholder:      official,
			Agenda:           sp.agenda,
			Status:           sp.status,
			IsViewed:         sp.status != "Draft",
			ReportStatus:     sp.reportStatus,
			PaymentStatus:    sp.payStatus,
			TotalCost:        totalCost,
			SuratTugasNumber: sp.stNumber,
			SuratTugasDate:   stDt,
			SequenceNumber:   i + 1,
			Locations: []models.TravelLocation{
				{
					Location:  sp.city,
					Province:  sp.province,
					StartDate: startDt,
					EndDate:   endDt,
				},
			},
			Cost:   costModel,
			Report: reportModel,
		}

		if err := repo.CreateTravelRecord(ctx, rec); err != nil {
			return fmt.Errorf("create record %s: %w", sp.spd, err)
		}

		if sp.status == "Approved" && sp.budgetSource != "" {
			finCopy := financeSourceID
			rec.BudgetSource = sp.budgetSource
			rec.FinanceSourceID = &finCopy
			rec.BudgetTouched = true
			if err := repo.UpdateTravelRecord(ctx, rec); err != nil {
				return fmt.Errorf("update finance usage for %s: %w", sp.spd, err)
			}
		}

		if sp.spmNumber != "" || sp.drppNumber != "" || sp.carrier != "" || sp.hotelName != "" {
			receivedAmt := 0.0
			if sp.payStatus == "Paid" {
				receivedAmt = totalCost
			}
			if err := frRepo.UpsertMeta(ctx, rec.ID.String(), financereport.UpdateMetaRequest{
				SPMNumber:        sp.spmNumber,
				SPMDate:          sp.spmDate,
				DRPPNumber:       sp.drppNumber,
				OriginCity:       "Jakarta",
				TransportCarrier: sp.carrier,
				HotelName:        sp.hotelName,
				TicketGoNumber:   sp.ticketGoNo,
				TicketBackNumber: sp.ticketBackNo,
				ReceivedAmount:   receivedAmt,
			}); err != nil {
				return fmt.Errorf("upsert finance meta for %s: %w", sp.spd, err)
			}
		}

		log.Printf("[Perjadin %2d/10] %s | %s (%s) | Status=%s Report=%s Pay=%s Budget=%s SPM=%s DRPP=%s Total=Rp%.0f",
			i+1, sp.spd, sp.city, staff.Name, sp.status, sp.reportStatus, sp.payStatus, sp.budgetSource, sp.spmNumber, sp.drppNumber, totalCost)
	}

	return nil
}

type dalkotSpec struct {
	date        string
	category    string
	officialIdx int
	stNumber    string
	stDate      string
	activity    string
	location    string
	report      string
	status      string
	spjIdx      []int
	riilIdx     []int
}

func seedDalkotDemo(
	ctx context.Context,
	svc dalkot.Service,
	pickStaff func(int) dalkot.UserOption,
	pickOfficial func(int) string,
) error {
	specs := []dalkotSpec{
		// 1. Draft (Pengajuan baru - belum isi laporan)
		{
			date:        "2026-12-05",
			category:    dalkot.CategoryJamKerja,
			officialIdx: 0,
			stNumber:    "ST-DLK/201/XII/2026",
			stDate:      "2026-12-01",
			activity:    "Rapat Koordinasi Persiapan Kunjungan Kerja Menteri di Istana Negara",
			location:    "Jakarta Pusat",
			report:      "",
			status:      dalkot.StatusDraft,
			spjIdx:      []int{0},
			riilIdx:     []int{0, 1},
		},
		// 2. Draft (Pengajuan baru - belum isi laporan)
		{
			date:        "2026-12-03",
			category:    dalkot.CategoryOvertime,
			officialIdx: 1,
			stNumber:    "ST-DLK/202/XII/2026",
			stDate:      "2026-12-01",
			activity:    "Survei Lokasi dan Gladi Bersih Forum Nasional Ketenagakerjaan",
			location:    "Jakarta Selatan",
			report:      "",
			status:      dalkot.StatusDraft,
			spjIdx:      []int{1, 2},
			riilIdx:     []int{1, 2},
		},
		// 3. Pending / Menunggu Verifikasi (Sudah isi laporan)
		{
			date:        "2026-12-01",
			category:    dalkot.CategoryJamKerja,
			officialIdx: 0,
			stNumber:    "ST-DLK/198/XII/2026",
			stDate:      "2026-11-30",
			activity:    "Pendampingan Rapat Dengar Pendapat Komisi IX DPR RI",
			location:    "Jakarta Pusat",
			report:      "Pendampingan protokol Sekretaris Jenderal pada Rapat Dengar Pendapat di Gedung Nusantara I DPR RI berjalan tertib mulai pukul 09.30 hingga 15.00 WIB. Seluruh bahan paparan dan koordinasi keprotokolan terlaksana sesuai agenda.",
			status:      dalkot.StatusPending,
			spjIdx:      []int{0, 2},
			riilIdx:     []int{0, 2},
		},
		// 4. Pending / Menunggu Verifikasi (Sudah isi laporan)
		{
			date:        "2026-11-28",
			category:    dalkot.CategoryHariLibur,
			officialIdx: 2,
			stNumber:    "ST-DLK/195/XI/2026",
			stDate:      "2026-11-27",
			activity:    "Pendampingan Peluncuran Job Fair Nasional Akhir Pekan di JIExpo",
			location:    "Jakarta Utara",
			report:      "Pelaksanaan pendampingan pembukaan Job Fair Nasional pada hari Sabtu berjalan lancar dengan kehadiran lebih dari 4.000 pencari kerja dan 85 perusahaan mitra.",
			status:      dalkot.StatusPending,
			spjIdx:      []int{0, 3},
			riilIdx:     []int{0, 1, 3},
		},
		// 5. Pending / Menunggu Verifikasi (Sudah isi laporan)
		{
			date:        "2026-11-25",
			category:    dalkot.CategoryOvertime,
			officialIdx: 3,
			stNumber:    "ST-DLK/191/XI/2026",
			stDate:      "2026-11-24",
			activity:    "Rapat Koordinasi Lintas Kementerian Penyusunan Regulasi Pengupahan",
			location:    "Jakarta Pusat",
			report:      "Pendampingan rapat koordinasi di Kemenko Perekonomian berlangsung hingga pukul 20.30 WIB. Notulensi final dan daftar hadir telah diserahkan ke bagian persidangan.",
			status:      dalkot.StatusPending,
			spjIdx:      []int{2},
			riilIdx:     []int{2, 4},
		},
		// 6. Sukses / Selesai (November 2026)
		{
			date:        "2026-11-20",
			category:    dalkot.CategoryJamKerja,
			officialIdx: 0,
			stNumber:    "ST-DLK/186/XI/2026",
			stDate:      "2026-11-19",
			activity:    "Audiensi Ketenagakerjaan Bersama Asosiasi Pengusaha Indonesia (APINDO)",
			location:    "Jakarta Selatan",
			report:      "Kegiatan audiensi antara Sekretaris Jenderal dan pengurus APINDO terlaksana dengan baik. Dibahas percepatan program pemagangan dan standar keselamatan kerja sektor manufaktur.",
			status:      dalkot.StatusSukses,
			spjIdx:      []int{0, 1},
			riilIdx:     []int{0, 1},
		},
		// 7. Sukses / Selesai (November 2026)
		{
			date:        "2026-11-14",
			category:    dalkot.CategoryHariLibur,
			officialIdx: 4,
			stNumber:    "ST-DLK/180/XI/2026",
			stDate:      "2026-11-13",
			activity:    "Monitoring Layanan Terpadu Satu Atap Pekerja Migran di Terminal 3",
			location:    "Jakarta Barat",
			report:      "Peninjauan kesiapan lounge dan loket layanan kepulangan PMI berjalan lancar. Seluruh dokumentasi dan laporan monitoring telah diverifikasi.",
			status:      dalkot.StatusSukses,
			spjIdx:      []int{1, 3},
			riilIdx:     []int{1, 3},
		},
		// 8. Sukses / Selesai (November 2026)
		{
			date:        "2026-11-09",
			category:    dalkot.CategoryOvertime,
			officialIdx: 5,
			stNumber:    "ST-DLK/174/XI/2026",
			stDate:      "2026-11-08",
			activity:    "Koordinasi Persiapan Penandatanganan MoU Pelatihan Vokasi Industri",
			location:    "Jakarta Timur",
			report:      "Persiapan teknis lokasi, susunan acara, dan protokol penandatanganan nota kesepahaman dengan mitra industri otomotif di Pulogadung selesai dilaksanakan.",
			status:      dalkot.StatusSukses,
			spjIdx:      []int{0, 4},
			riilIdx:     []int{0, 4},
		},
		// 9. Sukses / Selesai (Oktober 2026)
		{
			date:        "2026-10-27",
			category:    dalkot.CategoryJamKerja,
			officialIdx: 6,
			stNumber:    "ST-DLK/168/X/2026",
			stDate:      "2026-10-26",
			activity:    "Seminar Nasional Transformasi Digital Pengawasan Ketenagakerjaan",
			location:    "Jakarta Selatan",
			report:      "Pendampingan Staf Ahli sebagai pembicara utama seminar nasional di Hotel Bidakara berlangsung sukses dan dihadiri 250 peserta dari dinas ketenagakerjaan.",
			status:      dalkot.StatusSukses,
			spjIdx:      []int{2, 3},
			riilIdx:     []int{2, 3},
		},
		// 10. Sukses / Selesai (Oktober 2026)
		{
			date:        "2026-10-16",
			category:    dalkot.CategoryOvertime,
			officialIdx: 7,
			stNumber:    "ST-DLK/161/X/2026",
			stDate:      "2026-10-15",
			activity:    "Rapat Evaluasi Penyerapan Anggaran dan Kinerja Triwulan III",
			location:    "Jakarta Pusat",
			report:      "Pendampingan rapat koordinasi evaluasi kinerja bersama Kementerian Keuangan di Lapangan Banteng selesai dilaksanakan dengan laporan pertanggungjawaban lengkap.",
			status:      dalkot.StatusSukses,
			spjIdx:      []int{0, 1, 2},
			riilIdx:     []int{0, 1},
		},
	}

	for i, sp := range specs {
		stDt := mustDate(sp.stDate)
		spjIDs := make([]uuid.UUID, 0, len(sp.spjIdx))
		seenSpj := map[uuid.UUID]bool{}
		for _, idx := range sp.spjIdx {
			id := pickStaff(idx).ID
			if !seenSpj[id] {
				seenSpj[id] = true
				spjIDs = append(spjIDs, id)
			}
		}
		riilIDs := make([]uuid.UUID, 0, len(sp.riilIdx))
		seenRiil := map[uuid.UUID]bool{}
		for _, idx := range sp.riilIdx {
			id := pickStaff(idx).ID
			if !seenRiil[id] {
				seenRiil[id] = true
				riilIDs = append(riilIDs, id)
			}
		}

		created, err := svc.Create(ctx, dalkot.FormInput{
			ServiceDate:            mustDate(sp.date),
			Category:               sp.category,
			AccompaniedOfficial:    pickOfficial(sp.officialIdx),
			AssignmentLetterNumber: sp.stNumber,
			AssignmentLetterDate:   &stDt,
			ActivityName:           sp.activity,
			Location:               sp.location,
			ReportContent:          sp.report,
			Status:                 sp.status,
			SPJOfficerIDs:          spjIDs,
			RiilOfficerIDs:         riilIDs,
		}, nil)
		if err != nil {
			return fmt.Errorf("create dalkot #%d: %w", i+1, err)
		}

		log.Printf("[Dalkot   %2d/10] %s | %s | %s | Status=%s | SPJ=Rp%d Riil=Rp%d",
			i+1, created.BusinessID, sp.date, sp.category, created.Status, created.TotalSPJAmount, created.TotalRiilAmount)
	}

	return nil
}
