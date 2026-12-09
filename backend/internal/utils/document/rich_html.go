package document

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"
)

var reLooksLikeRichHTML = regexp.MustCompile(`(?i)<\s*(p|div|br|b|strong|i|em|u|s|strike|del|ul|ol|li|h[1-6]|blockquote|span|font)\b[^>]*>`)

// looksLikeRichHTML returns true when text contains common HTML formatting tags
// produced by the Word-like rich text editor.
func looksLikeRichHTML(s string) bool {
	return reLooksLikeRichHTML.MatchString(s)
}

type runStyle struct {
	bold       bool
	italic     bool
	underline  bool
	strike     bool
	sizeHalf   int // OOXML half-points (21 = 10.5pt)
	color      string
	fontFamily string
}

type richRun struct {
	text  string
	style runStyle
}

type richPara struct {
	align      string // left, center, right, both
	indentLeft int    // dxa
	hanging    int    // dxa (for bullet/numbered lists)
	spaceAfter int    // dxa
	spaceBefore int   // dxa
	isHeading  bool
	runs       []richRun
}

// replaceRichHTMLParagraphPlaceholder replaces a placeholder paragraph (e.g. {{isi_laporan_dinas}})
// with valid OOXML paragraphs preserving bold, italic, underline, strikethrough, alignment,
// headings, bullet/numbered lists, and indentation.
func replaceRichHTMLParagraphPlaceholder(xmlContent, placeholder, rawHTML string) string {
	paras := parseRichHTMLToParagraphs(rawHTML)
	if len(paras) == 0 {
		return strings.ReplaceAll(xmlContent, placeholder, "")
	}

	ooxml := renderRichParagraphsToOOXML(paras)
	for strings.Contains(xmlContent, placeholder) {
		idx := strings.Index(xmlContent, placeholder)
		pStart1 := strings.LastIndex(xmlContent[:idx], "<w:p>")
		pStart2 := strings.LastIndex(xmlContent[:idx], "<w:p ")
		pStart := pStart1
		if pStart2 > pStart {
			pStart = pStart2
		}
		pEndRel := strings.Index(xmlContent[idx:], "</w:p>")
		if pStart == -1 || pEndRel == -1 {
			return strings.ReplaceAll(xmlContent, placeholder, html.EscapeString(stripHTMLToPlainText(rawHTML)))
		}
		pEnd := idx + pEndRel + len("</w:p>")
		xmlContent = xmlContent[:pStart] + ooxml + xmlContent[pEnd:]
	}
	return xmlContent
}

func stripHTMLToPlainText(rawHTML string) string {
	doc, err := xhtml.Parse(strings.NewReader("<body>" + rawHTML + "</body>"))
	if err != nil {
		return rawHTML
	}
	var b strings.Builder
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return strings.TrimSpace(b.String())
}

