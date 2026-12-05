package engine

import (
	"os"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestSessionLoadPDF(t *testing.T) {
	data, err := os.ReadFile("testdata/pdf/report.pdf")
	if err != nil {
		t.Fatal(err)
	}
	b := newTestSession(80, 24)
	b.LoadPDF(protocol.LoadPDF{Data: data, Name: "report.pdf", Push: true})
	res := <-b.LoadCh
	b.finishLoad(res)
	if b.Page == nil || b.Page.PDF == nil {
		t.Fatal("PDF page was not applied")
	}
	if b.URL == nil || b.URL.String() != "about:local-pdf" {
		t.Fatalf("URL = %v", b.URL)
	}
	if !strings.Contains(b.Page.PDF.Text(), "Quarterly summary") {
		t.Fatalf("text = %q", b.Page.PDF.Text())
	}
	if b.Page.Title != "Quarterly summary" {
		t.Fatalf("title = %q", b.Page.Title)
	}
}
