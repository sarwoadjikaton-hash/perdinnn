package financereport

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

var idMonths = []string{
	"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

func formatIDDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return fmt.Sprintf("%d %s %d", t.Day(), idMonths[int(t.Month())], t.Year())
}

func formatOptionalIDDate(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return formatIDDate(*t)
}

func colName(idx int) string {
	name, _ := excelize.ColumnNumberToName(idx)
	return name
}

func cellRef(colIdx, row int) string {
	return fmt.Sprintf("%s%d", colName(colIdx), row)
}

type excelStyles struct {
	metaLabel  int
	metaValue  int
	header     int
	colNum     int
	textLeft   int
	textCenter int
	numInt     int
	numMoney   int
	totalLabel int
	totalMoney int
}

func buildStyles(f *excelize.File) (*excelStyles, error) {
	thinBorder := []excelize.Border{
		{Type: "left", Color: "334155", Style: 1},
		{Type: "right", Color: "334155", Style: 1},
		{Type: "top", Color: "334155", Style: 1},
		{Type: "bottom", Color: "334155", Style: 1},
	}

	metaLabel, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Family: "Calibri", Color: "0F172A"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E2E8F0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "left"},
	})
	if err != nil {
		return nil, err
	}

	metaValue, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: false, Size: 10, Family: "Calibri", Color: "0F172A"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E2E8F0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "left"},
	})
	if err != nil {
		return nil, err
	}

	header, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Family: "Calibri", Color: "0F172A"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F1F5F9"}, Pattern: 1},
		Border:    thinBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	if err != nil {
		return nil, err
	}

	colNum, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8, Family: "Calibri", Color: "334155"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"E2E8F0"}, Pattern: 1},
		Border:    thinBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}

	textLeft, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Family: "Calibri", Color: "0F172A"},
		Border:    thinBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	if err != nil {
		return nil, err
	}

	textCenter, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Family: "Calibri", Color: "0F172A"},
		Border:    thinBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	if err != nil {
		return nil, err
	}

	numInt, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9, Family: "Calibri", Color: "0F172A"},
		Border:    thinBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0;(#,##0);\"-\""),
	})
	if err != nil {
		return nil, err
	}

	numMoney, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 9, Family: "Calibri", Color: "0F172A"},
		Border:       thinBorder,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00;(#,##0.00);\"-\""),
	})
	if err != nil {
		return nil, err
	}

	totalLabel, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 9, Family: "Calibri", Color: "0F172A"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"DBEAFE"}, Pattern: 1},
		Border:    thinBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}

	totalMoney, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 9, Family: "Calibri", Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"DBEAFE"}, Pattern: 1},
		Border:       thinBorder,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		CustomNumFmt: strPtr("#,##0.00;(#,##0.00);\"-\""),
	})
	if err != nil {
		return nil, err
	}

	return &excelStyles{
		metaLabel:  metaLabel,
		metaValue:  metaValue,
		header:     header,
		colNum:     colNum,
		textLeft:   textLeft,
		textCenter: textCenter,
		numInt:     numInt,
		numMoney:   numMoney,
		totalLabel: totalLabel,
		totalMoney: totalMoney,
	}, nil
}

func strPtr(s string) *string { return &s }