func parseRichHTMLToParagraphs(rawHTML string) []richPara {
	doc, err := xhtml.Parse(strings.NewReader("<body>" + rawHTML + "</body>"))
	if err != nil {
		return []richPara{{
			align:      "both",
			spaceAfter: 140,
			runs:       []richRun{{text: strings.TrimSpace(rawHTML), style: runStyle{sizeHalf: 21, color: "111827"}}},
		}}
	}

	var bodyNode *xhtml.Node
	var findBody func(*xhtml.Node)
	findBody = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode && strings.EqualFold(n.Data, "body") {
			bodyNode = n
			return
		}
		for c := n.FirstChild; c != nil && bodyNode == nil; c = c.NextSibling {
			findBody(c)
		}
	}
	findBody(doc)
	if bodyNode == nil {
		return nil
	}

	var result []richPara
	var cur *richPara

	ensureCur := func(align string, indent int, isHeading bool) {
		if cur == nil {
			if align == "" {
				align = "both"
			}
			cur = &richPara{
				align:      align,
				indentLeft: indent,
				spaceAfter: 140,
				isHeading:  isHeading,
			}
		}
	}

	flushCur := func() {
		if cur == nil {
			return
		}
		hasContent := false
		for _, r := range cur.runs {
			if strings.TrimSpace(r.text) != "" {
				hasContent = true
				break
			}
		}
		if hasContent {
			result = append(result, *cur)
		}
		cur = nil
	}

	defaultStyle := runStyle{sizeHalf: 21, color: "111827", fontFamily: "Arial"}

	var walk func(n *xhtml.Node, st runStyle, align string, indent int, listKind string, listIndex *int)
	walk = func(n *xhtml.Node, st runStyle, align string, indent int, listKind string, listIndex *int) {
		switch n.Type {
		case xhtml.TextNode:
			txt := strings.ReplaceAll(n.Data, "\r\n", "\n")
			txt = strings.ReplaceAll(txt, "\n", " ")
			if txt == "" {
				return
			}
			if cur == nil && strings.TrimSpace(txt) == "" {
				return
			}
			ensureCur(align, indent, false)
			cur.runs = append(cur.runs, richRun{text: txt, style: st})

		case xhtml.ElementNode:
			tag := strings.ToLower(n.Data)
			styleAttr := getAttr(n, "style")
			nodeAlign := extractAlign(styleAttr, getAttr(n, "align"))
			if nodeAlign == "" {
				nodeAlign = align
			}
			extraIndent := extractIndentDxa(styleAttr)
			nextIndent := indent + extraIndent

			nextStyle := st
			if ff := extractFontFamily(styleAttr, getAttr(n, "face")); ff != "" {
				nextStyle.fontFamily = ff
			}
			if sz := extractFontSizeHalfPt(styleAttr, getAttr(n, "size")); sz > 0 {
				nextStyle.sizeHalf = sz
			}
			if strings.Contains(strings.ToLower(styleAttr), "font-weight:bold") || strings.Contains(strings.ToLower(styleAttr), "font-weight: bold") || strings.Contains(strings.ToLower(styleAttr), "font-weight: 700") || strings.Contains(strings.ToLower(styleAttr), "font-weight:700") {
				nextStyle.bold = true
			}
			if strings.Contains(strings.ToLower(styleAttr), "font-style:italic") || strings.Contains(strings.ToLower(styleAttr), "font-style: italic") {
				nextStyle.italic = true
			}
			if strings.Contains(strings.ToLower(styleAttr), "underline") {
				nextStyle.underline = true
			}
			if strings.Contains(strings.ToLower(styleAttr), "line-through") {
				nextStyle.strike = true
			}

			switch tag {
			case "script", "style":
				return
			case "b", "strong":
				nextStyle.bold = true
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, nodeAlign, nextIndent, listKind, listIndex)
				}
			case "i", "em":
				nextStyle.italic = true
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, nodeAlign, nextIndent, listKind, listIndex)
				}
			case "u":
				nextStyle.underline = true
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, nodeAlign, nextIndent, listKind, listIndex)
				}
			case "s", "strike", "del":
				nextStyle.strike = true
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, nodeAlign, nextIndent, listKind, listIndex)
				}
			case "br":
				// Split into a new paragraph so justified lines never stretch awkwardly
				flushCur()
			case "h1", "h2", "h3", "h4":
				flushCur()
				hStyle := nextStyle
				hStyle.bold = true
				hStyle.color = "000000"
				if tag == "h1" || tag == "h2" {
					hStyle.sizeHalf = 24
				} else {
					hStyle.sizeHalf = 22
				}
				hAlign := nodeAlign
				if hAlign == "" {
					hAlign = "left"
				}
				cur = &richPara{
					align:       hAlign,
					indentLeft:  nextIndent,
					spaceBefore: 160,
					spaceAfter:  80,
					isHeading:   true,
				}
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, hStyle, hAlign, nextIndent, "", nil)
				}
				flushCur()
			case "p", "div":
				flushCur()
				pAlign := nodeAlign
				if pAlign == "" {
					pAlign = "both"
				}
				cur = &richPara{
					align:      pAlign,
					indentLeft: nextIndent,
					spaceAfter: 140,
				}
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, pAlign, nextIndent, listKind, listIndex)
				}
				flushCur()
			case "blockquote":
				flushCur()
				bqIndent := nextIndent + 540
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, nodeAlign, bqIndent, listKind, listIndex)
				}
				flushCur()
			case "ul":
				flushCur()
				idx := 0
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, nodeAlign, nextIndent, "ul", &idx)
				}
				flushCur()
			case "ol":
				flushCur()
				idx := 0
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, nodeAlign, nextIndent, "ol", &idx)
				}
				flushCur()
			case "li":
				flushCur()
				marker := "\u2022\u00A0\u00A0"
				if listKind == "ol" && listIndex != nil {
					*listIndex++
					marker = fmt.Sprintf("%d.\u00A0\u00A0", *listIndex)
				}
				liAlign := nodeAlign
				if liAlign == "" {
					liAlign = "both"
				}
				cur = &richPara{
					align:      liAlign,
					indentLeft: nextIndent + 540,
					hanging:    260,
					spaceAfter: 80,
					runs:       []richRun{{text: marker, style: runStyle{bold: listKind == "ol", sizeHalf: nextStyle.sizeHalf, color: nextStyle.color}}},
				}
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, liAlign, nextIndent+360, listKind, listIndex)
				}
				flushCur()
			default:
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					walk(c, nextStyle, nodeAlign, nextIndent, listKind, listIndex)
				}
			}
		}
	}

	for c := bodyNode.FirstChild; c != nil; c = c.NextSibling {
		walk(c, defaultStyle, "", 0, "", nil)
	}
	flushCur()
	return result
}

