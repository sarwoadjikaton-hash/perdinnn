package record

import (
	"strings"
)

type PimpinanInfo struct {
	Nama       string
	Jabatan    string
	Pendamping []string
}

// 10 Pimpinan resmi dan pendampingnya sesuai Data Pegawai TUS
var pimpinanCatalog = []PimpinanInfo{
	{
		Nama:       "Dr. Cris Kuntadi, S.E., M.M.",
		Jabatan:    "Sekretaris Jenderal",
		Pendamping: []string{"Muhammad Naufal Zul Hazmi", "Haidar Ma'ruf Azis", "Rahmat Hidayat"},
	},
	{
		Nama:       "Drs. Aris Wahyudi",
		Jabatan:    "Staf Ahli Menteri Bidang Ekonomi Ketenagakerjaan",
		Pendamping: []string{"Denny Kurniawan", "Rabbani D.M. Saragih"},
	},
	{
		Nama:       "Estiarty Haryani, S.Pt., M.T.",
		Jabatan:    "Staf Ahli Menteri Bidang Hubungan Antar Lembaga",
		Pendamping: []string{"Ida Ayu Ketut Setianingsih", "Anjani Listyaningsih"},
	},
	{
		Nama:       "Agung Nur Rohmad, S.T., M.M.",
		Jabatan:    "Staf Ahli Menteri Bidang Hubungan Internasional",
		Pendamping: []string{"Rifqotur Rohmah"},
	},
	{
		Nama:       "Dr. Agus Triyono, S.Si., M.Kes.",
		Jabatan:    "Staf Ahli Menteri Bidang Sosial, Politik, dan Kebijakan Publik",
		Pendamping: []string{"Adhi Ardiansyah"},
	},
	{
		Nama:       "Dr. Ir. Herry Nugraha, S.Si., M.M., MPP",
		Jabatan:    "Staf Khusus Menteri",
		Pendamping: []string{"Muhammad Farras Fadhillah", "Achmad Suryana"},
	},
	{
		Nama:       "Prof. Dr. Sukro Wahab, M.Si",
		Jabatan:    "Staf Khusus Menteri",
		Pendamping: []string{"Nizar", "Karlina Nur Azizah", "Cecep Rahman Hakim", "El Badri"},
	},
	{
		Nama:       "Firmanuddin, SE., Ak., CA., CGCAE., IIAP.",
		Jabatan:    "Staf Khusus Menteri",
		Pendamping: []string{"Fadhil Mustaqim", "Ridho Fisabilillah", "Sukaryadi"},
	},
	{
		Nama:       "Muhammad Arfian, MBA.",
		Jabatan:    "Staf Khusus Menteri",
		Pendamping: []string{"Ibrahim Muhammad Dhiyaulhaq", "Dewo Yigisworo"},
	},
	{
		Nama:       "Indra, S.H., M.H.",
		Jabatan:    "Staf Khusus Menteri",
		Pendamping: []string{"Rizki Alif Ramadhan", "Sahmon"},
	},
}

var pimpinanAliases = map[string]int{
	"cris kuntadi": 0,
	"aris wahyudi": 1,
	"estiarty":     2,
	"esty":         2,
	"agung":        3,
	"agus":         4,
	"herry":        5,
	"sukro wahab":  6,
	"firmanuddin":  7,
	"arfian":       8,
	"indra":        9,
}

// GetPimpinanCatalog returns a copy of the official 10 pimpinan catalog.
func GetPimpinanCatalog() []PimpinanInfo {
	res := make([]PimpinanInfo, len(pimpinanCatalog))
	copy(res, pimpinanCatalog)
	return res
}

// ExtractPimpinan returns the PimpinanInfo matching the stakeholder string.
func ExtractPimpinan(stakeholder string) PimpinanInfo {
	sLower := strings.ToLower(strings.TrimSpace(stakeholder))
	for _, p := range pimpinanCatalog {
		if strings.Contains(sLower, strings.ToLower(p.Nama)) {
			return p
		}
	}
	for alias, idx := range pimpinanAliases {
		if strings.Contains(sLower, alias) && idx < len(pimpinanCatalog) {
			return pimpinanCatalog[idx]
		}
	}

	// Fallback parsing "Nama (Jabatan)"
	if idxOpen := strings.Index(stakeholder, "("); idxOpen != -1 {
		if idxClose := strings.LastIndex(stakeholder, ")"); idxClose > idxOpen {
			nama := strings.TrimSpace(stakeholder[:idxOpen])
			jabatan := strings.TrimSpace(stakeholder[idxOpen+1 : idxClose])
			return PimpinanInfo{
				Nama:    nama,
				Jabatan: jabatan,
			}
		}
	}

	trimmed := strings.TrimSpace(stakeholder)
	if trimmed == "" {
		trimmed = "Pimpinan"
	}
	return PimpinanInfo{
		Nama:    trimmed,
		Jabatan: "Pimpinan",
	}
}
