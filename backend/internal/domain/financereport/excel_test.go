package financereport

import (
	"bytes"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func sampleReport() *ReportResponse {
	spmDate := time.Date(2024, 12, 12, 0, 0, 0, 0, time.UTC)
	stDate := time.Date(2024, 11, 21, 0, 0, 0, 0, time.UTC)
	start := time.Date(2024, 11, 22, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 11, 24, 0, 0, 0, 0, time.UTC)

	return &ReportResponse{
		Rows: []Row{
			{
				No:                 1,
				SPMNumber:          "011/878",
				SPMDate:            &spmDate,
				DRPPNumber:         "DRPP-01",
				STNumber:           "2141",
				STDate:             &stDate,
				TaskDescription:    "Dalam rangka memberikan kuliah umum di ITS Surabaya",
				EmployeeName:       "Anwar Sanusi",
				EmployeeNIP:        "196811171994031003",
				EmployeeGol:        "IV",
				EmployeePosition:   "Sekretaris Jenderal",
				OriginCity:         "Jakarta",
				DestinationCity:    "Surabaya",
				StartDate:          start,
				EndDate:            end,
				DurationDays:       3,
				TransportCarrier:   "batik air - pelitaair",
				HotelName:          "-",
				TaxiAmount:         6900000,
				DepartureDate:      start,
				TicketGoPrice:      2914680,
				TicketGoNumber:     "9902155771440",
				ReturnDate:         end,
				TicketBackPrice:    1672950,
				TicketBackNumber:   "3003827397",
				Hotel30Nights:      2,
				Hotel30BaseRate:    4449000,
				DailyAllowanceRate: 410000,
				RepresentationRate: 200000,
				RepresentationDays: 3,
			},
		},
	}
}

func TestGenerateExcelSingleSheet(t *testing.T) {
	data, err := GenerateExcel(sampleReport(), ExportOptions{
		Layout:     "single",
		Satker:     "Sekretariat Jenderal",
		KodeSatker: "451001",
	})
	if err != nil {
		t.Fatalf("GenerateExcel single failed: %v", err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) != 1 || sheets[0] != "Laporan Keuangan" {
		t.Fatalf("unexpected sheets: %v", sheets)
	}

	// Verify column numbers 1..42 in row 8
	c1, _ := f.GetCellValue("Laporan Keuangan", "A8")
	c18, _ := f.GetCellValue("Laporan Keuangan", "R8")
	c19, _ := f.GetCellValue("Laporan Keuangan", "S8")
	c42, _ := f.GetCellValue("Laporan Keuangan", "AP8")
	if c1 != "1" || c18 != "18" || c19 != "19" || c42 != "42" {
		t.Fatalf("unexpected column numbers: 1=%s 18=%s 19=%s 42=%s", c1, c18, c19, c42)
	}

	// Verify formulas exist in row 9 (col 39 = AM9)
	formula, err := f.GetCellFormula("Laporan Keuangan", "AM9")
	if err != nil || formula == "" {
		t.Fatalf("expected formula in AM9, got %q (err=%v)", formula, err)
	}
}

func TestGenerateExcelSplitSheets(t *testing.T) {
	data, err := GenerateExcel(sampleReport(), ExportOptions{
		Layout:     "split",
		Satker:     "Sekretariat Jenderal",
		KodeSatker: "451001",
	})
	if err != nil {
		t.Fatalf("GenerateExcel split failed: %v", err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) != 2 || sheets[0] != "Lampiran 1" || sheets[1] != "Lampiran 2" {
		t.Fatalf("unexpected sheets: %v", sheets)
	}

	c1, _ := f.GetCellValue("Lampiran 1", "A8")
	c18, _ := f.GetCellValue("Lampiran 1", "R8")
	c19, _ := f.GetCellValue("Lampiran 2", "A8")
	c42, _ := f.GetCellValue("Lampiran 2", "X8")
	if c1 != "1" || c18 != "18" || c19 != "19" || c42 != "42" {
		t.Fatalf("unexpected column numbers in split sheets: 1=%s 18=%s 19=%s 42=%s", c1, c18, c19, c42)
	}

	// Cross-sheet formula in Lampiran 2 Uang Harian Jumlah (P9)
	formula, err := f.GetCellFormula("Lampiran 2", "P9")
	if err != nil || formula != "O9*'Lampiran 1'!P9" {
		t.Fatalf("unexpected cross-sheet formula in Lampiran 2 P9: %q (err=%v)", formula, err)
	}
}
