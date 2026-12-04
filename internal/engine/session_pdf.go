package engine

// Session-side PDF integration: page tracking for the footer status line and
// the download shortcut. The document reader and its HTML live in pdf*.go;
// this file only maps the rendered pages back to the viewport.

import (
	"fmt"

	"github.com/mob3net/mob3/v7/internal/textwidth"
)

// updatePDFPageStarts records the layout row where each PDF page begins. The
// footer uses these offsets to report the page under the viewport as the user
// scrolls. Called after every layout pass.
func (b *Session) updatePDFPageStarts() { b.UpdatePDFPageStarts() }

// pdfPageNumber returns the page shown at the top of the viewport, or 0 when
// the current document is not a PDF.
func (b *Session) pdfPageNumber() int { return b.PDFPageNumber() }

// downloadCurrentPDF opens the curl dialog for the current PDF document. It
// does nothing unless the PDF viewer is showing.
func (b *Session) downloadCurrentPDF() {
	if b.Page == nil || b.Page.PDF == nil {
		return
	}
	u := b.URL
	if u == nil {
		u = b.Page.URL
	}
	if u == nil {
		b.status = "This PDF has no download URL"
		return
	}
	switch u.Scheme {
	case "http", "https", "file":
	default:
		b.status = "This PDF has no download URL"
		return
	}
	name := PDFDisplayName(u)
	if name == "" {
		name = "document.pdf"
	}
	b.showDownload(u.String(), name)
	b.status = "Download — y copies the curl command"
}

// pdfFooterLine builds the footer status line for a PDF page and returns the
// download hint separately so it can be drawn as a clickable label. The hint is
// dropped on terminals too narrow to hold it.
func (b *Session) pdfFooterLine(avail int) (text, hint string, hintCell int, ok bool) {
	if b.Page == nil || b.Page.PDF == nil || len(b.Page.PDF.Pages) == 0 || avail <= 0 {
		return "", "", 0, false
	}
	u := b.URL
	if u == nil {
		u = b.Page.URL
	}
	name := PDFDisplayName(u)
	if name == "" {
		name = "PDF"
	}
	base := fmt.Sprintf(" Page %d/%d", b.PDFPageNumber(), len(b.Page.PDF.Pages))
	full := base + " (S -> Download " + name + ")"
	if textwidth.StringWidth(full) <= avail {
		return full, "(S -> Download " + name + ")", textwidth.StringWidth(base) + 1, true
	}
	// Shorten the file name inside the hint before giving the hint up.
	const prefix, suffix = "(S -> Download ", ")"
	room := avail - textwidth.StringWidth(base) - 1 - textwidth.StringWidth(prefix) - textwidth.StringWidth(suffix)
	if room >= 6 {
		short := textwidth.Truncate(name, room-1) + "…"
		hint := prefix + short + suffix
		if textwidth.StringWidth(base+" "+hint) <= avail {
			return base + " " + hint, hint, textwidth.StringWidth(base) + 1, true
		}
	}
	if hint := "(S)"; textwidth.StringWidth(base+" "+hint) <= avail {
		return base + " " + hint, hint, textwidth.StringWidth(base) + 1, true
	}
	if textwidth.StringWidth(base) <= avail {
		return base, "", 0, true
	}
	return textwidth.Truncate(base, avail), "", 0, true
}