func renderRichParagraphsToOOXML(paras []richPara) string {
	var b strings.Builder
	for _, p := range paras {
		jc := p.align
		if jc == "" {
			jc = "both"
		}
		b.WriteString(`<w:p><w:pPr>`)
		if p.isHeading {
			b.WriteString(`<w:keepNext/>`)
		}
		fmt.Fprintf(&b, `<w:spacing w:before="%d" w:after="%d" w:line="300" w:lineRule="auto"/>`, p.spaceBefore, p.spaceAfter)
		if p.indentLeft > 0 || p.hanging > 0 {
			if p.hanging > 0 {
				fmt.Fprintf(&b, `<w:ind w:left="%d" w:hanging="%d"/>`, p.indentLeft, p.hanging)
			} else {
				fmt.Fprintf(&b, `<w:ind w:left="%d"/>`, p.indentLeft)
			}
		}
		fmt.Fprintf(&b, `<w:jc w:val="%s"/>`, jc)
		b.WriteString(`</w:pPr>`)

		for _, r := range p.runs {
			if r.text == "" {
				continue
			}
			sz := r.style.sizeHalf
			if sz <= 0 {
				sz = 21
			}
			clr := r.style.color
			if clr == "" {
				clr = "111827"
			}
			ff := r.style.fontFamily
			if ff == "" {
				ff = "Arial"
			}
			ffEsc := html.EscapeString(ff)
			fmt.Fprintf(&b, `<w:r><w:rPr><w:rFonts w:ascii="%s" w:hAnsi="%s" w:cs="%s"/>`, ffEsc, ffEsc, ffEsc)
			if r.style.bold {
				b.WriteString(`<w:b/><w:bCs/>`)
			}
			if r.style.italic {
				b.WriteString(`<w:i/><w:iCs/>`)
			}
			if r.style.underline {
				b.WriteString(`<w:u w:val="single"/>`)
			}
			if r.style.strike {
				b.WriteString(`<w:strike/>`)
			}
			fmt.Fprintf(&b, `<w:color w:val="%s"/><w:sz w:val="%d"/><w:szCs w:val="%d"/></w:rPr>`, clr, sz, sz)
			fmt.Fprintf(&b, `<w:t xml:space="preserve">%s</w:t></w:r>`, html.EscapeString(r.text))
		}
		b.WriteString(`</w:p>`)
	}
	return b.String()
}

func getAttr(n *xhtml.Node, key string) string {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val
		}
	}
	return ""
}

