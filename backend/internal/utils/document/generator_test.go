package document

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func makeTinyPNG(t *testing.T) ImageData {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 800, 600))
	for y := 0; y < 600; y += 20 {
		for x := 0; x < 800; x += 20 {
			img.Set(x, y, color.RGBA{R: 22, G: 62, B: 168, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return ImageData{
		Data:     base64.StdEncoding.EncodeToString(buf.Bytes()),
		MimeType: "image/png",
	}
}

func extractDocumentXML(t *testing.T, docxBytes []byte) string {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(docxBytes), int64(len(docxBytes)))
	if err != nil {
		t.Fatalf("open generated docx zip: %v", err)
	}
	for _, f := range r.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("open document.xml: %v", err)
			}
			defer rc.Close()
			b, err := io.ReadAll(rc)
			if err != nil {
				t.Fatalf("read document.xml: %v", err)
			}
			dec := xml.NewDecoder(bytes.NewReader(b))
			for {
				if _, err := dec.Token(); err != nil {
					if err == io.EOF {
						break
					}
					t.Fatalf("invalid generated XML: %v", err)
				}
			}
			return string(b)
		}
	}
	t.Fatalf("word/document.xml not found in generated docx")
	return ""
}

func buildDinasVars() map[string]interface{} {
	v := map[string]interface{}{
		"no_st_display":            "1/1972/UM.06.02/X/2026",
		"tgl_st_display":           "28 Oktober 2026",
		"tujuan_perjalanan_dinas":  "Pendampingan Menteri Ketenagakerjaan menghadiri Rakernas",
		"tanggal_perjalanan_dinas": "29 Oktober 2026",
		"tempat_perjalanan_dinas":  "Bigland Hotel Bogor, Kota Bogor, Provinsi Jawa Barat",
		"isi_laporan_dinas":        `<p><span style="font-family: 'Times New Roman'; font-size: 14pt;">Paragraf <b>tebal</b></span> dan <i>miring</i> serta <u>garis bawah</u>.</p><h3>Subbagian Kegiatan</h3><ul><li>Poin pertama</li><li>Poin kedua</li></ul><ol><li>Langkah satu</li><li>Langkah dua</li></ol>`,
		"tanggal_laporan_dinas":    "2 November 2026",
		"jabatan_pimpinan":         "Staf Khusus Menteri Ketenagakerjaan",
		"nama_pimpinan":            "Firmanuddin, SE., Ak., CA., CGCAE., IIAP",
		"nama_pendamping_1":        "Ridho Fisabilillah",
		"nip_pendamping_1":         "NIP. 199001012019011001",
		"jabatan_pendamping_1":     "Pelaksana Biro Umum",
		"nama_pendamping_2":        "Sukaryadi",
		"nip_pendamping_2":         "-",
		"jabatan_pendamping_2":     "Pelaksana Biro Umum",
	}
	for i := 3; i <= 10; i++ {
		v["nama_pendamping_"+itoa(i)] = "__REMOVE_ROW__"
		v["nip_pendamping_"+itoa(i)] = ""
		v["jabatan_pendamping_"+itoa(i)] = ""
	}
	return v
}

