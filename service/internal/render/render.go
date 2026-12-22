// Package render turns a generated worksheet into downloadable artifacts:
// worksheet.md / answers.md / worksheet.json / worksheet.pdf / worksheet.docx.
package render

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/go-pdf/fpdf"

	"bsmart/service/internal/model"
)

// Every font used for PDF text must cover Vietnamese diacritics; DejaVuSans
// does (Ubuntu-B silently drops ệ/ẩ/…). Debian/Ubuntu installs it under
// /usr/share/fonts/truetype/dejavu, Alpine (ttf-dejavu) under
// /usr/share/fonts/dejavu — search both.
var (
	fontRegularCandidates = []string{
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		"/usr/share/fonts/dejavu/DejaVuSans.ttf",
	}
	fontBoldCandidates = []string{
		"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
		"/usr/share/fonts/dejavu/DejaVuSans-Bold.ttf",
	}
)

var (
	fontCacheMu sync.Mutex
	fontCache   = map[string][]byte{}
)

func loadFont(path string) ([]byte, bool) {
	fontCacheMu.Lock()
	defer fontCacheMu.Unlock()
	if data, ok := fontCache[path]; ok {
		return data, true
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	fontCache[path] = data
	return data, true
}

func loadFirstFont(candidates []string) ([]byte, bool) {
	for _, path := range candidates {
		if data, ok := loadFont(path); ok {
			return data, true
		}
	}
	return nil, false
}

func WorksheetMarkdown(meta *model.WsMeta, problems []model.Problem) string {
	lines := []string{}
	title := meta.Title
	if title == "" {
		title = model.DefaultTitle
	}
	lines = append(lines, "# "+title)
	if meta.Subtitle != "" {
		lines = append(lines, "_"+meta.Subtitle+"_")
	}
	lines = append(lines, "")
	for i, p := range problems {
		lines = append(lines, fmt.Sprintf("%d) %s", i+1, p.Problem))
	}
	if meta.Note != "" {
		lines = append(lines, "")
		lines = append(lines, "> Ghi chú: "+meta.Note)
	}
	return strings.Join(lines, "\n") + "\n"
}

func answersMarkdown(problems []model.Problem) string {
	lines := []string{"# Đáp án", ""}
	for i, p := range problems {
		lines = append(lines, fmt.Sprintf("%d) %d", i+1, p.FinalResult))
	}
	lines = append(lines, "", "# Bảng chú thích bài học / kỹ thuật", "", "| Câu | Bài học & kỹ thuật từng bước |", "|---|---|")
	for i, p := range problems {
		lines = append(lines, fmt.Sprintf("| %d | %s |", i+1, p.Coverage))
	}
	return strings.Join(lines, "\n") + "\n"
}

func worksheetJSON(meta *model.WsMeta, problems []model.Problem) []byte {
	answers := make([]int, 0, len(problems))
	for _, p := range problems {
		answers = append(answers, p.FinalResult)
	}
	payload := struct {
		Meta     *model.WsMeta   `json:"meta"`
		Problems []model.Problem `json:"problems"`
		Answers  []int           `json:"answers"`
	}{meta, problems, answers}
	data, _ := json.MarshalIndent(payload, "", "  ")
	return data
}

// ---------------------------------------------------------------------------
// PDF (fpdf + DejaVu for Vietnamese diacritics)
// ---------------------------------------------------------------------------

const mm = 72.0 / 25.4

func worksheetPDF(meta *model.WsMeta, problems []model.Problem) ([]byte, error) {
	title := meta.Title
	if title == "" {
		title = model.DefaultTitle
	}
	subtitle := meta.Subtitle
	if subtitle == "" {
		subtitle = meta.ScopeLabel
	}

	// A4: 210 x 297 mm
	pageW, pageH := 210*mm, 297*mm
	pdf := fpdf.New("P", "pt", "A4", "")
	regular, bold, err := registerFonts(pdf)
	if err != nil {
		return nil, err
	}
	pdf.SetMargins(18*mm, 18*mm, 18*mm)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AddPage()

	// header
	pdf.SetFont(bold, "", 17)
	pdf.Text(18*mm, pageH-22*mm, title)
	pdf.SetFont(regular, "", 10.5)
	pdf.Text(18*mm, pageH-29*mm, subtitle)
	pdf.SetLineWidth(0.8)
	pdf.Line(18*mm, pageH-33*mm, pageW-18*mm, pageH-33*mm)

	// name / date line
	pdf.SetFont(regular, "", 10.5)
	y := pageH - 42*mm
	pdf.Text(18*mm, y, "Họ và tên: ______________________________")
	pdf.Text(115*mm, y, "Ngày: ______________")

	// Problems in two balanced columns: 1-10 left, 11-20 right. Column width is
	// measured and the font shrinks to fit long multi-operand problems.
	leftX := 18 * mm
	colPitch := 90 * mm
	top := pageH - 58*mm
	bottom := 26 * mm
	half := (len(problems) + 1) / 2
	rowH := 11.5 * mm
	if half > 0 {
		if fit := (top - bottom) / float64(half); fit < rowH {
			rowH = fit
		}
	}
	maxW := colPitch - 12*mm
	fitSize := func(text string, start float64) float64 {
		size := start
		for size > 8.0 {
			pdf.SetFont(bold, "", size)
			if pdf.GetStringWidth(text) <= maxW {
				break
			}
			size -= 0.5
		}
		return size
	}
	for idx, p := range problems {
		col, row := 0, idx
		if idx >= half {
			col, row = 1, idx-half
		}
		x := leftX + float64(col)*colPitch
		y := top - float64(row)*rowH
		pdf.SetFont(regular, "", 12.0)
		label := fmt.Sprintf("%d)", idx+1)
		pdf.Text(x+6*mm-pdf.GetStringWidth(label), y, label)
		size := fitSize(p.Problem, 12.0)
		pdf.SetFont(bold, "", size)
		pdf.Text(x+9*mm, y, p.Problem)
	}

	// footer
	pdf.SetFont(regular, "", 8.5)
	pdf.SetTextColor(115, 115, 115)
	pdf.Text(18*mm, 14*mm, "Bsmart — Đề luyện tính nhẩm bàn tính")
	pdf.SetTextColor(0, 0, 0)

	// answer key page — one column so long 5-operand problems never overflow
	pdf.AddPage()
	pdf.SetFont(bold, "", 15)
	pdf.Text(18*mm, pageH-22*mm, "Đáp án")
	y = pageH - 36*mm
	for idx, p := range problems {
		if y < 18*mm {
			pdf.AddPage()
			pdf.SetFont(bold, "", 15)
			pdf.Text(18*mm, pageH-22*mm, "Đáp án (tiếp)")
			y = pageH - 36*mm
		}
		line := fmt.Sprintf("%d)  %s  =  %d", idx+1, strings.ReplaceAll(p.Problem, " = ?", ""), p.FinalResult)
		size := 11.0
		for size > 8.0 {
			pdf.SetFont(regular, "", size)
			if pdf.GetStringWidth(line) <= pageW-36*mm {
				break
			}
			size -= 0.5
		}
		pdf.SetFont(regular, "", size)
		pdf.Text(18*mm, y, line)
		y -= 9.5 * mm
	}

	// annotation page
	pdf.AddPage()
	pdf.SetFont(bold, "", 15)
	pdf.Text(18*mm, pageH-22*mm, "Bảng chú thích bài học / kỹ thuật")
	y = pageH - 36*mm
	for idx, p := range problems {
		if y < 18*mm {
			pdf.AddPage()
			pdf.SetFont(bold, "", 15)
			pdf.Text(18*mm, pageH-22*mm, "Bảng chú thích (tiếp)")
			y = pageH - 36*mm
		}
		line := fmt.Sprintf("%d)  %s", idx+1, p.Coverage)
		size := 9.5
		for size > 7.0 {
			pdf.SetFont(regular, "", size)
			if pdf.GetStringWidth(line) <= pageW-36*mm {
				break
			}
			size -= 0.5
		}
		pdf.SetFont(regular, "", size)
		pdf.Text(18*mm, y, line)
		y -= 7.5 * mm
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	if buf.Len() == 0 {
		return nil, fmt.Errorf("fpdf trả về PDF rỗng")
	}
	return buf.Bytes(), nil
}

// registerFonts embeds the DejaVu faces into one document (fpdf keeps font
// tables per document, so this runs for every PDF).
func registerFonts(pdf *fpdf.Fpdf) (string, string, error) {
	reg, okReg := loadFirstFont(fontRegularCandidates)
	bold, okBold := loadFirstFont(fontBoldCandidates)
	if !okReg && okBold {
		reg, okReg = bold, true
	}
	if !okReg {
		// The built-in Helvetica cannot encode Vietnamese diacritics; failing
		// loudly beats silently writing a broken worksheet.
		return "", "", fmt.Errorf("không tìm thấy font DejaVuSans để xuất PDF")
	}
	if !okBold {
		bold = reg
	}
	pdf.AddUTF8FontFromBytes("BsmartSans", "", reg)
	pdf.AddUTF8FontFromBytes("BsmartSans", "B", bold)
	return "BsmartSans", "BsmartSans", nil
}

// ---------------------------------------------------------------------------
// DOCX (stdlib zip; minimal OOXML that python-docx / Word open cleanly)
// ---------------------------------------------------------------------------

const docxNS = "xmlns:w=\"http://schemas.openxmlformats.org/wordprocessingml/2006/main\""

func xmlEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&apos;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func docxParagraph(text string, style string, bold bool) string {
	var b strings.Builder
	b.WriteString("<w:p>")
	if style != "" {
		b.WriteString("<w:pPr><w:pStyle w:val=\"" + style + "\"/></w:pPr>")
	}
	b.WriteString("<w:r>")
	if bold {
		b.WriteString("<w:rPr><w:b/></w:rPr>")
	}
	b.WriteString("<w:t xml:space=\"preserve\">" + xmlEscape(text) + "</w:t></w:r></w:p>")
	return b.String()
}

func docxTableCell(text string, bold bool) string {
	var b strings.Builder
	b.WriteString("<w:tc><w:tcPr><w:tcW w:w=\"4320\" w:type=\"dxa\"/></w:tcPr><w:p><w:r>")
	if bold {
		b.WriteString("<w:rPr><w:b/></w:rPr>")
	}
	b.WriteString("<w:t xml:space=\"preserve\">" + xmlEscape(text) + "</w:t></w:r></w:p></w:tc>")
	return b.String()
}

func docxTable(rows [][2]string, header bool) string {
	var b strings.Builder
	b.WriteString("<w:tbl><w:tblPr><w:tblW w:w=\"8640\" w:type=\"dxa\"/><w:tblBorders>")
	for _, edge := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		b.WriteString("<w:" + edge + " w:val=\"single\" w:sz=\"4\" w:space=\"0\" w:color=\"999999\"/>")
	}
	b.WriteString("</w:tblBorders></w:tblPr><w:tblGrid><w:gridCol w:w=\"4320\"/><w:gridCol w:w=\"4320\"/></w:tblGrid>")
	for i, row := range rows {
		b.WriteString("<w:tr>")
		emph := header && i == 0
		b.WriteString(docxTableCell(row[0], emph))
		b.WriteString(docxTableCell(row[1], emph))
		b.WriteString("</w:tr>")
	}
	b.WriteString("</w:tbl>")
	return b.String()
}

func worksheetDOCX(meta *model.WsMeta, problems []model.Problem) []byte {
	title := meta.Title
	if title == "" {
		title = model.DefaultTitle
	}
	var body strings.Builder

	body.WriteString(docxParagraph(title, "Heading1", true))
	if meta.Subtitle != "" {
		body.WriteString(docxParagraph(meta.Subtitle, "", false))
	}
	body.WriteString(docxParagraph("Họ và tên: ______________________________          Ngày: ______________", "", false))
	body.WriteString(docxParagraph("", "", false))

	half := (len(problems) + 1) / 2
	rows := make([][2]string, 0, half)
	for i := 0; i < half; i++ {
		left := fmt.Sprintf("%d)  %s", i+1, problems[i].Problem)
		right := ""
		if j := i + half; j < len(problems) {
			right = fmt.Sprintf("%d)  %s", j+1, problems[j].Problem)
		}
		rows = append(rows, [2]string{left, right})
	}
	body.WriteString(docxTable(rows, false))

	// page break
	body.WriteString("<w:p><w:r><w:br w:type=\"page\"/></w:r></w:p>")
	body.WriteString(docxParagraph("Đáp án", "Heading1", true))
	answers := make([]string, 0, len(problems))
	for i, p := range problems {
		answers = append(answers, fmt.Sprintf("%d) %d", i+1, p.FinalResult))
	}
	body.WriteString(docxParagraph(strings.Join(answers, ", "), "", false))
	body.WriteString(docxParagraph("Bảng chú thích bài học / kỹ thuật", "Heading1", true))
	annRows := [][2]string{{"Câu", "Bài học & kỹ thuật"}}
	for i, p := range problems {
		annRows = append(annRows, [2]string{strconv.Itoa(i + 1), p.Coverage})
	}
	body.WriteString(docxTable(annRows, true))

	documentXML := "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?>" +
		"<w:document " + docxNS + "><w:body>" + body.String() +
		"<w:sectPr><w:pgSz w:w=\"11906\" w:h=\"16838\"/>" +
		"<w:pgMar w:top=\"1440\" w:right=\"1440\" w:bottom=\"1440\" w:left=\"1440\" w:header=\"708\" w:footer=\"708\" w:gutter=\"0\"/>" +
		"</w:sectPr></w:body></w:document>"

	stylesXML := "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?>" +
		"<w:styles " + docxNS + ">" +
		"<w:style w:type=\"paragraph\" w:default=\"1\" w:styleId=\"Normal\"><w:name w:val=\"Normal\"/>" +
		"<w:rPr><w:rFonts w:ascii=\"Calibri\" w:hAnsi=\"Calibri\"/><w:sz w:val=\"22\"/></w:rPr></w:style>" +
		"<w:style w:type=\"paragraph\" w:styleId=\"Heading1\"><w:name w:val=\"heading 1\"/><w:basedOn w:val=\"Normal\"/>" +
		"<w:pPr><w:spacing w:before=\"240\" w:after=\"120\"/></w:pPr>" +
		"<w:rPr><w:rFonts w:ascii=\"Calibri\" w:hAnsi=\"Calibri\"/><w:b/><w:sz w:val=\"32\"/></w:rPr></w:style>" +
		"</w:styles>"

	contentTypes := "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?>" +
		"<Types xmlns=\"http://schemas.openxmlformats.org/package/2006/content-types\">" +
		"<Default Extension=\"rels\" ContentType=\"application/vnd.openxmlformats-package.relationships+xml\"/>" +
		"<Default Extension=\"xml\" ContentType=\"application/xml\"/>" +
		"<Override PartName=\"/word/document.xml\" ContentType=\"application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml\"/>" +
		"<Override PartName=\"/word/styles.xml\" ContentType=\"application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml\"/>" +
		"</Types>"

	rootRels := "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?>" +
		"<Relationships xmlns=\"http://schemas.openxmlformats.org/package/2006/relationships\">" +
		"<Relationship Id=\"rId1\" Type=\"http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument\" Target=\"word/document.xml\"/>" +
		"</Relationships>"

	docRels := "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?>" +
		"<Relationships xmlns=\"http://schemas.openxmlformats.org/package/2006/relationships\">" +
		"<Relationship Id=\"rId1\" Type=\"http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles\" Target=\"styles.xml\"/>" +
		"</Relationships>"

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	entries := []struct {
		name string
		data string
	}{
		{"[Content_Types].xml", contentTypes},
		{"_rels/.rels", rootRels},
		{"word/document.xml", documentXML},
		{"word/_rels/document.xml.rels", docRels},
		{"word/styles.xml", stylesXML},
	}
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			continue
		}
		_, _ = w.Write([]byte(e.data))
	}
	_ = zw.Close()
	return buf.Bytes()
}

