package engine

import (
	"context"
	"net/url"
	"testing"

	"github.com/mob3net/mob3/v7/internal/host"
)

func TestLoaderReturnsHostClassifiedDownload(t *testing.T) {
	loader, target := downloadFixtureLoader(t, "audio/mpeg", "track.mp3")
	page, err := loader.LoadRequest(context.Background(), "GET", target, nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if page == nil || !page.Download || page.DownloadName != "track.mp3" {
		t.Fatalf("page = %+v, want classified download", page)
	}
	if page.Root != nil || page.RawHTML != "" {
		t.Fatalf("download assembled a page: root=%v html=%q", page.Root != nil, page.RawHTML)
	}
	if page.URL == nil || page.URL.String() != target {
		t.Fatalf("download URL = %v, want %s", page.URL, target)
	}
}

func TestLoaderPDFKeepsContentDispositionName(t *testing.T) {
	data := pdfSimpleDoc("BT /F1 12 Tf 20 180 Td (Hello) Tj ET", "")
	u, err := url.Parse("https://fixture.test/api/files/download")
	if err != nil {
		t.Fatal(err)
	}
	h := &fixtureHost{
		Session: host.NewSession(),
		docs: map[string]fixtureDoc{
			u.String(): {
				data: data, ctype: "application/pdf", status: 200,
				downloadName: "Quarterly report.pdf",
			},
		},
	}
	loader := NewLoader(h)
	page, err := loader.LoadRequest(context.Background(), "GET", u.String(), nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if page == nil || page.PDF == nil {
		t.Fatalf("page = %+v, want a PDF document", page)
	}
	if page.DownloadName != "Quarterly report.pdf" {
		t.Fatalf("download name = %q", page.DownloadName)
	}
	if page.Title != "Quarterly report.pdf" {
		t.Fatalf("title = %q", page.Title)
	}
}

func TestLoaderPDFDownloadKeepsDispositionName(t *testing.T) {
	data := pdfSimpleDoc("BT /F1 12 Tf 20 180 Td (Hello) Tj ET", "")
	u, err := url.Parse("https://fixture.test/api/files/download")
	if err != nil {
		t.Fatal(err)
	}
	h := &fixtureHost{
		Session: host.NewSession(),
		docs: map[string]fixtureDoc{
			u.String(): {
				data: data, ctype: "application/pdf", status: 200,
				downloadName: "Quarterly report.pdf",
			},
		},
	}
	loader := NewLoader(h)
	loader.NoPDF = true
	page, err := loader.LoadRequest(context.Background(), "GET", u.String(), nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if page == nil || !page.Download {
		t.Fatalf("page = %+v, want a download placeholder", page)
	}
	if page.DownloadName != "Quarterly report.pdf" {
		t.Fatalf("download name = %q", page.DownloadName)
	}
}