func extractAlign(styleAttr, alignAttr string) string {
	low := strings.ToLower(styleAttr)
	if idx := strings.Index(low, "text-align"); idx != -1 {
		rest := low[idx+len("text-align"):]
		if colon := strings.Index(rest, ":"); colon != -1 {
			val := strings.TrimSpace(rest[colon+1:])
			if semi := strings.Index(val, ";"); semi != -1 {
				val = strings.TrimSpace(val[:semi])
			}
			switch val {
			case "left", "start":
				return "left"
			case "center":
				return "center"
			case "right", "end":
				return "right"
			case "justify":
				return "both"
			}
		}
	}
	switch strings.ToLower(strings.TrimSpace(alignAttr)) {
	case "left":
		return "left"
	case "center":
		return "center"
	case "right":
		return "right"
	case "justify":
		return "both"
	}
	return ""
}

var rePxVal = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*px`)
var rePtVal = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*pt`)

func extractIndentDxa(styleAttr string) int {
	low := strings.ToLower(styleAttr)
	for _, prop := range []string{"margin-left", "padding-left"} {
		if idx := strings.Index(low, prop); idx != -1 {
			rest := low[idx+len(prop):]
			if colon := strings.Index(rest, ":"); colon != -1 {
				val := rest[colon+1:]
				if semi := strings.Index(val, ";"); semi != -1 {
					val = val[:semi]
				}
				if m := rePxVal.FindStringSubmatch(val); len(m) == 2 {
					if px, err := strconv.ParseFloat(m[1], 64); err == nil && px > 0 {
						return int(px * 15) // ~15 dxa per px
					}
				}
			}
		}
	}
	return 0
}

func extractFontFamily(styleAttr, faceAttr string) string {
	raw := ""
	low := strings.ToLower(styleAttr)
	if idx := strings.Index(low, "font-family"); idx != -1 {
		rest := styleAttr[idx+len("font-family"):]
		if colon := strings.Index(rest, ":"); colon != -1 {
			val := strings.TrimSpace(rest[colon+1:])
			if semi := strings.Index(val, ";"); semi != -1 {
				val = strings.TrimSpace(val[:semi])
			}
			raw = val
		}
	}
	if raw == "" {
		raw = strings.TrimSpace(faceAttr)
	}
	if raw == "" {
		return ""
	}
	// Take first font in comma-separated stack and strip quotes
	first := strings.Split(raw, ",")[0]
	first = strings.Trim(strings.TrimSpace(first), `"'`)
	if first == "" {
		return ""
	}
	// Map generic CSS families cleanly
	switch strings.ToLower(first) {
	case "serif":
		return "Times New Roman"
	case "sans-serif":
		return "Arial"
	case "monospace":
		return "Courier New"
	}
	return first
}

func extractFontSizeHalfPt(styleAttr, sizeAttr string) int {
	low := strings.ToLower(styleAttr)
	if idx := strings.Index(low, "font-size"); idx != -1 {
		rest := low[idx+len("font-size"):]
		if colon := strings.Index(rest, ":"); colon != -1 {
			val := strings.TrimSpace(rest[colon+1:])
			if semi := strings.Index(val, ";"); semi != -1 {
				val = strings.TrimSpace(val[:semi])
			}
			if m := rePtVal.FindStringSubmatch(val); len(m) == 2 {
				if pt, err := strconv.ParseFloat(m[1], 64); err == nil && pt >= 7 && pt <= 48 {
					return int(math.Round(pt * 2))
				}
			}
			if m := rePxVal.FindStringSubmatch(val); len(m) == 2 {
				if px, err := strconv.ParseFloat(m[1], 64); err == nil && px >= 9 && px <= 64 {
					return int(math.Round(px * 1.5))
				}
			}
			switch val {
			case "small", "x-small":
				return 18
			case "medium":
				return 21
			case "large":
				return 24
			case "x-large":
				return 28
			}
		}
	}
	switch strings.TrimSpace(sizeAttr) {
	case "1":
		return 16
	case "2":
		return 18
	case "3":
		return 21
	case "4":
		return 24
	case "5":
		return 28
	case "6":
		return 36
	}
	return 0
}
