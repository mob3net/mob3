package app

import (
	"bytes"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/engine"
)

// fixturePage serves an in-memory HTML document for dump tests. Top-level
// data: documents are not supported, so tests use a loopback server and keep
// the real flag and loader path.
func fixturePage(t *testing.T, html string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, html)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// runCaptured runs Run while capturing stdout.
func runCaptured(t *testing.T, args []string) (int, []byte) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	code := Run(args)
	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	r.Close()
	return code, out
}

func TestRunVersion(t *testing.T) {
	old := Version
	Version = "v9.9.9"
	defer func() { Version = old }()

	code, out := runCaptured(t, []string{"-version"})
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if string(out) != "v9.9.9\n" {
		t.Fatalf("version output = %q", out)
	}
}

func TestRunHelpShowsVersionLicenseCopyrightAndGraphicsAlias(t *testing.T) {
	old := Version
	Version = "v9.9.9"
	defer func() { Version = old }()

	oldErr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	code := Run([]string{"-h"})
	w.Close()
	os.Stderr = oldErr
	out, _ := io.ReadAll(r)
	r.Close()
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	text := string(out)
	for _, want := range []string{"v9.9.9", "AGPL-3.0-only", "2026 Milos Stojanovic", "-graphics", "-g"} {
		if !strings.Contains(text, want) {
			t.Errorf("help output missing %q:\n%s", want, text)
		}
	}
}

func TestRunGraphicsAlias(t *testing.T) {
	src := `<html><body><p>alias</p></body></html>`
	code, out := runCaptured(t, []string{"-dump", "-no-color", "-g", "none", fixturePage(t, src)})
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !bytes.Contains(out, []byte("alias")) {
		t.Fatalf("dump output = %q", out)
	}
}

func TestRunDump(t *testing.T) {
	src := `<html><body><p>hello from data</p></body></html>`
	code, out := runCaptured(t, []string{"-dump", "-no-color", fixturePage(t, src)})
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !bytes.Contains(out, []byte("hello from data")) {
		t.Fatalf("dump output = %q", out)
	}
}

// runCapturedStderr runs Run while capturing stdout and stderr.
func runCapturedStderr(t *testing.T, args []string) (int, []byte) {
	t.Helper()
	oldErr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	code, _ := runCaptured(t, args)
	w.Close()
	os.Stderr = oldErr
	msg, _ := io.ReadAll(r)
	r.Close()
	return code, msg
}

func TestRunDumpReportsBlockedPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(403)
		_, _ = io.WriteString(w, `<html><head><title>Just a moment...</title></head><body>cf_chl_opt</body></html>`)
	}))
	defer srv.Close()

	code, msg := runCapturedStderr(t, []string{"-dump", "-no-color", "-width", "80", srv.URL})
	if code != exitBlocked {
		t.Fatalf("exit code = %d, want %d", code, exitBlocked)
	}
	if !strings.Contains(string(msg), "mob3: blocked: challenge (HTTP 403)") || !strings.Contains(string(msg), "-ignore-blocks") {
		t.Fatalf("stderr = %q", msg)
	}

	code, msg = runCapturedStderr(t, []string{"-dump", "-no-color", "-width", "80", "-ignore-blocks", srv.URL})
	if code != 0 {
		t.Fatalf("-ignore-blocks exit code = %d, want 0", code)
	}
	if strings.Contains(string(msg), "mob3: blocked:") {
		t.Fatalf("-ignore-blocks stderr = %q", msg)
	}
}

func TestRunDumpHeightLimit(t *testing.T) {
	var sb strings.Builder
	for i := 1; i <= 20; i++ {
		sb.WriteString("<p>line")
		sb.WriteString(strconv.Itoa(i))
		sb.WriteString("</p>")
	}
	src := "<html><body>" + sb.String() + "</body></html>"
	code, out := runCaptured(t, []string{"-dump", "-no-color", "-width", "40", "-height", "5", fixturePage(t, src)})
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if got := strings.Count(string(out), "\n"); got > 5 {
		t.Fatalf("dump height = %d lines, want at most 5:\n%s", got, out)
	}
	if !bytes.Contains(out, []byte("line1")) {
		t.Fatalf("dump missing first text: %q", out)
	}
	if bytes.Contains(out, []byte("line20")) {
		t.Fatal("dump was not cropped by -height")
	}
}

func TestRunDumpPDFFile(t *testing.T) {
	code, out := runCaptured(t, []string{"-dump", "-no-color", "-pdf-file", "../engine/testdata/pdf/report.pdf"})
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !bytes.Contains(out, []byte("Quarterly summary")) {
		t.Fatalf("dump missing PDF text: %q", out)
	}
}

