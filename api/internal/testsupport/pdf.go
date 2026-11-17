package testsupport

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
)

// PDF writes a PDF with one page per text, each drawn with a standard font so
// pdftotext extracts it (ADR-0023). The file is built here instead of being committed as
// a fixture: the tests need PDFs of 1 and of 300 pages, and a generator says what is in
// them in one line.
func PDF(texts ...string) []byte {
	pages := make([]pdfPage, len(texts))
	for i, text := range texts {
		pages[i] = pdfPage{content: textContent(text), font: true}
	}
	return pdfFile(pages)
}

// ScannedPDF writes a PDF of n pages that hold a photograph and no text at all, which is
// what a PDF out of a scanner looks like to an extractor.
func ScannedPDF(n int) []byte {
	pages := make([]pdfPage, n)
	for i := range pages {
		pages[i] = pdfPage{content: "q 612 0 0 792 0 0 cm /Im0 Do Q\n", image: scan()}
	}
	return pdfFile(pages)
}

// textContent draws the text at the top of the page, 14 points, one line. The string is
// written in the encoding the font declares, so an accent reaches the extractor as the
// one character it is.
func textContent(text string) string {
	escaped := strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(winAnsi(text))
	return fmt.Sprintf("BT /F1 14 Tf 72 720 Td (%s) Tj ET\n", escaped)
}

// punctuation is the part of WinAnsiEncoding that is not Latin-1: the characters of a
// slide deck that a page of this fixture may carry.
var punctuation = map[rune]byte{
	'\u2013': 0x96, '\u2014': 0x97, '\u2018': 0x91, '\u2019': 0x92,
	'\u201c': 0x93, '\u201d': 0x94, '\u2026': 0x85, '\u2022': 0x95,
}

// winAnsi encodes text as the single bytes WinAnsiEncoding gives them. A character it
// cannot carry panics instead of becoming a question mark: a fixture that quietly
// changed the text would prove the wrong claim.
func winAnsi(text string) string {
	out := make([]byte, 0, len(text))
	for _, r := range text {
		switch {
		case r < 0x80 || (r >= 0xa0 && r <= 0xff):
			out = append(out, byte(r))
		default:
			b, ok := punctuation[r]
			if !ok {
				panic(fmt.Sprintf("pdf: %q is outside WinAnsiEncoding", r))
			}
			out = append(out, b)
		}
	}
	return string(out)
}

// scan is a JPEG the size of a thumbnail, standing for a scanned page: what matters to
// the extraction is that the page's only content is an image.
func scan() []byte {
	img := image.NewGray(image.Rect(0, 0, 8, 8))
	for i := range img.Pix {
		img.Pix[i] = uint8(i * 3)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		panic(err)
	}
	_ = color.Gray{}
	return buf.Bytes()
}

type pdfPage struct {
	content string
	font    bool
	image   []byte
}

// pdfFile assembles the objects, the page tree and the cross-reference table. The offsets
// are counted as the bytes are written, so the file is one a reader accepts without
// having to rebuild its index.
func pdfFile(pages []pdfPage) []byte {
	var buf bytes.Buffer
	var offsets []int
	object := func(body string) int {
		offsets = append(offsets, buf.Len())
		id := len(offsets)
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, body)
		return id
	}
	stream := func(dict, data string) int {
		offsets = append(offsets, buf.Len())
		id := len(offsets)
		fmt.Fprintf(&buf, "%d 0 obj\n<< %s /Length %d >>\nstream\n%s\nendstream\nendobj\n", id, dict, len(data), data)
		return id
	}

	buf.WriteString("%PDF-1.7\n")
	// Objects are numbered in the order they are written: the font, then two or three
	// per page, then the page tree. Each page names the tree as its parent, so the
	// tree's id is counted before anything is written.
	treeID := 2
	for _, p := range pages {
		treeID += 2
		if p.image != nil {
			treeID++
		}
	}
	font := object("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	pageIDs := make([]int, len(pages))
	for i, p := range pages {
		content := stream("", p.content)
		resources := "<< >>"
		switch {
		case p.font:
			resources = fmt.Sprintf("<< /Font << /F1 %d 0 R >> >>", font)
		case p.image != nil:
			img := stream(fmt.Sprintf("/Type /XObject /Subtype /Image /Width 8 /Height 8 "+
				"/ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /DCTDecode"), string(p.image))
			resources = fmt.Sprintf("<< /XObject << /Im0 %d 0 R >> >>", img)
		}
		pageIDs[i] = object(fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 612 792] "+
			"/Resources %s /Contents %d 0 R >>", treeID, resources, content))
	}
	kids := make([]string, len(pageIDs))
	for i, id := range pageIDs {
		kids[i] = fmt.Sprintf("%d 0 R", id)
	}
	tree := object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pageIDs)))
	if tree != treeID {
		panic(fmt.Sprintf("pdf: the page tree is object %d and every page names %d as its parent", tree, treeID))
	}
	root := object(fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R >>", tree))

	start := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, root, start)
	return buf.Bytes()
}