func writeLampiran1Header(f *excelize.File, sheet string, styles *excelStyles, satker, kodeSatker string) {
	// Top Satker info matching Kemnaker printed format
	_ = f.SetCellValue(sheet, "F1", "Satker")
	_ = f.SetCellValue(sheet, "G1", ": "+satker)
	_ = f.MergeCell(sheet, "G1", "I1")
	_ = f.SetCellStyle(sheet, "F1", "F1", styles.metaLabel)
	_ = f.SetCellStyle(sheet, "G1", "I1", styles.metaValue)

	_ = f.SetCellValue(sheet, "F2", "Kode Satker")
	_ = f.SetCellValue(sheet, "G2", ": "+kodeSatker)
	_ = f.MergeCell(sheet, "G2", "I2")
	_ = f.SetCellStyle(sheet, "F2", "F2", styles.metaLabel)
	_ = f.SetCellStyle(sheet, "G2", "I2", styles.metaValue)

	// Row 4: Group banner
	_ = f.MergeCell(sheet, "A4", "R4")
	_ = f.SetCellValue(sheet, "A4", "Rincian Pelaksanaan Perjalanan Dinas")

	// Rows 5-7: Individual headers
	singleCols := []struct {
		col   int
		label string
	}{
		{1, "No"},
		{2, "Nomor SPM"},
		{3, "Tanggal SPM"},
		{4, "Nomor DRPP"},
		{5, "Nomor ST"},
		{6, "Tanggal ST"},
		{7, "Uraian Tugas dalam ST"},
		{8, "Nama Lengkap (Tanpa Gelar)"},
		{9, "NIP"},
		{10, "Gol"},
		{11, "Jabatan"},
		{14, "Tanggal Mulai"},
		{15, "Tanggal Selesai"},
		{16, "Lama Penugasan (Hari)"},
		{17, "Sarana Transportasi\n(Nama Maskapai/KA/Kapal Laut/Mobil)"},
		{18, "Nama Hotel/Penginapan"},
	}

	for _, sc := range singleCols {
		c := colName(sc.col)
		_ = f.MergeCell(sheet, fmt.Sprintf("%s5", c), fmt.Sprintf("%s7", c))
		_ = f.SetCellValue(sheet, fmt.Sprintf("%s5", c), sc.label)
	}

	// Tujuan (Col 12-13)
	_ = f.MergeCell(sheet, "L5", "M5")
	_ = f.SetCellValue(sheet, "L5", "Tujuan")
	_ = f.MergeCell(sheet, "L6", "L7")
	_ = f.SetCellValue(sheet, "L6", "Dari")
	_ = f.MergeCell(sheet, "M6", "M7")
	_ = f.SetCellValue(sheet, "M6", "Ke")

	_ = f.SetCellStyle(sheet, "A4", "R7", styles.header)

	// Row 8: Column numbers 1..18
	for i := 1; i <= 18; i++ {
		_ = f.SetCellValue(sheet, cellRef(i, 8), i)
	}
	_ = f.SetCellStyle(sheet, "A8", "R8", styles.colNum)

	widths := map[int]float64{
		1: 6, 2: 14, 3: 17, 4: 14, 5: 14, 6: 17, 7: 34,
		8: 24, 9: 21, 10: 7, 11: 24, 12: 13, 13: 16,
		14: 17, 15: 17, 16: 11, 17: 22, 18: 22,
	}
	for c, w := range widths {
		_ = f.SetColWidth(sheet, colName(c), colName(c), w)
	}
}

