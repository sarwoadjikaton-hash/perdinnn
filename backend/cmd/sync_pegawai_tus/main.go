package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/config"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

const defaultPasswordHash = "$2a$10$NIvY9HmCnR3YgFHwpX8xpOHGWcVNEXyiANarolfxh1WZP4phq.PCq" // 12345678

type sheetPegawai struct {
	No           int
	Name         string
	Jabatan      string
	NIP          string
	Pangkat      string
	Golongan     string
	Role         string
	TingkatBiaya string
	Username     string
}

type pendampingSpec struct {
	Nama    string
	Jabatan string
	NIP     string
}

type pimpinanSpec struct {
	ID                string
	Nama              string
	Jabatan           string
	Username          string
	JabatanPendamping string
	Pendampings       []pendampingSpec
}

type pendampingAccount struct {
	Name       string
	Username   string
	Jabatan    string
	TelegramID string
}

func slugUsername(raw string) string {
	// Remove common Indonesian academic/professional titles for clean login usernames
	s := strings.ToLower(raw)
	replacements := []string{
		"prof.", "dr.", "drs.", "ir.", "s.e.", "m.m.", "s.pt.", "m.t.", "s.t.",
		"s.si.", "m.kes.", "mpp", "m.si", "se.", "ak.", "ca.", "cgcae.", "iiap.",
		"mba.", "s.h.", "m.h.", "s.i.p.", "m.a.p.",
	}
	for _, tok := range replacements {
		s = strings.ReplaceAll(s, tok, " ")
	}
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

func formatGolongan(raw string) string {
	g := strings.TrimSpace(raw)
	switch strings.ToUpper(g) {
	case "IVE":
		return "IV/e"
	case "IVD":
		return "IV/d"
	case "IVC":
		return "IV/c"
	case "IVB":
		return "IV/b"
	case "IVA":
		return "IV/a"
	case "IIID":
		return "III/d"
	case "IIIC":
		return "III/c"
	case "IIIB":
		return "III/b"
	case "IIIA":
		return "III/a"
	case "IID":
		return "II/d"
	case "IIC":
		return "II/c"
	case "IIB":
		return "II/b"
	case "IIA":
		return "II/a"
	case "", "-":
		return "-"
	default:
		return g
	}
}

func main() {
	cfg := config.LoadConfig()
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User, cfg.Database.Password, cfg.Database.Name, cfg.Database.SSLMode)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("gagal membuka PostgreSQL: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("gagal terhubung ke PostgreSQL: %v", err)
	}

	// 68 data pegawai resmi dari Google Sheet "Data Pegawai TUS" (Sheet1)
	pegawaiList := []sheetPegawai{
		{1, "Dr. Cris Kuntadi, S.E., M.M.", "Sekretaris Jenderal", "19690624 199003 1 004", "Pembina Utama", "IVe", "pimpinan", "A", ""},
		{2, "Drs. Aris Wahyudi", "Staf Ahli Menteri Bidang Ekonomi Ketenagakerjaan", "19660910 199103 1 001", "Pembina Utama", "IVe", "pimpinan", "B", ""},
		{3, "Estiarty Haryani, S.Pt., M.T.", "Staf Ahli Menteri Bidang Hubungan Antar Lembaga", "19691022 199403 2 001", "Pembina Utama", "IVe", "pimpinan", "B", ""},
		{4, "Agung Nur Rohmad, S.T., M.M.", "Staf Ahli Menteri Bidang Hubungan Internasional", "19760725 200501 1 001", "Pembina Utama Muda", "IVc", "pimpinan", "B", ""},
		{5, "Dr. Agus Triyono, S.Si., M.Kes.", "Staf Ahli Menteri Bidang Sosial, Politik, dan Kebijakan Publik", "19681102 199203 1 003", "Pembina Utama Muda", "IVc", "pimpinan", "B", ""},
		{6, "Dr. Ir. Herry Nugraha, S.Si., M.M., MPP", "Staf Khusus Menteri", "-", "-", "-", "pimpinan", "B", ""},
		{7, "Prof. Dr. Sukro Wahab, M.Si", "Staf Khusus Menteri", "-", "-", "-", "pimpinan", "B", ""},
		{8, "Firmanuddin, SE., Ak., CA., CGCAE., IIAP.", "Staf Khusus Menteri", "-", "-", "-", "pimpinan", "B", ""},
		{9, "Muhammad Arfian, MBA.", "Staf Khusus Menteri", "-", "-", "-", "pimpinan", "B", "muhammadarfian"},
		{10, "Indra, S.H., M.H.", "Staf Khusus Menteri", "-", "-", "-", "pimpinan", "B", "indra"},
		{11, "Muhammad Fauzani Taufiq, S.I.P., M.A.P.", "Kasubag TU Sekjen dan Staf Ahli Menteri", "19951010 201803 1 001", "Penata", "IIIc", "protokol", "C", ""},
		{12, "Noki Yuniananingsih", "Arsiparis Mahir", "19820603 200912 2 003", "Penata Muda Tk. I", "IIIb", "protokol", "C", ""},
		{13, "Juwita Adi Haryanti", "Penelaah Teknis Kebijakan", "19830715 200901 2 008", "Penata Tk. I", "IIId", "protokol", "C", ""},
		{14, "Bertyna", "Arsiparis Ahli Muda", "19861017 201403 2 002", "Penata Tk. I", "IIId", "protokol", "C", ""},
		{15, "Dhiky Pudya Gilangjati", "Arsiparis Ahli Pertama", "19940411 201902 1 005", "Penata Muda Tk. I", "IIIb", "protokol", "C", ""},
		{16, "Yunita Wini Damayanti", "Arsiparis Ahli Pertama", "19940630 202012 2 029", "Penata Muda Tk. I", "IIIb", "protokol", "C", ""},
		{17, "Raffi Wahyu Kusuma", "Penata Layanan Operasional", "19950622 201801 1 001", "Penata Muda Tk. I", "IIIb", "protokol", "C", ""},
		{18, "Agung Wahyudi Arso", "Penata Keprotokolan", "19750821 199803 1 003", "Penata", "IIIc", "protokol", "C", ""},
		{19, "Azusa Rahman Wijaya", "Penata Keprotokolan", "19940225 202505 1 003", "Penata Muda", "IIIa", "protokol", "C", ""},
		{20, "Nur Elsahbania", "Analis Pengelolaan Keuangan APBN Ahli Pertama", "19980328 202505 2 005", "Penata Muda", "IIIa", "protokol", "C", ""},
		{21, "Muhammad Naufal Zul Hazmi", "Teknisi Sarana dan Prasarana", "20000801 202502 1 002", "Penata Muda", "IIIa", "protokol", "C", ""},
		{22, "Anjani Listyaningsih", "Penata Layanan Operasional", "19880619 202521 2 013", "-", "IX", "protokol", "C", ""},
		{23, "Ida Ayu Ketut Setianingsih", "Penata Layanan Operasional", "19970225 202521 2 011", "-", "IX", "protokol", "C", ""},
		{24, "Dekanda Prada Canda Segap", "Penata Layanan Operasional", "19970908 202521 1 011", "-", "-", "protokol", "C", ""},
		{25, "Ivan Rizqi Asyhari", "Pengadministrasi Perkantoran", "19920119 202521 1 015", "-", "V", "protokol", "C", ""},
		{26, "Rifqotur Rohmah", "Pelaksana Biro Umum", "-", "-", "-", "protokol", "C", ""},
		{27, "Rabbani D.M. Saragih", "Pelaksana Biro Umum", "-", "-", "-", "protokol", "C", ""},
		{28, "Haidar Ma'ruf Azis", "Pelaksana Biro Umum", "-", "-", "-", "protokol", "C", ""},
		{29, "Adhi Ardiansyah", "Pelaksana Biro Umum", "-", "-", "-", "protokol", "C", ""},
		{30, "Nizar", "Sespri Stafsus Pak Sukro", "-", "-", "-", "protokol", "C", "nizar"},
		{31, "Karlina Nur Azizah", "Sespri Stafsus Pak Sukro", "-", "-", "-", "protokol", "C", ""},
		{32, "Cecep Rahman Hakim", "Sespri Stafsus Pak Sukro", "-", "-", "-", "protokol", "C", ""},
		{33, "Ibrahim Muhammad Dhiyaulhaq", "Sespri Stafsus Pak Arfian", "-", "-", "-", "protokol", "C", ""},
		{34, "Rizki Alif Ramadhan", "Sespri Stafsus Pak Indra", "-", "-", "-", "protokol", "C", ""},
		{35, "Muhammad Farras Fadhillah", "Sespri Stafsus Pak Herry", "-", "-", "-", "protokol", "C", ""},
		{36, "Fadhil Mustaqim", "Sespri Stafsus Pak Firman", "-", "-", "-", "protokol", "C", ""},
		{37, "Ridho Fisabilillah", "Sespri Stafsus Pak Firman", "-", "-", "-", "protokol", "C", "ridhofisabilillah"},
		{38, "Ahmad Zulkifli", "OB Sekjen", "-", "-", "-", "protokol", "C", ""},
		{39, "M. Saefulloh", "OB Sekjen", "-", "-", "-", "protokol", "C", ""},
		{40, "Shinta Aprilia", "OB Sahli", "-", "-", "-", "protokol", "C", ""},
		{41, "Cepi Hermawan", "OB Sahli", "-", "-", "-", "protokol", "C", ""},
		{42, "Rahmat Hidayat", "Driver Sekjen", "-", "-", "-", "protokol", "C", ""},
		{43, "Denny Kurniawan", "Driver Sahli Pak Aris", "-", "-", "-", "protokol", "C", ""},
		{44, "Sukaryadi", "Driver Stafsus Pak Firman", "-", "-", "-", "protokol", "C", "sukaryadi"},
		{45, "El Badri", "Driver Stafsus Pak Sukro", "-", "-", "-", "protokol", "C", ""},
		{46, "Dewo Yigisworo", "Driver Stafsus Pak Arfin", "-", "-", "-", "protokol", "C", ""},
		{47, "Sahmon", "Driver Stafsus Pak Indra", "-", "-", "-", "protokol", "C", "sahmon"},
		{48, "Zidan", "Cleaning Service Stafsus", "-", "-", "-", "protokol", "C", ""},
		{49, "Rama", "Cleaning Service Stafsus", "-", "-", "-", "protokol", "C", ""},
		{50, "Arif Aludin", "Security", "-", "-", "-", "protokol", "C", ""},
		{51, "Ari Bowo", "Security", "-", "-", "-", "protokol", "C", ""},
		{52, "Angga Surya Kusuma", "Cleaning Service", "-", "-", "-", "protokol", "C", ""},
		{53, "Gilang Mahardika Muhammad", "Penelaah Teknis Kebijakan", "19940817 201801 1 006", "Penata Muda Tk. I", "IIIb", "protokol", "C", ""},
		{54, "Achmad Suryana", "Pramu Pimpinan", "-", "-", "-", "protokol", "C", ""},
		{55, "Sahrul Gunawan Wibisana", "Pramu Pimpinan", "-", "-", "-", "protokol", "C", ""},
		{56, "Teguh Kurniawan", "Pramu Pimpinan", "-", "-", "-", "protokol", "C", ""},
		{57, "Faris Aldilla", "Pramu Pimpinan", "-", "-", "-", "protokol", "C", ""},
		{58, "Tuti Haryanti", "Kepala Biro Umum", "19750908 200604 2 003", "Pembina", "IVa", "protokol", "B", ""},
		{59, "Lutfhi Firdaus", "Kepala Bagian Rumah Tangga", "19790430 201101 1 012", "Penata", "IIIc", "protokol", "C", ""},
		{60, "Irvan Ganeva", "Kepala Bagian Layanan Pengadaan Barang/Jasa", "19860430 201101 1 011", "Penata", "IIIc", "protokol", "C", ""},
		{61, "Dayoena Ivon Muriono", "Pranata Sumber Daya Manusia", "19820307 202421 2 013", "-", "IX", "protokol", "C", ""},
		{62, "Rusmin, S.H.", "Penata Layanan Operasional", "19900402 202521 1 015", "-", "IX", "protokol", "C", "rusmin"},
		{63, "Aris Setiawan", "Pengadministrasi Perkantoran", "-", "-", "-", "protokol", "C", ""},
		{64, "Akhmad Fatwa Abdullah", "Kasubbag TU Stankom", "-", "-", "-", "protokol", "C", ""},
		{65, "Ratna Kurniasari", "Penata Layanan Operasional", "-", "-", "-", "protokol", "C", ""},
		{66, "Meirvan Andi Prima", "Pramu Pimpinan", "-", "-", "-", "protokol", "C", ""},
		{67, "Muhammad Arfian Sofyan", "Staf Khusus Menteri", "-", "-", "-", "pimpinan", "B", "muhammadarfiansofyan"},
		{68, "Ratih Rullyanti", "Analis Kebijakan", "19791130 200312 2 003", "Pembina", "IVa", "protokol", "C", ""},
	}

	// 10 akun pendamping pimpinan resmi (terintegrasi Telegram & login pendamping)
	pendampingAccounts := []pendampingAccount{
		{"Pendamping Sekjen", "pendampingsekjen", "Pelaksana Biro Umum", "TUS-001"},
		{"Pendamping Sahli 1 (Aris Wahyudi)", "pendampingsahli1", "Pelaksana Biro Umum", "TUS-002"},
		{"Pendamping Sahli 2 (Estiarty Haryani)", "pendampingsahli2", "Pelaksana Biro Umum", "TUS-003"},
		{"Pendamping Sahli 3 (Agung Nur Rohmad)", "pendampingsahli3", "Pelaksana Biro Umum", "TUS-004"},
		{"Pendamping Sahli 4 (Agus Triyono)", "pendampingsahli4", "Pelaksana Biro Umum", "TUS-005"},
		{"Pendamping Stafsus 1 (Herry Nugraha)", "pendampingstafsus1", "Sespri Stafsus", "TUS-006"},
		{"Pendamping Stafsus 2 (Sukro Wahab)", "pendampingstafsus2", "Sespri Stafsus", "TUS-007"},
		{"Pendamping Stafsus 3 (Firmanuddin)", "pendampingstafsus3", "Sespri Stafsus", "TUS-008"},
		{"Pendamping Stafsus 4 (Muhammad Arfian)", "pendampingstafsus4", "Sespri Stafsus", "TUS-009"},
		{"Pendamping Stafsus 5 (Indra)", "pendampingstafsus5", "Sespri Stafsus", "TUS-010"},
	}

	// 10 Pimpinan resmi + Pendampingnya dari Google Sheet
	pimpinanSpecs := []pimpinanSpec{
		{
			ID:                "11111111-1111-1111-1111-111111111101",
			Nama:              "Dr. Cris Kuntadi, S.E., M.M.",
			Jabatan:           "Sekretaris Jenderal",
			Username:          "pendampingsekjen",
			JabatanPendamping: "Pelaksana Biro Umum",
			Pendampings: []pendampingSpec{
				{"Muhammad Naufal Zul Hazmi", "Teknisi Sarana dan Prasarana", "20000801 202502 1 002"},
				{"Haidar Ma'ruf Azis", "Pelaksana Biro Umum", "-"},
				{"Rahmat Hidayat", "Driver Sekjen", "-"},
			},
		},
		{
			ID:                "11111111-1111-1111-1111-111111111110",
			Nama:              "Drs. Aris Wahyudi",
			Jabatan:           "Staf Ahli Menteri Bidang Ekonomi Ketenagakerjaan",
			Username:          "pendampingsahli1",
			JabatanPendamping: "Pelaksana Biro Umum",
			Pendampings: []pendampingSpec{
				{"Denny Kurniawan", "Driver Sahli Pak Aris", "-"},
				{"Rabbani D.M. Saragih", "Pelaksana Biro Umum", "-"},
			},
		},
		{
			ID:                "11111111-1111-1111-1111-111111111108",
			Nama:              "Estiarty Haryani, S.Pt., M.T.",
			Jabatan:           "Staf Ahli Menteri Bidang Hubungan Antar Lembaga",
			Username:          "pendampingsahli2",
			JabatanPendamping: "Penata Layanan Operasional",
			Pendampings: []pendampingSpec{
				{"Ida Ayu Ketut Setianingsih", "Penata Layanan Operasional", "19970225 202521 2 011"},
				{"Anjani Listyaningsih", "Penata Layanan Operasional", "19880619 202521 2 013"},
			},
		},
		{
			ID:                "11111111-1111-1111-1111-111111111107",
			Nama:              "Agung Nur Rohmad, S.T., M.M.",
			Jabatan:           "Staf Ahli Menteri Bidang Hubungan Internasional",
			Username:          "pendampingsahli3",
			JabatanPendamping: "Pelaksana Biro Umum",
			Pendampings: []pendampingSpec{
				{"Rifqotur Rohmah", "Pelaksana Biro Umum", "-"},
			},
		},
		{
			ID:                "11111111-1111-1111-1111-111111111109",
			Nama:              "Dr. Agus Triyono, S.Si., M.Kes.",
			Jabatan:           "Staf Ahli Menteri Bidang Sosial, Politik, dan Kebijakan Publik",
			Username:          "pendampingsahli4",
			JabatanPendamping: "Pelaksana Biro Umum",
			Pendampings: []pendampingSpec{
				{"Adhi Ardiansyah", "Pelaksana Biro Umum", "-"},
			},
		},
		{
			ID:                "11111111-1111-1111-1111-111111111105",
			Nama:              "Dr. Ir. Herry Nugraha, S.Si., M.M., MPP",
			Jabatan:           "Staf Khusus Menteri",
			Username:          "pendampingstafsus1",
			JabatanPendamping: "Sespri Stafsus Pak Herry",
			Pendampings: []pendampingSpec{
				{"Muhammad Farras Fadhillah", "Sespri Stafsus Pak Herry", "-"},
				{"Achmad Suryana", "Pramu Pimpinan", "-"},
			},
		},
		{
			ID:                "11111111-1111-1111-1111-111111111106",
			Nama:              "Prof. Dr. Sukro Wahab, M.Si",
			Jabatan:           "Staf Khusus Menteri",
			Username:          "pendampingstafsus2",
			JabatanPendamping: "Sespri Stafsus Pak Sukro",
			Pendampings: []pendampingSpec{
				{"Nizar", "Sespri Stafsus Pak Sukro", "-"},
				{"Karlina Nur Azizah", "Sespri Stafsus Pak Sukro", "-"},
				{"Cecep Rahman Hakim", "Sespri Stafsus Pak Sukro", "-"},
				{"El Badri", "Driver Stafsus Pak Sukro", "-"},
			},
		},
		{
			ID:                "11111111-1111-1111-1111-111111111102",
			Nama:              "Firmanuddin, SE., Ak., CA., CGCAE., IIAP.",
			Jabatan:           "Staf Khusus Menteri",
			Username:          "pendampingstafsus3",
			JabatanPendamping: "Sespri Stafsus Pak Firman",
			Pendampings: []pendampingSpec{
				{"Fadhil Mustaqim", "Sespri Stafsus Pak Firman", "-"},
				{"Ridho Fisabilillah", "Sespri Stafsus Pak Firman", "-"},
				{"Sukaryadi", "Driver Stafsus Pak Firman", "-"},
			},
		},
		{
			ID:                "11111111-1111-1111-1111-111111111104",
			Nama:              "Muhammad Arfian, MBA.",
			Jabatan:           "Staf Khusus Menteri",
			Username:          "pendampingstafsus4",
			JabatanPendamping: "Sespri Stafsus Pak Arfian",
			Pendampings: []pendampingSpec{
				{"Ibrahim Muhammad Dhiyaulhaq", "Sespri Stafsus Pak Arfian", "-"},
				{"Dewo Yigisworo", "Driver Stafsus Pak Arfin", "-"},
			},
		},
		{
			ID:                "11111111-1111-1111-1111-111111111103",
			Nama:              "Indra, S.H., M.H.",
			Jabatan:           "Staf Khusus Menteri",
			Username:          "pendampingstafsus5",
			JabatanPendamping: "Sespri Stafsus Pak Indra",
			Pendampings: []pendampingSpec{
				{"Rizki Alif Ramadhan", "Sespri Stafsus Pak Indra", "-"},
				{"Sahmon", "Driver Stafsus Pak Indra", "-"},
			},
		},
	}

	tx, err := db.Begin()
	if err != nil {
		log.Fatalf("gagal memulai transaksi: %v", err)
	}
	defer tx.Rollback()

	keepEmails := map[string]bool{
		"superadmin": true,
		"keuangan":   true,
		"kasubag":    true,
		"katon":      true,
	}

	userIDByEmail := map[string]uuid.UUID{}
	usedUsernames := map[string]bool{
		"superadmin": true,
		"keuangan":   true,
		"kasubag":    true,
		"katon":      true,
	}

	// 1. Upsert 10 akun pendamping pimpinan
	for _, acc := range pendampingAccounts {
		keepEmails[acc.Username] = true
		usedUsernames[acc.Username] = true
		var id uuid.UUID
		err := tx.QueryRow(`
			INSERT INTO users (id, name, email, password, role, demo_password, telegram_id, nip, pangkat, golongan, jabatan, tingkat_biaya, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, 'protokol', '12345678', $4, '-', '-', '-', $5, 'C', NOW(), NOW())
			ON CONFLICT (email) DO UPDATE SET
				name = EXCLUDED.name,
				role = EXCLUDED.role,
				telegram_id = EXCLUDED.telegram_id,
				jabatan = EXCLUDED.jabatan,
				tingkat_biaya = EXCLUDED.tingkat_biaya,
				updated_at = NOW()
			RETURNING id
		`, acc.Name, acc.Username, defaultPasswordHash, acc.TelegramID, acc.Jabatan).Scan(&id)
		if err != nil {
			log.Fatalf("gagal upsert akun pendamping %s: %v", acc.Username, err)
		}
		userIDByEmail[acc.Username] = id
	}

	// 2. Upsert 68 pegawai resmi dari Google Sheet
	for i := range pegawaiList {
		p := &pegawaiList[i]
		uname := p.Username
		if uname == "" {
			uname = slugUsername(p.Name)
		}
		base := uname
		suffix := 2
		for usedUsernames[uname] {
			uname = fmt.Sprintf("%s%d", base, suffix)
			suffix++
		}
		p.Username = uname
		usedUsernames[uname] = true
		keepEmails[uname] = true

		tgID := fmt.Sprintf("TUS-%03d", 10+p.No)
		gol := formatGolongan(p.Golongan)

		var id uuid.UUID
		err := tx.QueryRow(`
			INSERT INTO users (id, name, email, password, role, demo_password, telegram_id, nip, pangkat, golongan, jabatan, tingkat_biaya, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, '12345678', $5, $6, $7, $8, $9, $10, NOW(), NOW())
			ON CONFLICT (email) DO UPDATE SET
				name = EXCLUDED.name,
				role = EXCLUDED.role,
				telegram_id = EXCLUDED.telegram_id,
				nip = EXCLUDED.nip,
				pangkat = EXCLUDED.pangkat,
				golongan = EXCLUDED.golongan,
				jabatan = EXCLUDED.jabatan,
				tingkat_biaya = EXCLUDED.tingkat_biaya,
				updated_at = NOW()
			RETURNING id
		`, p.Name, p.Username, defaultPasswordHash, p.Role, tgID, p.NIP, p.Pangkat, gol, p.Jabatan, p.TingkatBiaya).Scan(&id)
		if err != nil {
			log.Fatalf("gagal upsert pegawai #%d (%s): %v", p.No, p.Name, err)
		}
		userIDByEmail[p.Username] = id
	}

	// Lookup superadmin ID & default officer ID for safe fallback remapping
	var superadminID uuid.UUID
	if err := tx.QueryRow(`SELECT id FROM users WHERE email = 'superadmin' LIMIT 1`).Scan(&superadminID); err != nil {
		log.Fatalf("superadmin tidak ditemukan: %v", err)
	}
	fallbackOfficerID := userIDByEmail["muhammadnaufalzulhazmi"]

	// 3. Remap referensi travel_records & dalkot_record_officers dari user lama ke user baru
	oldToNewEmail := map[string]string{
		"pendamping.criskuntadi": "pendampingsekjen",
		"pendamping.firmanuddin": "pendampingstafsus3",
		"pendamping.indra":       "pendampingstafsus5",
		"pendamping.arfian":      "pendampingstafsus4",
		"pendamping.herry":       "pendampingstafsus1",
		"pendamping.sukrowahab":  "pendampingstafsus2",
		"pendamping.agung":       "pendampingsahli3",
		"pendamping.esty":        "pendampingsahli2",
		"pendamping.agus":        "pendampingsahli4",
		"naufal":                 "muhammadnaufalzulhazmi",
		"haidar":                 "haidarmarufazis",
		"rahmat":                 "rahmathidayat",
		"fadhil":                 "fadhilmustaqim",
		"fadhil.nurmustaqiim":    "fadhilmustaqim",
		"ridho":                  "ridhofisabilillah",
		"ridho.fisabilillah":     "ridhofisabilillah",
		"rizki":                  "rizkialiframadhan",
		"ibrahim":                "ibrahimmuhammaddhiyaulhaq",
		"cecep":                  "ceceprahmanhakim",
		"dewo":                   "dewoyigisworo",
		"fadhilsyah":             "muhammadfarrasfadhillah",
		"yana":                   "achmadsuryana",
		"karlina":                "karlinanurazizah",
		"badri":                  "elbadri",
		"rifqotur":               "rifqoturrohmah",
		"dayuh":                  "idaayuketutsetianingsih",
		"anjasmara":              "anjanilistyaningsih",
		"adi":                    "adhiardiansyah",
		"adit":                   "haidarmarufazis",
	}

	// Build map of existing old user IDs that will be deleted
	rows, err := tx.Query(`SELECT id, email FROM users`)
	if err != nil {
		log.Fatalf("gagal membaca daftar users: %v", err)
	}
	type existingUser struct {
		ID    uuid.UUID
		Email string
	}
	var toDelete []existingUser
	for rows.Next() {
		var u existingUser
		if err := rows.Scan(&u.ID, &u.Email); err != nil {
			log.Fatalf("scan user gagal: %v", err)
		}
		if !keepEmails[u.Email] {
			toDelete = append(toDelete, u)
		}
	}
	rows.Close()

	// Remap any FK references before deleting old users
	for _, oldU := range toDelete {
		targetID := fallbackOfficerID
		if mappedEmail, ok := oldToNewEmail[oldU.Email]; ok {
			if id, exists := userIDByEmail[mappedEmail]; exists {
				targetID = id
			}
		}

		// Remap travel_records.employee_id
		if _, err := tx.Exec(`UPDATE travel_records SET employee_id = $1 WHERE employee_id = $2`, targetID, oldU.ID); err != nil {
			log.Fatalf("gagal remap travel_records.employee_id (%s): %v", oldU.Email, err)
		}
		// Remap travel_records.creator_id
		creatorTarget := targetID
		if creatorTarget == uuid.Nil {
			creatorTarget = superadminID
		}
		if _, err := tx.Exec(`UPDATE travel_records SET creator_id = $1 WHERE creator_id = $2`, creatorTarget, oldU.ID); err != nil {
			log.Fatalf("gagal remap travel_records.creator_id (%s): %v", oldU.Email, err)
		}

		// Update dalkot_record_officers snapshot if employee_id matches oldU.ID
		var newName, newNIP, newJabatan string
		if err := tx.QueryRow(`SELECT name, COALESCE(nip, '-'), COALESCE(jabatan, '') FROM users WHERE id = $1`, targetID).Scan(&newName, &newNIP, &newJabatan); err == nil {
			_, _ = tx.Exec(`
				UPDATE dalkot_record_officers
				SET employee_id = $1, name = $2, nip = $3, position = $4
				WHERE employee_id = $5
			`, targetID, newName, newNIP, newJabatan, oldU.ID)
		}

		if _, err := tx.Exec(`DELETE FROM users WHERE id = $1`, oldU.ID); err != nil {
			log.Fatalf("gagal menghapus user lama %s: %v", oldU.Email, err)
		}
	}

	// 4. Replace tabel pimpinan dan pimpinan_pendamping dengan 10 Pimpinan resmi dari Sheet
	if _, err := tx.Exec(`DELETE FROM pimpinan_pendamping`); err != nil {
		log.Fatalf("gagal membersihkan pimpinan_pendamping: %v", err)
	}
	if _, err := tx.Exec(`DELETE FROM pimpinan`); err != nil {
		log.Fatalf("gagal membersihkan pimpinan: %v", err)
	}

	for _, ps := range pimpinanSpecs {
		if _, err := tx.Exec(`
			INSERT INTO pimpinan (id, nama, jabatan, username, jabatan_pendamping, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		`, ps.ID, ps.Nama, ps.Jabatan, ps.Username, ps.JabatanPendamping); err != nil {
			log.Fatalf("gagal insert pimpinan %s: %v", ps.Nama, err)
		}

		for _, pd := range ps.Pendampings {
			if _, err := tx.Exec(`
				INSERT INTO pimpinan_pendamping (id, pimpinan_id, nama, jabatan, nip, created_at, updated_at)
				VALUES (gen_random_uuid(), $1, $2, $3, $4, NOW(), NOW())
			`, ps.ID, pd.Nama, pd.Jabatan, pd.NIP); err != nil {
				log.Fatalf("gagal insert pendamping %s untuk %s: %v", pd.Nama, ps.Nama, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatalf("gagal commit transaksi: %v", err)
	}

	// 5. Bersihkan cache Redis jika aktif agar UI langsung memuat data baru
	clearRedisCache(cfg)

	var totalUsers, totalPimpinan, totalPendamping int
	_ = db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&totalUsers)
	_ = db.QueryRow(`SELECT COUNT(*) FROM pimpinan`).Scan(&totalPimpinan)
	_ = db.QueryRow(`SELECT COUNT(*) FROM pimpinan_pendamping`).Scan(&totalPendamping)

	fmt.Printf("✅ Sinkronisasi selesai!\n")
	fmt.Printf("   - User lama dibersihkan: %d\n", len(toDelete))
	fmt.Printf("   - Total Pengguna di database: %d (4 sistem + 10 akun pendamping + 68 pegawai Sheet)\n", totalUsers)
	fmt.Printf("   - Total Pimpinan: %d\n", totalPimpinan)
	fmt.Printf("   - Total Pendamping: %d\n", totalPendamping)
}

func clearRedisCache(cfg *config.Config) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
	})
	defer rdb.Close()
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return
	}
	for _, pattern := range []string{"users:*", "demo_users", "pimpinan:*", "records:*", "dashboard:*"} {
		iter := rdb.Scan(ctx, 0, pattern, 0).Iterator()
		for iter.Next(ctx) {
			_ = rdb.Del(ctx, iter.Val()).Err()
		}
	}
	fmt.Println("   - Cache Redis dibersihkan.")
}

var _ = sql.ErrNoRows
