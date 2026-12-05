package engine

import (
	"context"
	"testing"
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