func writeLampiran2Header(f *excelize.File, sheet string, styles *excelStyles, offset int, satker, kodeSatker string) {
	c := func(rel int) string { return colName(offset + rel) }

	if offset == 0 {
		_ = f.SetCellValue(sheet, "A1", "Satker")
		_ = f.SetCellValue(sheet, "B1", ": "+satker)
		_ = f.MergeCell(sheet, "B1", "E1")
		_ = f.SetCellStyle(sheet, "A1", "A1", styles.metaLabel)
		_ = f.SetCellStyle(sheet, "B1", "E1", styles.metaValue)

		_ = f.SetCellValue(sheet, "A2", "Kode Satker")
		_ = f.SetCellValue(sheet, "B2", ": "+kodeSatker)
		_ = f.MergeCell(sheet, "B2", "E2")
		_ = f.SetCellStyle(sheet, "A2", "A2", styles.metaLabel)
		_ = f.SetCellStyle(sheet, "B2", "E2", styles.metaValue)
	}

	// Row 4
	_ = f.MergeCell(sheet, c(1)+"4", c(21)+"4")
	_ = f.SetCellValue(sheet, c(1)+"4", "Rincian SPPD yang dibayarkan")

	_ = f.MergeCell(sheet, c(22)+"4", c(22)+"7")
	_ = f.SetCellValue(sheet, c(22)+"4", "Total Dana Diterima")

	_ = f.MergeCell(sheet, c(23)+"4", c(24)+"5")
	_ = f.SetCellValue(sheet, c(23)+"4", "Pengembalian")

	// Row 5
	_ = f.MergeCell(sheet, c(1)+"5", c(8)+"6")
	_ = f.SetCellValue(sheet, c(1)+"5", "Transportasi (Rp)")

	_ = f.MergeCell(sheet, c(9)+"5", c(14)+"5")
	_ = f.SetCellValue(sheet, c(9)+"5", "Uang Penginapan")

	_ = f.MergeCell(sheet, c(15)+"5", c(16)+"6")
	_ = f.SetCellValue(sheet, c(15)+"5", "Uang Harian")

	_ = f.MergeCell(sheet, c(17)+"5", c(18)+"6")
	_ = f.SetCellValue(sheet, c(17)+"5", "Uang Representasi")

	_ = f.MergeCell(sheet, c(19)+"5", c(20)+"6")
	_ = f.SetCellValue(sheet, c(19)+"5", "Biaya Perjalanan Dinas Lainnya (bila ada)")

	_ = f.MergeCell(sheet, c(21)+"5", c(21)+"7")
	_ = f.SetCellValue(sheet, c(21)+"5", "Total Dana yang Dipertanggungjawabkan (Rp)")

	// Row 6
	_ = f.MergeCell(sheet, c(9)+"6", c(11)+"6")
	_ = f.SetCellValue(sheet, c(9)+"6", "Tarif Menginap")

	_ = f.MergeCell(sheet, c(12)+"6", c(14)+"6")
	_ = f.SetCellValue(sheet, c(12)+"6", "Tarif 30%")

	_ = f.MergeCell(sheet, c(23)+"6", c(23)+"7")
	_ = f.SetCellValue(sheet, c(23)+"6", "Tgl setor")

	_ = f.MergeCell(sheet, c(24)+"6", c(24)+"7")
	_ = f.SetCellValue(sheet, c(24)+"6", "Jumlah")

	// Row 7 leaf headers (rel 1..20 -> col 19..38)
	leaves := []struct {
		rel   int
		label string
	}{
		{1, "Taksi (PP)"},
		{2, "Tanggal Berangkat"},
		{3, "Harga Tiket (Rp)"},
		{4, "Nomor Tiket Pesawat/KA"},
		{5, "Tanggal Pulang"},
		{6, "Harga Tiket (Rp)"},
		{7, "Nomor Tiket Pesawat/KA"},
		{8, "Jumlah (Rp)"},
		{9, "Tarif/Satuan (Rp)"},
		{10, "Jumlah Hari Malam"},
		{11, "Jumlah (Rp)"},
		{12, "Jumlah Hari Malam"},
		{13, "Jumlah (Rp)"},
		{14, "Biaya 30% (Rp)"},
		{15, "Satuan (Rp)"},
		{16, "Jumlah (Rp)"},
		{17, "Satuan (Rp)"},
		{18, "Jumlah (Rp)"},
		{19, "Keterangan"},
		{20, "Jumlah"},
	}
	for _, lf := range leaves {
		_ = f.SetCellValue(sheet, c(lf.rel)+"7", lf.label)
	}

	_ = f.SetCellStyle(sheet, c(1)+"4", c(24)+"7", styles.header)

	// Row 8: Column numbers 19..42
	for rel := 1; rel <= 24; rel++ {
		_ = f.SetCellValue(sheet, cellRef(offset+rel, 8), 18+rel)
	}
	_ = f.SetCellStyle(sheet, c(1)+"8", c(24)+"8", styles.colNum)

	widths := map[int]float64{
		1: 15, 2: 17, 3: 15, 4: 19, 5: 17, 6: 15, 7: 19, 8: 16,
		9: 15, 10: 10, 11: 15, 12: 10, 13: 15, 14: 15,
		15: 15, 16: 16, 17: 15, 18: 16, 19: 22, 20: 15,
		21: 19, 22: 16, 23: 14, 24: 15,
	}
	for rel, w := range widths {
		_ = f.SetColWidth(sheet, c(rel), c(rel), w)
	}
}