func TestLaporanDinasTemplates_BorderlessPhotosAndRichHTML(t *testing.T) {
	templateDir := filepath.Join("..", "..", "..", "templates")
	gen := NewGenerator("http://localhost:3000", templateDir)
	photo := makeTinyPNG(t)

	for _, tc := range []struct {
		name         string
		templateName string
		signerText   string
		expectedTbls int // Metadata + Date + TTD (NO table for photos!)
	}{
		{"pendamping", "laporan dinas pendamping.docx", "Ridho Fisabilillah", 3},
		{"pimpinan", "laporan dinas pimpinan.docx", "Firmanuddin", 3},
	} {
		t.Run(tc.name+"_with_4_borderless_photos_and_rich_html", func(t *testing.T) {
			vars := buildDinasVars()
			vars["foto_section_title"] = "Foto Kegiatan Perjalanan Dinas"
			vars["foto_sep_12"] = "\u00A0\u00A0\u00A0"
			vars["foto_sep_34"] = "\u00A0\u00A0\u00A0"
			images := map[string]ImageData{
				"foto_1": photo,
				"foto_2": photo,
				"foto_3": photo,
				"foto_4": photo,
			}

			out, err := gen.GenerateDocxWithImages(context.Background(), DocumentRequest{
				TemplateName: tc.templateName,
				Variables:    vars,
			}, images)
			if err != nil {
				t.Fatalf("GenerateDocxWithImages failed: %v", err)
			}

			docXML := extractDocumentXML(t, out)

			// Verify NO extra table around photos (only Metadata, Date, TTD = 3 tables)
			tblCount := strings.Count(docXML, "<w:tbl>") + strings.Count(docXML, "<w:tbl ")
			if tblCount != tc.expectedTbls {
				t.Errorf("expected %d tables (no photo table), got %d", tc.expectedTbls, tblCount)
			}

			// Verify rich HTML converted properly to OOXML (font family, font size, bold, italic, underline, lists, heading)
			for _, snippet := range []string{
				`w:ascii="Times New Roman"`,
				`<w:sz w:val="28"/>`,
				`<w:b/><w:bCs/>`,
				`<w:i/><w:iCs/>`,
				`<w:u w:val="single"/>`,
				`Subbagian Kegiatan`,
				`Poin pertama`,
				`Langkah satu`,
			} {
				if !strings.Contains(docXML, snippet) {
					t.Errorf("expected rich HTML OOXML snippet %q", snippet)
				}
			}
			// Verify Pendamping TTD table has no visible borders
			if tc.name == "pendamping" && strings.Contains(docXML, `w:color="6B7280"`) {
				t.Errorf("expected Pendamping TTD table borders to be removed")
			}

			// Verify no raw HTML tags leaked into document text
			if strings.Contains(docXML, "&lt;p&gt;") || strings.Contains(docXML, "&lt;b&gt;") {
				t.Errorf("raw HTML tags leaked into generated DOCX")
			}

			// Verify exact section ordering
			idxMeta := strings.Index(docXML, "Dasar Pelaksanaan")
			idxKeg := strings.Index(docXML, "Paragraf ")
			idxFotoTitle := strings.Index(docXML, "Foto Kegiatan Perjalanan Dinas")
			idxFoto1 := strings.Index(docXML, `name="img_foto_1"`)
			idxPenutup := strings.Index(docXML, "Demikian laporan ini disampaikan")
			idxTanggal := strings.Index(docXML, "Dikeluarkan di")
			idxSigner := strings.Index(docXML, tc.signerText)

			if !(idxMeta < idxKeg && idxKeg < idxFotoTitle && idxFotoTitle < idxFoto1 && idxFoto1 < idxPenutup && idxPenutup < idxTanggal && idxTanggal < idxSigner) {
				t.Errorf("wrong order: meta=%d keg=%d fotoTitle=%d foto1=%d penutup=%d tgl=%d signer=%d",
					idxMeta, idxKeg, idxFotoTitle, idxFoto1, idxPenutup, idxTanggal, idxSigner)
			}

			if strings.Contains(docXML, "lampiran_") {
				t.Errorf("expected no lampiran placeholders below TTD")
			}
		})

		t.Run(tc.name+"_with_0_photos_removes_photo_paragraphs", func(t *testing.T) {
			vars := buildDinasVars()
			vars["foto_section_title"] = "__REMOVE_P__"
			vars["foto_1"] = "__REMOVE_P__"
			vars["foto_sep_12"] = ""
			vars["foto_2"] = ""
			vars["foto_3"] = "__REMOVE_P__"
			vars["foto_sep_34"] = ""
			vars["foto_4"] = ""

			out, err := gen.GenerateDocxWithImages(context.Background(), DocumentRequest{
				TemplateName: tc.templateName,
				Variables:    vars,
			}, nil)
			if err != nil {
				t.Fatalf("GenerateDocxWithImages failed: %v", err)
			}

			docXML := extractDocumentXML(t, out)
			if strings.Contains(docXML, "Foto Kegiatan Perjalanan Dinas") || strings.Contains(docXML, "{{foto_") {
				t.Errorf("expected photo paragraphs to be removed when 0 photos")
			}
		})
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
