package engine

import (
	"context"
	"net/url"
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// LoadPDF opens one local PDF supplied by the app. The engine receives bytes
// and display metadata, never a filesystem path.
func (b *Session) LoadPDF(v protocol.LoadPDF) {
	if b.loader == nil {
		b.status = "PDF viewer is unavailable"
		b.draw()
		return
	}
	u, _ := url.Parse("about:local-pdf")
	entryID, historyPush := b.EntryID, v.Push
	if v.Push || entryID == 0 {
		entryID = b.nextHistoryID()
		historyPush = true
	}
	b.pageStopped = false
	b.sentPlacements = nil
	b.clearInputFocus()
	b.clearControlFocus()
	b.suspendCurrentPage()
	b.cancelDeferredImageLoad()
	b.ImagesPaused = false
	b.applyImageCap()
	b.loader.BeginPage()
	b.status = "Loading PDF … (Esc stops)"
	b.clearSelection()

	name := strings.TrimSpace(v.Name)
	load := func(ctx context.Context, method, target string, body []byte, contentType string) (*Page, error) {
		page := b.loader.LoadPDFPage(ctx, v.Data, u, 200, false, name)
		if page != nil && name != "" && (page.Title == "" || page.Title == "PDF document") {
			page.Title = name
		}
		return page, nil
	}
	b.BeginLoad(load, u, protocol.MethodGet, u.String(), nil, "", entryID, historyPush, 0, false)
}