func writeLampiran1Row(f *excelize.File, sheet string, styles *excelStyles, r int, row Row) {
	nipVal := strings.TrimSpace(row.EmployeeNIP)
	if nipVal == "" {
		nipVal = "-"
	}
	hotelVal := strings.TrimSpace(row.HotelName)
	if hotelVal == "" {
		hotelVal = "-"
	}

	_ = f.SetCellValue(sheet, cellRef(1, r), row.No)
	_ = f.SetCellValue(sheet, cellRef(2, r), row.SPMNumber)
	_ = f.SetCellValue(sheet, cellRef(3, r), formatOptionalIDDate(row.SPMDate))
	_ = f.SetCellValue(sheet, cellRef(4, r), row.DRPPNumber)
	_ = f.SetCellValue(sheet, cellRef(5, r), row.STNumber)
	_ = f.SetCellValue(sheet, cellRef(6, r), formatOptionalIDDate(row.STDate))
	_ = f.SetCellValue(sheet, cellRef(7, r), row.TaskDescription)
	_ = f.SetCellValue(sheet, cellRef(8, r), row.EmployeeName)
	_ = f.SetCellValue(sheet, cellRef(9, r), nipVal)
	_ = f.SetCellValue(sheet, cellRef(10, r), row.EmployeeGol)
	_ = f.SetCellValue(sheet, cellRef(11, r), row.EmployeePosition)
	_ = f.SetCellValue(sheet, cellRef(12, r), row.OriginCity)
	_ = f.SetCellValue(sheet, cellRef(13, r), row.DestinationCity)
	_ = f.SetCellValue(sheet, cellRef(14, r), formatIDDate(row.StartDate))
	_ = f.SetCellValue(sheet, cellRef(15, r), formatIDDate(row.EndDate))
	_ = f.SetCellValue(sheet, cellRef(16, r), row.DurationDays)
	_ = f.SetCellValue(sheet, cellRef(17, r), row.TransportCarrier)
	_ = f.SetCellValue(sheet, cellRef(18, r), hotelVal)

	_ = f.SetCellStyle(sheet, cellRef(1, r), cellRef(1, r), styles.textCenter)
	_ = f.SetCellStyle(sheet, cellRef(2, r), cellRef(6, r), styles.textCenter)
	_ = f.SetCellStyle(sheet, cellRef(7, r), cellRef(8, r), styles.textLeft)
	_ = f.SetCellStyle(sheet, cellRef(9, r), cellRef(10, r), styles.textCenter)
	_ = f.SetCellStyle(sheet, cellRef(11, r), cellRef(13, r), styles.textLeft)
	_ = f.SetCellStyle(sheet, cellRef(14, r), cellRef(15, r), styles.textCenter)
	_ = f.SetCellStyle(sheet, cellRef(16, r), cellRef(16, r), styles.numInt)
	_ = f.SetCellStyle(sheet, cellRef(17, r), cellRef(18, r), styles.textLeft)
}

