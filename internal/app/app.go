// Package app wires the command line to the browser session. It owns flag
// parsing, validation and dispatch; the engine lives in internal/engine and the
// terminal in internal/frontend.
package app

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
)

// Version is the MOB3 release version reported by -version. It is set at
// build time with -ldflags "-X github.com/mob3net/mob3/v7/internal/app.Version=v1.2.3" and
// remains "dev" for local builds that do not pass a version.
var Version = "dev"

// Run executes the MOB3 command line and returns a process exit code.
func Run(args []string) int {
	engine.SetBuildVersion(Version)
	fs := flag.NewFlagSet("mob3", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	dump := fs.Bool("dump", false, "render the page to stdout and exit")
	pngOut := fs.Bool("png", false, "write a PNG screenshot of the page to stdout (implies -dump)")
	widthFlag := fs.Int("width", 0, "layout width in columns (default: terminal width or 100)")
	heightFlag := fs.Int("height", 0, "layout viewport height in rows and output limit (0 = full page)")
	pdfPage := fs.String("pdf-page", "auto", "PDF page for dump/PNG: auto, all, or a page number")
	pdfFile := fs.String("pdf-file", "", "open one local PDF file (explicit path; no file: URLs)")
	noFileTransfer := fs.Bool("no-file-transfer", false, "disable local PDF input, uploads and download writes")
	noColor := fs.Bool("no-color", false, "disable ANSI colors in dump mode")
	forceColor := fs.Bool("color", false, "force ANSI colors in dump mode")
	ua := fs.String("ua", "", "custom User-Agent (default MOB3/1.0 (+terminal; +https://mob3.net))")
	var cookies cookieFlag
	fs.Var(&cookies, "cookie", "add a cookie for the URL argument's host as `NAME=VALUE`; repeat the flag or separate pairs with ';'")
	certs := fs.String("certs", "system", "TLS trust store: system or embedded")
	search := fs.String("search", engine.DefaultSearchURL, "search URL template with %s; empty disables search fallback")
	showVersion := fs.Bool("version", false, "print the version and exit")
	graphics := fs.String("graphics", "none", "image mode: none, auto, kitty, iterm, sixel or blocks")
	fs.StringVar(graphics, "g", "none", "alias for -graphics")
	noJS := fs.Bool("no-js", false, "disable page JavaScript")
	noPDF := fs.Bool("no-pdf", false, "disable the built-in PDF text viewer")
	noUnicode := fs.Bool("no-unicode", false, "use ASCII glyphs in MOB3 chrome and form controls")
	reader := fs.Bool("reader", false, "start in reader mode")
	dark := fs.Bool("dark", false, "start in dark mode")
	ignoreBlocks := fs.Bool("ignore-blocks", false, "load anti-bot/CAPTCHA pages instead of the blocked page")
	home := fs.String("home", "about:home", "home URL opened at startup and by the Home button")
	textScale := fs.String("text-scale", "auto", "kitty scaled text: auto or off")
	memLimit := fs.Int("mem-limit", 0, "soft memory limit per process in MB; in single mode all tabs share that one process, while per-tab mode gives each tab child its own limit; also sets the 25% JS, 12% image, 3% SVG, 3% cache and 12% history budgets (0 leaves it unlimited and honors GOMEMLIMIT)")
	layoutBudget := fs.String("layout-budget", "standard", "layout limits: low, standard, high or none")
	zoomFlag := fs.String("zoom", "100", "layout zoom percent from 25 to 200 (e.g. 150 or 150%)")
	toolbar := fs.String("toolbar", "full", "toolbar layout: full or minimal (minimal hides navigation, help, config, profile, zoom and downloads)")
	processMode := fs.String("process", "per-tab", "engine process placement: per-tab (one child engine process per interactive tab or MCP session) or single (one process; lowest memory and constrained hosts)")
	profilePath := fs.String("profile", "", "load an existing profile file (default: the standard location when a profile exists)")
	noProfile := fs.Bool("no-profile", false, "do not load or save a profile for this run")
	mcpMode := fs.Bool("mcp", false, "run the MCP automation server on stdin/stdout")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] [url]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "MOB3 %s — A small terminal browser with its own HTML/CSS engine.\n", Version)
		fmt.Fprintf(os.Stderr, "License: AGPL-3.0-only\n")
		fmt.Fprintf(os.Stderr, "Copyright (c) 2026 Milos Stojanovic\n\n")
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n  %s https://example.com\n  %s -dump -width 120 about:help\n  %s -dump -no-color https://go.dev\n", os.Args[0], os.Args[0], os.Args[0])
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Println(Version)
		return 0
	}
	if *heightFlag < 0 {
		fmt.Fprintln(os.Stderr, "mob3: -height must be 0 or positive")
		return 2
	}
	if *memLimit < 0 {
		fmt.Fprintln(os.Stderr, "mob3: -mem-limit must be 0 or positive")
		return 2
	}
	if strings.TrimSpace(*pdfFile) != "" {
		switch {
		case *noFileTransfer:
			fmt.Fprintln(os.Stderr, "mob3: -pdf-file and -no-file-transfer are mutually exclusive")
			return 2
		case *mcpMode:
			fmt.Fprintln(os.Stderr, "mob3: -pdf-file is not available with -mcp")
			return 2
		case fs.NArg() > 0:
			fmt.Fprintln(os.Stderr, "mob3: -pdf-file cannot be combined with a URL")
			return 2
		}
	}
	placement := strings.ToLower(strings.TrimSpace(*processMode))
	if placement != "single" && placement != "per-tab" {
		fmt.Fprintln(os.Stderr, "mob3: -process must be single or per-tab")
		return 2
	}
	toolbarMode := strings.ToLower(strings.TrimSpace(*toolbar))
	if toolbarMode != "full" && toolbarMode != "minimal" {
		fmt.Fprintln(os.Stderr, "mob3: -toolbar must be full or minimal")
		return 2
	}
	// 0 keeps every page for a dump and page 1 for a PNG; -1 means all pages.
	pdfPageSel := 0
	switch strings.ToLower(strings.TrimSpace(*pdfPage)) {
	case "", "auto":
	case "all":
		pdfPageSel = -1
	default:
		n, err := strconv.Atoi(strings.TrimSpace(*pdfPage))
		if err != nil || n < 1 {
			fmt.Fprintln(os.Stderr, "mob3: -pdf-page must be auto, all, or a page number")
			return 2
		}
		pdfPageSel = n
	}
	start := *home
	if strings.TrimSpace(start) == "" {
		start = "about:home"
	}
	if fs.NArg() > 0 {
		start = fs.Arg(0)
	}
	o := runOptions{
		Dump: *dump, PNG: *pngOut, Width: *widthFlag, Height: *heightFlag,
		PDFPage: pdfPageSel, PDFPageLabel: strings.TrimSpace(*pdfPage),
		PDFFile: strings.TrimSpace(*pdfFile), NoFileTransfer: *noFileTransfer,
		NoColor: *noColor, Color: *forceColor, UA: *ua, Certs: *certs,
		Search: *search, Graphics: *graphics, NoJS: *noJS, NoPDF: *noPDF,
		Reader: *reader, Dark: *dark, IgnoreBlocks: *ignoreBlocks,
		Home: *home, TextScale: *textScale, MemLimit: *memLimit,
		LayoutBudget: *layoutBudget, Zoom: *zoomFlag, MCP: *mcpMode,
		Toolbar:   toolbarMode,
		ViewPrefs: protocol.DefaultViewPrefs,
		Process:   placement, Target: start, Profile: *profilePath,
		NoProfile: *noProfile, TargetSet: fs.NArg() > 0, NoUnicode: *noUnicode,
		Theme: theme.DefaultTheme(),
	}
	o.Explicit = make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { o.Explicit[f.Name] = true })
	if len(cookies) > 0 {
		cookieURL, err := cliCookieTarget(start, fs.NArg() > 0)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mob3: -cookie: %s\n", cleanError(err))
			return 2
		}
		cookieValues, err := parseCLICookies(cookies, cookieURL)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mob3: -cookie: %s\n", cleanError(err))
			return 2
		}
		o.CookieURL, o.Cookies = cookieURL, cookieValues
	}
	if o.Explicit["g"] {
		o.Explicit["graphics"] = true
	}
	if o.PDFFile != "" {
		if o.Profile != "" {
			fmt.Fprintln(os.Stderr, "mob3: -pdf-file and -profile are mutually exclusive")
			return 2
		}
		// A local PDF is a one-document view; do not probe, load or save the
		// user's profile.
		o.NoProfile = true
	}
	if o.Profile != "" && o.NoProfile {
		fmt.Fprintln(os.Stderr, "mob3: -profile and -no-profile are mutually exclusive")
		return 2
	}
	if os.Getenv(processWorkerEnv) == "1" {
		return runProcessWorker(o)
	}
	interactive := !o.Dump && !o.PNG && !o.MCP &&
		frontend.IsTTY(os.Stdin) && frontend.IsTTY(os.Stdout)
	if o.Profile != "" && !interactive && !o.MCP {
		fmt.Fprintln(os.Stderr, "mob3: -profile is only available in interactive mode or with -mcp")
		return 2
	}
	var ctrl *profileController
	if o.MCP && o.Profile != "" {
		c, err := prepareMCPProfile(o.Profile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mob3: %s\n", cleanError(err))
			return 2
		}
		ctrl = c
		defer ctrl.Close()
	}
	if interactive {
		ctrl = prepareProfile(&o)
		if ctrl != nil && ctrl.State() == frontend.ProfileBusy {
			if !promptContinueLocked(ctrl.LockPath()) {
				ctrl.Close()
				return 0
			}
		}
		if ctrl != nil && !o.TargetSet {
			o.Target = o.Home
			if strings.TrimSpace(o.Target) == "" {
				o.Target = "about:home"
			}
		}
	}
	engine.SetNoUnicode(o.NoUnicode)
	frontend.SetNoUnicode(o.NoUnicode)
	engine.SetTheme(o.Theme)
	frontend.SetTheme(o.Theme, o.ThemeJSON)
	frontend.SetMinimalToolbar(o.Toolbar == "minimal")
	frontend.SetKeymap(o.Keys, o.KeysName)
	return execute(o, ctrl)
}
