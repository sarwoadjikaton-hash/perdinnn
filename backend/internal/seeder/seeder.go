package seeder

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/kemnaker/perjadin-backend/internal/domain/user"
	"github.com/kemnaker/perjadin-backend/internal/models"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type rawUser struct {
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

func slugUsername(raw string) string {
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

func getOriginalUsers() ([]models.User, []rawUser) {
	password := "12345678"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		panic(fmt.Errorf("failed to hash password: %w", err))
	}
	hashedPwdStr := string(hashedPassword)

	// 4 Akun Sistem + 10 Akun Pendamping Pimpinan Resmi
	systemAndOperatorUsers := []models.User{
		{
			Name:         "Super Admin",
			Email:        "superadmin",
			Password:     hashedPwdStr,
			Role:         "super_admin",
			DemoPassword: password,
			NomorHP:      "081200000000",
		},
		{
			Name:         "Kasubag",
			Email:        "kasubag",
			Password:     hashedPwdStr,
			Role:         "kasubag",
			DemoPassword: password,
			NomorHP:      "081200000002",
		},
		{
			Name:         "Tim Keuangan",
			Email:        "keuangan",
			Password:     hashedPwdStr,
			Role:         "tim_keuangan",
			DemoPassword: password,
			NomorHP:      "081200000003",
		},
		{
			Name:         "katon sarwoadji",
			Email:        "katon",
			Password:     hashedPwdStr,
			Role:         "staf",
			DemoPassword: password,
			NomorHP:      "081200000004",
		},
		{Name: "Pendamping Sekjen", Email: "pendampingsekjen", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-001", Jabatan: "Pelaksana Biro Umum", TingkatBiaya: "C"},
		{Name: "Pendamping Sahli 1 (Aris Wahyudi)", Email: "pendampingsahli1", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-002", Jabatan: "Pelaksana Biro Umum", TingkatBiaya: "C"},
		{Name: "Pendamping Sahli 2 (Estiarty Haryani)", Email: "pendampingsahli2", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-003", Jabatan: "Pelaksana Biro Umum", TingkatBiaya: "C"},
		{Name: "Pendamping Sahli 3 (Agung Nur Rohmad)", Email: "pendampingsahli3", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-004", Jabatan: "Pelaksana Biro Umum", TingkatBiaya: "C"},
		{Name: "Pendamping Sahli 4 (Agus Triyono)", Email: "pendampingsahli4", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-005", Jabatan: "Pelaksana Biro Umum", TingkatBiaya: "C"},
		{Name: "Pendamping Stafsus 1 (Herry Nugraha)", Email: "pendampingstafsus1", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-006", Jabatan: "Sespri Stafsus", TingkatBiaya: "C"},
		{Name: "Pendamping Stafsus 2 (Sukro Wahab)", Email: "pendampingstafsus2", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-007", Jabatan: "Sespri Stafsus", TingkatBiaya: "C"},
		{Name: "Pendamping Stafsus 3 (Firmanuddin)", Email: "pendampingstafsus3", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-008", Jabatan: "Sespri Stafsus", TingkatBiaya: "C"},
		{Name: "Pendamping Stafsus 4 (Muhammad Arfian)", Email: "pendampingstafsus4", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-009", Jabatan: "Sespri Stafsus", TingkatBiaya: "C"},
		{Name: "Pendamping Stafsus 5 (Indra)", Email: "pendampingstafsus5", Password: hashedPwdStr, Role: "protokol", DemoPassword: password, TelegramID: "TUS-010", Jabatan: "Sespri Stafsus", TingkatBiaya: "C"},
	}

	// 68 Data Pegawai Resmi (Data Pegawai TUS)
	pegawaiData := []rawUser{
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
	return systemAndOperatorUsers, pegawaiData
}

func Seed(db *sql.DB, rdb *redis.Client) {
	log.Println("Starting Database Seeding...")

	allowCleanup := os.Getenv("ALLOW_CLEANUP") == "true"

	if allowCleanup {
		log.Println("DEVELOPMENT MODE: Cleaning up transaction data...")
		tables := []string{"travel_reports", "travel_costs", "travel_locations", "travel_records"}
		for _, table := range tables {
			_, err := db.Exec(fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
			if err != nil {
				log.Printf("Warning: failed to truncate %s: %v", table, err)
			}
		}

		log.Println("DEVELOPMENT MODE: Cleaning up old users with @kemnaker.go.id...")
		_, err := db.Exec("DELETE FROM users WHERE email LIKE '%@kemnaker.go.id'")
		if err != nil {
			log.Printf("Warning: failed to delete old users: %v", err)
		}
	} else {
		log.Println("PRODUCTION/SAFE MODE: Skipping data cleanup. Only upserting records.")
	}

	adminUsers, pegawaiData := getOriginalUsers()
	userRepo := user.NewRepository(db)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		seedProvincesAndRates(db)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		seedUsers(userRepo, adminUsers, pegawaiData)
		seedPimpinanAndPendamping(db)
	}()

	wg.Wait()

	if rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		for _, key := range []string{"demo_users"} {
			if err := rdb.Del(ctx, key).Err(); err != nil {
				log.Printf("Failed to clear %s cache: %v", key, err)
			}
		}

		for _, pattern := range []string{"users:*", "pimpinan:*"} {
			iter := rdb.Scan(ctx, 0, pattern, 0).Iterator()
			for iter.Next(ctx) {
				if err := rdb.Del(ctx, iter.Val()).Err(); err != nil {
					log.Printf("Failed to clear cache key %s: %v", iter.Val(), err)
				}
			}
		}

		log.Println("Redis cache cleared after seeding.")
	}

	log.Println("Database Seeding Completed Successfully.")
}

func seedProvincesAndRates(db *sql.DB) {
	log.Println("Seeding Provinces and SBM Rates...")

	provinces := []struct {
		Name      string
		Code      string
		LuarKota  float64
		DalamKota float64
		Diklat    float64
	}{
		{"Aceh", "01", 360000, 140000, 110000},
		{"Sumatra Utara", "02", 370000, 150000, 110000},
		{"Riau", "03", 370000, 150000, 110000},
		{"Kepulauan Riau", "04", 370000, 150000, 110000},
		{"Jambi", "05", 370000, 150000, 110000},
		{"Sumatra Barat", "06", 380000, 150000, 110000},
		{"Sumatra Selatan", "07", 380000, 150000, 110000},
		{"Lampung", "08", 380000, 150000, 110000},
		{"Bengkulu", "09", 380000, 150000, 110000},
		{"Bangka Belitung", "10", 410000, 160000, 120000},
		{"Banten", "11", 370000, 150000, 110000},
		{"Jawa Barat", "12", 430000, 170000, 130000},
		{"DKI Jakarta", "13", 530000, 210000, 160000},
		{"Jawa Tengah", "14", 370000, 150000, 110000},
		{"DI Yogyakarta", "15", 420000, 170000, 130000},
		{"Jawa Timur", "16", 410000, 160000, 120000},
		{"Bali", "17", 480000, 190000, 140000},
		{"Nusa Tenggara Barat", "18", 440000, 180000, 130000},
		{"Nusa Tenggara Timur", "19", 430000, 170000, 130000},
		{"Kalimantan Barat", "20", 380000, 150000, 110000},
		{"Kalimantan Tengah", "21", 360000, 140000, 110000},
		{"Kalimantan Selatan", "22", 380000, 150000, 110000},
		{"Kalimantan Timur", "23", 430000, 170000, 130000},
		{"Kalimantan Utara", "24", 430000, 170000, 130000},
		{"Sulawesi Utara", "25", 370000, 150000, 110000},
		{"Gorontalo", "26", 370000, 150000, 110000},
		{"Sulawesi Barat", "27", 410000, 160000, 120000},
		{"Sulawesi Selatan", "28", 430000, 170000, 130000},
		{"Sulawesi Tengah", "29", 370000, 150000, 110000},
		{"Sulawesi Tenggara", "30", 380000, 150000, 110000},
		{"Maluku", "31", 380000, 150000, 110000},
		{"Maluku Utara", "32", 430000, 170000, 130000},
		{"Papua", "33", 580000, 230000, 170000},
		{"Papua Barat", "34", 480000, 190000, 140000},
		{"Papua Barat Daya", "35", 480000, 190000, 140000},
		{"Papua Tengah", "36", 580000, 230000, 170000},
		{"Papua Selatan", "37", 580000, 230000, 170000},
		{"Papua Pegunungan", "38", 580000, 230000, 170000},
	}

	for _, p := range provinces {
		var provinceID uuid.UUID
		err := db.QueryRow("SELECT id FROM provinces WHERE name = $1", p.Name).Scan(&provinceID)
		if err != nil {
			if err == sql.ErrNoRows {
				provinceID = uuid.New()
				_, err = db.Exec("INSERT INTO provinces (id, name, code) VALUES ($1, $2, $3)", provinceID, p.Name, p.Code)
				if err != nil {
					log.Printf("Failed to insert province %s: %v", p.Name, err)
					continue
				}
			} else {
				log.Printf("Error querying province %s: %v", p.Name, err)
				continue
			}
		} else {
			_, err = db.Exec("UPDATE provinces SET code = $1 WHERE id = $2", p.Code, provinceID)
			if err != nil {
				log.Printf("Failed to update province code %s: %v", p.Name, err)
			}
		}

		year := 2025
		var sbmID uuid.UUID
		err = db.QueryRow("SELECT id FROM sbm_rates WHERE province_id = $1 AND year = $2", provinceID, year).Scan(&sbmID)
		if err != nil {
			if err == sql.ErrNoRows {
				_, err = db.Exec(`
					INSERT INTO sbm_rates (
						id, province_id, year, fullboard_rate, fullhalf_rate, outside_city_rate, inside_city_rate, diklat_rate, hotel_echelon1, hotel_echelon2, hotel_echelon3, hotel_echelon4, hotel_staff, taxi_rate
					) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
					uuid.New(), provinceID, year, p.LuarKota*0.4, p.LuarKota*0.6, p.LuarKota, p.DalamKota, p.Diklat, p.LuarKota*10, p.LuarKota*5, p.LuarKota*3, p.LuarKota*2.5, p.LuarKota*2, 150000,
				)
				if err != nil {
					log.Printf("Failed to insert SBM rate for %s: %v", p.Name, err)
				}
			}
		} else {
			_, err = db.Exec(`
				UPDATE sbm_rates SET 
					fullboard_rate=$1, fullhalf_rate=$2, outside_city_rate=$3, inside_city_rate=$4, diklat_rate=$5, hotel_echelon1=$6, hotel_echelon2=$7, hotel_echelon3=$8, hotel_echelon4=$9, hotel_staff=$10, taxi_rate=$11
				WHERE id = $12`,
				p.LuarKota*0.4, p.LuarKota*0.6, p.LuarKota, p.DalamKota, p.Diklat, p.LuarKota*10, p.LuarKota*5, p.LuarKota*3, p.LuarKota*2.5, p.LuarKota*2, 150000, sbmID,
			)
			if err != nil {
				log.Printf("Failed to update SBM rate for %s: %v", p.Name, err)
			}
		}
	}
}

func seedUsers(userRepo user.Repository, adminUsers []models.User, pegawaiData []rawUser) {
	log.Println("Seeding Official TUS Users...")
	password := "12345678"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		panic(fmt.Errorf("failed to hash password: %w", err))
	}
	hashedPwdStr := string(hashedPassword)

	usedUsernames := map[string]bool{}
	for _, u := range adminUsers {
		usedUsernames[u.Email] = true
		upsertUser(userRepo, u)
	}

	for _, raw := range pegawaiData {
		uname := raw.Username
		if uname == "" {
			uname = slugUsername(raw.Name)
		}
		base := uname
		suffix := 2
		for usedUsernames[uname] {
			uname = fmt.Sprintf("%s%d", base, suffix)
			suffix++
		}
		usedUsernames[uname] = true

		role := raw.Role
		if role == "" {
			role = "protokol"
		}

		u := models.User{
			Name:         raw.Name,
			Email:        uname,
			Password:     hashedPwdStr,
			Role:         role,
			DemoPassword: password,
			TelegramID:   fmt.Sprintf("TUS-%03d", 10+raw.No),
			Jabatan:      raw.Jabatan,
			Pangkat:      raw.Pangkat,
			Golongan:     formatGolongan(raw.Golongan),
			TingkatBiaya: raw.TingkatBiaya,
			NIP:          raw.NIP,
		}
		upsertUser(userRepo, u)
	}
}

func upsertUser(userRepo user.Repository, u models.User) {
	existing, err := userRepo.GetUserByEmail(u.Email)
	if err != nil || existing == nil {
		if err := userRepo.CreateUser(&u); err != nil {
			log.Printf("Failed to create user %s: %v", u.Email, err)
		} else {
			log.Printf("Created user: %s", u.Email)
		}
	} else {
		u.ID = existing.ID
		u.Password = existing.Password
		if existing.NomorHP != "" && u.NomorHP == "" {
			u.NomorHP = existing.NomorHP
		}
		if existing.TelegramID != "" {
			u.TelegramID = existing.TelegramID
		}
		if err := userRepo.UpdateUser(&u); err != nil {
			log.Printf("Failed to update user %s: %v", u.Email, err)
		}
	}
}

func seedPimpinanAndPendamping(db *sql.DB) {
	var existingCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pimpinan`).Scan(&existingCount); err != nil || existingCount > 0 {
		return
	}

	pimpinanSpecs := []pimpinanSpec{
		{
			ID: "11111111-1111-1111-1111-111111111101", Nama: "Dr. Cris Kuntadi, S.E., M.M.", Jabatan: "Sekretaris Jenderal",
			Username: "pendampingsekjen", JabatanPendamping: "Pelaksana Biro Umum",
			Pendampings: []pendampingSpec{
				{"Muhammad Naufal Zul Hazmi", "Teknisi Sarana dan Prasarana", "20000801 202502 1 002"},
				{"Haidar Ma'ruf Azis", "Pelaksana Biro Umum", "-"},
				{"Rahmat Hidayat", "Driver Sekjen", "-"},
			},
		},
		{
			ID: "11111111-1111-1111-1111-111111111110", Nama: "Drs. Aris Wahyudi", Jabatan: "Staf Ahli Menteri Bidang Ekonomi Ketenagakerjaan",
			Username: "pendampingsahli1", JabatanPendamping: "Pelaksana Biro Umum",
			Pendampings: []pendampingSpec{
				{"Denny Kurniawan", "Driver Sahli Pak Aris", "-"},
				{"Rabbani D.M. Saragih", "Pelaksana Biro Umum", "-"},
			},
		},
		{
			ID: "11111111-1111-1111-1111-111111111108", Nama: "Estiarty Haryani, S.Pt., M.T.", Jabatan: "Staf Ahli Menteri Bidang Hubungan Antar Lembaga",
			Username: "pendampingsahli2", JabatanPendamping: "Penata Layanan Operasional",
			Pendampings: []pendampingSpec{
				{"Ida Ayu Ketut Setianingsih", "Penata Layanan Operasional", "19970225 202521 2 011"},
				{"Anjani Listyaningsih", "Penata Layanan Operasional", "19880619 202521 2 013"},
			},
		},
		{
			ID: "11111111-1111-1111-1111-111111111107", Nama: "Agung Nur Rohmad, S.T., M.M.", Jabatan: "Staf Ahli Menteri Bidang Hubungan Internasional",
			Username: "pendampingsahli3", JabatanPendamping: "Pelaksana Biro Umum",
			Pendampings: []pendampingSpec{
				{"Rifqotur Rohmah", "Pelaksana Biro Umum", "-"},
			},
		},
		{
			ID: "11111111-1111-1111-1111-111111111109", Nama: "Dr. Agus Triyono, S.Si., M.Kes.", Jabatan: "Staf Ahli Menteri Bidang Sosial, Politik, dan Kebijakan Publik",
			Username: "pendampingsahli4", JabatanPendamping: "Pelaksana Biro Umum",
			Pendampings: []pendampingSpec{
				{"Adhi Ardiansyah", "Pelaksana Biro Umum", "-"},
			},
		},
		{
			ID: "11111111-1111-1111-1111-111111111105", Nama: "Dr. Ir. Herry Nugraha, S.Si., M.M., MPP", Jabatan: "Staf Khusus Menteri",
			Username: "pendampingstafsus1", JabatanPendamping: "Sespri Stafsus Pak Herry",
			Pendampings: []pendampingSpec{
				{"Muhammad Farras Fadhillah", "Sespri Stafsus Pak Herry", "-"},
				{"Achmad Suryana", "Pramu Pimpinan", "-"},
			},
		},
		{
			ID: "11111111-1111-1111-1111-111111111106", Nama: "Prof. Dr. Sukro Wahab, M.Si", Jabatan: "Staf Khusus Menteri",
			Username: "pendampingstafsus2", JabatanPendamping: "Sespri Stafsus Pak Sukro",
			Pendampings: []pendampingSpec{
				{"Nizar", "Sespri Stafsus Pak Sukro", "-"},
				{"Karlina Nur Azizah", "Sespri Stafsus Pak Sukro", "-"},
				{"Cecep Rahman Hakim", "Sespri Stafsus Pak Sukro", "-"},
				{"El Badri", "Driver Stafsus Pak Sukro", "-"},
			},
		},
		{
			ID: "11111111-1111-1111-1111-111111111102", Nama: "Firmanuddin, SE., Ak., CA., CGCAE., IIAP.", Jabatan: "Staf Khusus Menteri",
			Username: "pendampingstafsus3", JabatanPendamping: "Sespri Stafsus Pak Firman",
			Pendampings: []pendampingSpec{
				{"Fadhil Mustaqim", "Sespri Stafsus Pak Firman", "-"},
				{"Ridho Fisabilillah", "Sespri Stafsus Pak Firman", "-"},
				{"Sukaryadi", "Driver Stafsus Pak Firman", "-"},
			},
		},
		{
			ID: "11111111-1111-1111-1111-111111111104", Nama: "Muhammad Arfian, MBA.", Jabatan: "Staf Khusus Menteri",
			Username: "pendampingstafsus4", JabatanPendamping: "Sespri Stafsus Pak Arfian",
			Pendampings: []pendampingSpec{
				{"Ibrahim Muhammad Dhiyaulhaq", "Sespri Stafsus Pak Arfian", "-"},
				{"Dewo Yigisworo", "Driver Stafsus Pak Arfin", "-"},
			},
		},
		{
			ID: "11111111-1111-1111-1111-111111111103", Nama: "Indra, S.H., M.H.", Jabatan: "Staf Khusus Menteri",
			Username: "pendampingstafsus5", JabatanPendamping: "Sespri Stafsus Pak Indra",
			Pendampings: []pendampingSpec{
				{"Rizki Alif Ramadhan", "Sespri Stafsus Pak Indra", "-"},
				{"Sahmon", "Driver Stafsus Pak Indra", "-"},
			},
		},
	}

	for _, ps := range pimpinanSpecs {
		if _, err := db.Exec(`
			INSERT INTO pimpinan (id, nama, jabatan, username, jabatan_pendamping, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
			ON CONFLICT (id) DO NOTHING
		`, ps.ID, ps.Nama, ps.Jabatan, ps.Username, ps.JabatanPendamping); err != nil {
			log.Printf("Warning insert pimpinan %s: %v", ps.Nama, err)
			continue
		}
		for _, pd := range ps.Pendampings {
			_, _ = db.Exec(`
				INSERT INTO pimpinan_pendamping (id, pimpinan_id, nama, jabatan, nip, created_at, updated_at)
				VALUES (gen_random_uuid(), $1, $2, $3, $4, NOW(), NOW())
			`, ps.ID, pd.Nama, pd.Jabatan, pd.NIP)
		}
	}
}