func writeLampiran2Row(f *excelize.File, sheet string, styles *excelStyles, offset int, r int, row Row, durationRef string) {
	ref := func(rel int) string { return cellRef(offset+rel, r) }

	// 19: Taksi (PP)
	_ = f.SetCellValue(sheet, ref(1), row.TaxiAmount)
	// 20: Tanggal Berangkat
	_ = f.SetCellValue(sheet, ref(2), formatIDDate(row.DepartureDate))
	// 21: Harga Tiket Berangkat
	_ = f.SetCellValue(sheet, ref(3), row.TicketGoPrice)
	// 22: Nomor Tiket Berangkat
	if strings.TrimSpace(row.TicketGoNumber) != "" {
		_ = f.SetCellValue(sheet, ref(4), row.TicketGoNumber)
	} else {
		_ = f.SetCellValue(sheet, ref(4), "-")
	}
	// 23: Tanggal Pulang
	_ = f.SetCellValue(sheet, ref(5), formatIDDate(row.ReturnDate))
	// 24: Harga Tiket Pulang
	_ = f.SetCellValue(sheet, ref(6), row.TicketBackPrice)
	// 25: Nomor Tiket Pulang
	if strings.TrimSpace(row.TicketBackNumber) != "" {
		_ = f.SetCellValue(sheet, ref(7), row.TicketBackNumber)
	} else {
		_ = f.SetCellValue(sheet, ref(7), "-")
	}
	// 26: Jumlah Transportasi (Rp) — live formula
	_ = f.SetCellFormula(sheet, ref(8), fmt.Sprintf("IF(%s+%s>0,%s+%s,%s)", ref(3), ref(6), ref(3), ref(6), ref(1)))

	// 27-29: Tarif Menginap
	_ = f.SetCellValue(sheet, ref(9), row.HotelRate)
	_ = f.SetCellValue(sheet, ref(10), row.HotelNights)
	_ = f.SetCellFormula(sheet, ref(11), fmt.Sprintf("%s*%s", ref(9), ref(10)))

	// 30-32: Tarif 30%
	_ = f.SetCellValue(sheet, ref(12), row.Hotel30Nights)
	_ = f.SetCellValue(sheet, ref(13), row.Hotel30BaseRate)
	_ = f.SetCellFormula(sheet, ref(14), fmt.Sprintf("ROUND(%s*%s*0.3,0)", ref(12), ref(13)))

	// 33-34: Uang Harian
	_ = f.SetCellValue(sheet, ref(15), row.DailyAllowanceRate)
	_ = f.SetCellFormula(sheet, ref(16), fmt.Sprintf("%s*%s", ref(15), durationRef))

	// 35-36: Uang Representasi
	_ = f.SetCellValue(sheet, ref(17), row.RepresentationRate)
	if row.RepresentationDays > 0 && row.RepresentationDays != row.DurationDays {
		_ = f.SetCellFormula(sheet, ref(18), fmt.Sprintf("%s*%d", ref(17), row.RepresentationDays))
	} else {
		_ = f.SetCellFormula(sheet, ref(18), fmt.Sprintf("%s*%s", ref(17), durationRef))
	}

	// 37-38: Biaya Lainnya
	_ = f.SetCellValue(sheet, ref(19), row.OtherCostDesc)
	_ = f.SetCellValue(sheet, ref(20), row.OtherCostAmount)

	// 39: Total Dana yang Dipertanggungjawabkan (Rp)
	_ = f.SetCellFormula(sheet, ref(21), fmt.Sprintf(
		"IF(%s+%s>0,%s+%s,%s)+%s+%s+%s+%s+%s",
		ref(3), ref(6), ref(1), ref(8), ref(8),
		ref(11), ref(14), ref(16), ref(18), ref(20),
	))

	// 40: Total Dana Diterima
	_ = f.SetCellValue(sheet, ref(22), row.ReceivedAmount)
	// 41-42: Pengembalian
	_ = f.SetCellValue(sheet, ref(23), formatOptionalIDDate(row.RefundDate))
	_ = f.SetCellValue(sheet, ref(24), row.RefundAmount)

	// Styles
	_ = f.SetCellStyle(sheet, ref(1), ref(1), styles.numMoney)
	_ = f.SetCellStyle(sheet, ref(2), ref(2), styles.textCenter)
	_ = f.SetCellStyle(sheet, ref(3), ref(3), styles.numMoney)
	_ = f.SetCellStyle(sheet, ref(4), ref(5), styles.textCenter)
	_ = f.SetCellStyle(sheet, ref(6), ref(6), styles.numMoney)
	_ = f.SetCellStyle(sheet, ref(7), ref(7), styles.textCenter)
	_ = f.SetCellStyle(sheet, ref(8), ref(9), styles.numMoney)
	_ = f.SetCellStyle(sheet, ref(10), ref(10), styles.numInt)
	_ = f.SetCellStyle(sheet, ref(11), ref(11), styles.numMoney)
	_ = f.SetCellStyle(sheet, ref(12), ref(12), styles.numInt)
	_ = f.SetCellStyle(sheet, ref(13), ref(18), styles.numMoney)
	_ = f.SetCellStyle(sheet, ref(19), ref(19), styles.textLeft)
	_ = f.SetCellStyle(sheet, ref(20), ref(22), styles.numMoney)
	_ = f.SetCellStyle(sheet, ref(23), ref(23), styles.textCenter)
	_ = f.SetCellStyle(sheet, ref(24), ref(24), styles.numMoney)
}