func TestRunPDFFileValidation(t *testing.T) {
	dir := t.TempDir()
	invalid := filepath.Join(dir, "invalid.pdf")
	if err := os.WriteFile(invalid, []byte("not a PDF"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-dump", "-pdf-file", "../engine/testdata/pdf/report.pdf", "-no-file-transfer"},
		{"-dump", "-pdf-file", "../engine/testdata/pdf/report.pdf", "https://example.com/"},
		{"-mcp", "-pdf-file", "../engine/testdata/pdf/report.pdf"},
		{"-dump", "-pdf-file", "../engine/testdata/pdf/report.pdf", "-profile", filepath.Join(dir, "profile.bin")},
		{"-dump", "-pdf-file", filepath.Join(dir, "missing.pdf")},
		{"-dump", "-pdf-file", invalid},
	} {
		if code, _ := runCaptured(t, args); code != 2 {
			t.Fatalf("args %v exit code = %d, want 2", args, code)
		}
	}
}

func TestRunPNGHeight(t *testing.T) {
	src := `<html><body><p>png height</p></body></html>`
	code, out := runCaptured(t, []string{"-png", "-width", "20", "-height", "5", fixturePage(t, src)})
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Dy(); got > 5*16 {
		t.Fatalf("PNG height = %d, want at most %d", got, 5*16)
	}
}

func TestRunDumpReader(t *testing.T) {
	src := `<html><body>
		<nav>Site navigation</nav>
		<article><h1>Reader article</h1>
		<p>` + strings.Repeat("Reader mode text. ", 20) + `</p>
		<img src="/pic.png" alt="A picture">
		</article>
	</body></html>`
	code, out := runCaptured(t, []string{"-dump", "-no-color", "-reader", fixturePage(t, src)})
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !bytes.Contains(out, []byte("Reader mode text")) {
		t.Fatalf("reader dump missing article: %q", out)
	}
	if bytes.Contains(out, []byte("Site navigation")) {
		t.Fatalf("reader dump kept navigation: %q", out)
	}
	if bytes.Contains(out, []byte("A picture")) {
		t.Fatalf("reader dump kept image alt text: %q", out)
	}
}

func TestRunDumpDarkChangesPalette(t *testing.T) {
	src := `<html><body><p>Dark palette text</p></body></html>`
	lightCode, light := runCaptured(t, []string{"-dump", "-color", fixturePage(t, src)})
	if lightCode != 0 {
		t.Fatalf("light exit code = %d", lightCode)
	}
	darkCode, dark := runCaptured(t, []string{"-dump", "-color", "-dark", fixturePage(t, src)})
	if darkCode != 0 {
		t.Fatalf("dark exit code = %d", darkCode)
	}
	if !bytes.Contains(dark, []byte("Dark palette text")) {
		t.Fatalf("dark dump missing page text: %q", dark)
	}
	if bytes.Equal(light, dark) {
		t.Fatal("-dark did not change the rendered palette")
	}
}

func TestRunHome(t *testing.T) {
	code, out := runCaptured(t, []string{"-dump", "-no-color", "-home", "about:help"})
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !bytes.Contains(out, []byte("MOB3 Help")) {
		t.Fatalf("home dump output = %q", out)
	}
}

func TestRunRejectsLocalFile(t *testing.T) {
	code, _ := runCaptured(t, []string{"-dump", "file:///etc/passwd"})
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}

func TestRunZoomFlag(t *testing.T) {
	defer engine.SetZoom(1)
	src := `<html><body style="margin:0"><p style="margin:0 0 0 64px">indent</p></body></html>`
	page := fixturePage(t, src)
	indentOf := func(out []byte) int {
		for _, line := range strings.Split(string(out), "\n") {
			if i := strings.Index(line, "indent"); i >= 0 {
				return i
			}
		}
		return -1
	}
	code, baseOut := runCaptured(t, []string{"-dump", "-no-color", "-width", "40", page})
	if code != 0 {
		t.Fatalf("dump exit code = %d", code)
	}
	code, zoomOut := runCaptured(t, []string{"-dump", "-no-color", "-width", "40", "-zoom", "200", page})
	if code != 0 {
		t.Fatalf("zoomed dump exit code = %d", code)
	}
	baseIndent, zoomIndent := indentOf(baseOut), indentOf(zoomOut)
	if baseIndent < 0 || zoomIndent < 0 {
		t.Fatalf("indented text missing: base=%d zoom=%d", baseIndent, zoomIndent)
	}
	// 64px is 8 cells at 100% and 16 cells at 200%.
	if baseIndent != 8 || zoomIndent != 16 {
		t.Fatalf("indent = %d at 100%% and %d at 200%%, want 8 and 16", baseIndent, zoomIndent)
	}

	code, _ = runCaptured(t, []string{"-dump", "-no-color", "-zoom", "10", page})
	if code != 2 {
		t.Fatalf("invalid -zoom exit code = %d, want 2", code)
	}
}

func TestRunCertsFlag(t *testing.T) {
	code, out := runCaptured(t, []string{
		"-certs", "embedded", "-dump", "-no-color", "-width", "40",
		fixturePage(t, "<p>certs ok</p>"),
	})
	if code != 0 {
		t.Fatalf("embedded certs dump exit code = %d", code)
	}
	if !strings.Contains(string(out), "certs ok") {
		t.Fatalf("embedded certs dump output = %q", out)
	}

	code, _ = runCaptured(t, []string{
		"-certs", "bundle.pem",
		"-dump", "about:blank",
	})
	if code != 2 {
		t.Fatalf("certificate file exit code = %d, want 2", code)
	}
}

func TestRunChromeFlag(t *testing.T) {
	page := fixturePage(t, "<p>toolbar ok</p>")
	code, out := runCaptured(t, []string{"-toolbar", "minimal", "-dump", "-no-color", page})
	if code != 0 || !strings.Contains(string(out), "toolbar ok") {
		t.Fatalf("minimal toolbar dump: code=%d out=%q", code, out)
	}
	code, _ = runCaptured(t, []string{"-toolbar", "tiny", "-dump", page})
	if code != 2 {
		t.Fatalf("invalid -toolbar exit code = %d, want 2", code)
	}
}
