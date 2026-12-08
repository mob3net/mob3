package engine

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// AboutPageName returns the page part of an about: URL, ignoring a query.
func AboutPageName(u *url.URL) string {
	if u == nil || !strings.EqualFold(u.Scheme, "about") {
		return ""
	}
	name := u.Opaque
	if name == "" {
		name = strings.TrimPrefix(u.Path, "/")
	}
	return strings.ToLower(name)
}

// AssembleAboutPage builds one of the built-in about: pages. The caller
// supplies the version and the in-memory history snapshot; stylesheet
// collection goes through the page fetcher.
func AssembleAboutPage(ctx context.Context, fetcher PageFetcher, u *url.URL, version string, history []string, current int, noScripts bool) *Page {
	var doc string
	home := false
	switch AboutPageName(u) {
	case "blank":
		doc = blankPageHTML()
	case "help":
		doc = HelpPageHTML(version)
	case "history":
		doc = HistoryPageHTML(history, current)
	default:
		doc = startPageHTML()
		home = true
	}
	root := ParseHTMLContext(ctx, doc)
	if !noScripts {
		RemoveNoscript(root)
	}
	title := "MOB3"
	switch AboutPageName(u) {
	case "help":
		title = "Help — MOB3"
	case "history":
		title = "History — MOB3"
	}
	page := &Page{URL: u, Base: u, Root: root, Title: title, RawHTML: doc, Status: 200}
	page.Author = CollectStylesheets(ctx, fetcher, root, page.Base)
	if home && len(activeTheme.Start.Art) == 0 {
		// The normal start page uses the reader-mode stylesheet exactly, so it
		// gets the same narrow article column and typography as an extracted
		// article. It uses the built-in palette so the user theme does not
		// change it. Art-only pages provide their own theme-aware layout.
		page.Author = append(page.Author, defaultReaderRules...)
	}
	return page
}

// AssembleBlockedPage builds the generated warning page for an anti-bot or
// firewall response and collects its embedded stylesheet.
func AssembleBlockedPage(ctx context.Context, fetcher PageFetcher, finalURL *url.URL, rawHTML, reason string, status int, local bool) *Page {
	root := ParseHTMLContext(ctx, BlockedPageHTML(finalURL.String(), reason, status))
	page := &Page{
		URL: finalURL, Base: finalURL, Root: root, RawHTML: rawHTML,
		Title: "Site blocked", Status: status, Blocked: true, BlockReason: reason,
		Local: local,
	}
	// The generated page carries its own stylesheet. Collect it like any other
	// document, or the blocked page falls back to bare user-agent styles.
	page.Author = CollectStylesheets(ctx, fetcher, root, page.Base)
	return page
}

// AssemblePDFPage parses a PDF response, applies the optional one-page export
// limit and builds the extracted-text page model.
func AssemblePDFPage(ctx context.Context, fetcher PageFetcher, data []byte, finalURL *url.URL, status, pdfPage int, local bool, downloadName string) *Page {
	doc := BuildPDFDocumentContext(ctx, data)
	doc.TotalPages = len(doc.Pages)
	if pdfPage > 0 && len(doc.Pages) > 0 {
		if pdfPage > len(doc.Pages) {
			doc.Pages = nil
			doc.Note = fmt.Sprintf("Page %d does not exist; this document has %d pages.", pdfPage, doc.TotalPages)
		} else {
			// Keep PageRows/PageCells from the whole document so an exported
			// page has the same size and column it has in the book.
			doc.Pages = doc.Pages[pdfPage-1 : pdfPage]
		}
	}
	html := PDFPageHTML(doc, finalURL)
	root := ParseHTMLContext(ctx, html)
	doc.PageNodes = root.FindAll(func(n *Node) bool { return n.Attr("class") == "pdf-page" })
	page := &Page{
		URL:          finalURL,
		Base:         finalURL,
		Root:         root,
		Title:        doc.Title,
		Status:       status,
		PDF:          doc,
		Local:        local,
		DownloadName: downloadName,
		RawHTML:      "[PDF document — text extracted; the original bytes are not HTML]",
	}
	if page.Title == "" {
		page.Title = downloadName
	}
	if page.Title == "" {
		page.Title = PDFDisplayName(finalURL)
	}
	if page.Title == "" {
		page.Title = "PDF document"
	}
	doc.Title = page.Title
	page.Author = CollectStylesheets(ctx, fetcher, root, page.Base)
	return page
}

// BlockInfo describes one detected anti-bot, CAPTCHA or firewall response.
// Kind is the stable category automation can branch on; Reason is display text
// and may name the detected product.
type BlockInfo struct {
	Kind   string
	Reason string
}

// Stable block kinds. Automation clients compare Kind, never Reason, so the
// display text can change without breaking them.
const (
	BlockChallenge     = "challenge"
	BlockCaptcha       = "captcha"
	BlockBotProtection = "bot-protection"
	BlockFirewall      = "firewall"
	BlockAccessDenied  = "access-denied"
)

// BlockedResponse recognizes anti-bot/CAPTCHA/firewall roadblocks. Signatures
// name products because that is what the markup says; the kind is what tools
// should use.
func BlockedResponse(status int, body string) (bool, BlockInfo) {
	switch status {
	case 401, 403, 429, 503:
	default:
		return false, BlockInfo{}
	}
	head := strings.ToLower(body[:minInt(len(body), 24000)])
	signatures := []struct {
		key  string
		info BlockInfo
	}{
		{"cf-chl", BlockInfo{BlockChallenge, "Cloudflare browser challenge"}},
		{"challenge-platform", BlockInfo{BlockChallenge, "Cloudflare browser challenge"}},
		{"just a moment", BlockInfo{BlockChallenge, "browser challenge"}},
		{"enable javascript and cookies to continue", BlockInfo{BlockChallenge, "browser challenge"}},
		{"datadome", BlockInfo{BlockBotProtection, "DataDome bot protection"}},
		{"captcha-delivery", BlockInfo{BlockCaptcha, "CAPTCHA challenge"}},
		{"px-captcha", BlockInfo{BlockBotProtection, "PerimeterX bot protection"}},
		{"perimeterx", BlockInfo{BlockBotProtection, "PerimeterX bot protection"}},
		{"incapsula", BlockInfo{BlockFirewall, "Imperva firewall"}},
		{"sucuri website firewall", BlockInfo{BlockFirewall, "Sucuri firewall"}},
		{"pardon our interruption", BlockInfo{BlockBotProtection, "anti-bot check"}},
		{"unusual traffic", BlockInfo{BlockBotProtection, "bot check"}},
		{"verify you are a human", BlockInfo{BlockCaptcha, "human verification"}},
		{"access denied", BlockInfo{BlockAccessDenied, "access denied"}},
	}
	for _, s := range signatures {
		if strings.Contains(head, s.key) {
			return true, s.info
		}
	}
	return false, BlockInfo{}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