func configureSheetLayout(f *excelize.File, sheet string, lastCol int) {
	_ = f.SetRowHeight(sheet, 1, 18)
	_ = f.SetRowHeight(sheet, 2, 18)
	_ = f.SetRowHeight(sheet, 3, 8)
	_ = f.SetRowHeight(sheet, 4, 22)
	_ = f.SetRowHeight(sheet, 5, 22)
	_ = f.SetRowHeight(sheet, 6, 22)
	_ = f.SetRowHeight(sheet, 7, 34)
	_ = f.SetRowHeight(sheet, 8, 18)

	_ = f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      8,
		TopLeftCell: "A9",
		ActivePane:  "bottomLeft",
	})

	landscape := "landscape"
	fitWidth := 1
	fitHeight := 0
	paperSize := 8 // A3 for wide official table
	_ = f.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Orientation: &landscape,
		FitToWidth:  &fitWidth,
		FitToHeight: &fitHeight,
		Size:        &paperSize,
	})
	_ = f.SetSheetProps(sheet, &excelize.SheetPropsOptions{
		FitToPage: boolPtr(true),
	})
	_ = lastCol
}

func boolPtr(b bool) *bool { return &b }

func GenerateExcel(report *ReportResponse, opts ExportOptions) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	styles, err := buildStyles(f)
	if err != nil {
		return nil, fmt.Errorf("build excel styles: %w", err)
	}

	satker := strings.TrimSpace(opts.Satker)
	if satker == "" {
		satker = "Sekretariat Jenderal Kementerian Ketenagakerjaan RI"
	}
	kodeSatker := strings.TrimSpace(opts.KodeSatker)
	if kodeSatker == "" {
		kodeSatker = "-"
	}

	layout := strings.ToLower(strings.TrimSpace(opts.Layout))
	if layout != "split" {
		layout = "single"
	}

	startRow := 9
	endRow := startRow + len(report.Rows) - 1
	totalRow := startRow + len(report.Rows)

	if layout == "single" {
		sheet := "Laporan Keuangan"
		_ = f.SetSheetName("Sheet1", sheet)

		writeLampiran1Header(f, sheet, styles, satker, kodeSatker)
		writeLampiran2Header(f, sheet, styles, 18, satker, kodeSatker)
		configureSheetLayout(f, sheet, 42)

		for i, row := range report.Rows {
			r := startRow + i
			_ = f.SetRowHeight(sheet, r, 22)
			writeLampiran1Row(f, sheet, styles, r, row)
			writeLampiran2Row(f, sheet, styles, 18, r, row, cellRef(16, r))
		}

		// Total row
		_ = f.SetRowHeight(sheet, totalRow, 24)
		_ = f.MergeCell(sheet, cellRef(1, totalRow), cellRef(18, totalRow))
		_ = f.SetCellValue(sheet, cellRef(1, totalRow), "JUMLAH TOTAL")
		_ = f.SetCellStyle(sheet, cellRef(1, totalRow), cellRef(42, totalRow), styles.totalLabel)

		sumCols := []int{19, 21, 24, 26, 29, 31, 32, 34, 36, 38, 39, 40, 42}
		for _, sc := range sumCols {
			if len(report.Rows) > 0 {
				_ = f.SetCellFormula(sheet, cellRef(sc, totalRow), fmt.Sprintf("SUM(%s:%s)", cellRef(sc, startRow), cellRef(sc, endRow)))
			} else {
				_ = f.SetCellValue(sheet, cellRef(sc, totalRow), 0)
			}
			_ = f.SetCellStyle(sheet, cellRef(sc, totalRow), cellRef(sc, totalRow), styles.totalMoney)
		}
	} else {
		sheet1 := "Lampiran 1"
		sheet2 := "Lampiran 2"
		_ = f.SetSheetName("Sheet1", sheet1)
		_, _ = f.NewSheet(sheet2)

		writeLampiran1Header(f, sheet1, styles, satker, kodeSatker)
		writeLampiran2Header(f, sheet2, styles, 0, satker, kodeSatker)
		configureSheetLayout(f, sheet1, 18)
		configureSheetLayout(f, sheet2, 24)

		for i, row := range report.Rows {
			r := startRow + i
			_ = f.SetRowHeight(sheet1, r, 22)
			_ = f.SetRowHeight(sheet2, r, 22)
			writeLampiran1Row(f, sheet1, styles, r, row)
			writeLampiran2Row(f, sheet2, styles, 0, r, row, fmt.Sprintf("'%s'!%s", sheet1, cellRef(16, r)))
		}

		// Footer row in Lampiran 1
		_ = f.SetRowHeight(sheet1, totalRow, 24)
		_ = f.MergeCell(sheet1, cellRef(1, totalRow), cellRef(15, totalRow))
		_ = f.SetCellValue(sheet1, cellRef(1, totalRow), fmt.Sprintf("TOTAL PELAKSANAAN (%d BARIS)", len(report.Rows)))
		_ = f.SetCellStyle(sheet1, cellRef(1, totalRow), cellRef(18, totalRow), styles.totalLabel)
		if len(report.Rows) > 0 {
			_ = f.SetCellFormula(sheet1, cellRef(16, totalRow), fmt.Sprintf("SUM(%s:%s)", cellRef(16, startRow), cellRef(16, endRow)))
		} else {
			_ = f.SetCellValue(sheet1, cellRef(16, totalRow), 0)
		}

		// Footer row in Lampiran 2
		_ = f.SetRowHeight(sheet2, totalRow, 24)
		_ = f.SetCellStyle(sheet2, cellRef(1, totalRow), cellRef(24, totalRow), styles.totalLabel)
		_ = f.SetCellValue(sheet2, cellRef(2, totalRow), "JUMLAH TOTAL")

		sumRelCols := []int{1, 3, 6, 8, 11, 13, 14, 16, 18, 20, 21, 22, 24}
		for _, rc := range sumRelCols {
			if len(report.Rows) > 0 {
				_ = f.SetCellFormula(sheet2, cellRef(rc, totalRow), fmt.Sprintf("SUM(%s:%s)", cellRef(rc, startRow), cellRef(rc, endRow)))
			} else {
				_ = f.SetCellValue(sheet2, cellRef(rc, totalRow), 0)
			}
			_ = f.SetCellStyle(sheet2, cellRef(rc, totalRow), cellRef(rc, totalRow), styles.totalMoney)
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, fmt.Errorf("write excel workbook: %w", err)
	}
	return buf.Bytes(), nil
}