// Artifact labels and MIME types per file.
var artifactLabels = map[string][2]string{
	"worksheet.md":   {"Đề (Markdown)", "text/markdown"},
	"answers.md":     {"Đáp án & chú thích", "text/markdown"},
	"worksheet.json": {"Dữ liệu JSON", "application/json"},
	"worksheet.pdf":  {"Đề PDF", "application/pdf"},
	"worksheet.docx": {"Đề Word", "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
}

var artifactOrder = []string{"worksheet.md", "answers.md", "worksheet.json", "worksheet.pdf", "worksheet.docx"}

// buildArtifacts writes every artifact into outDir and returns manifest entries.
func BuildArtifacts(outDir, slug string, meta *model.WsMeta, problems []model.Problem) (map[string]model.Artifact, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	pdfData, err := worksheetPDF(meta, problems)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{
		"worksheet.md":   []byte(WorksheetMarkdown(meta, problems)),
		"answers.md":     []byte(answersMarkdown(problems)),
		"worksheet.json": worksheetJSON(meta, problems),
		"worksheet.pdf":  pdfData,
		"worksheet.docx": worksheetDOCX(meta, problems),
	}
	manifest := map[string]model.Artifact{}
	for _, name := range artifactOrder {
		data := files[name]
		if err := os.WriteFile(outDir+"/"+name, data, 0o644); err != nil {
			return nil, err
		}
		label := artifactLabels[name]
		manifest[name] = model.Artifact{
			Name:  name,
			Path:  "/downloads/" + slug + "/" + name,
			Label: label[0],
			Mime:  label[1],
			Size:  len(data),
		}
	}
	return manifest, nil
}
