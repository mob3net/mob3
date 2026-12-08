package app

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/host"
)

// loaderConfigFor maps the CLI options to the document loader policy.
func loaderConfigFor(o runOptions, graphicsMode frontend.GraphicsMode, interactive bool) engine.LoaderConfig {
	return engine.LoaderConfig{
		NoScripts:    o.NoJS,
		NoPDF:        o.NoPDF,
		NoImages:     graphicsMode == frontend.GraphicsNone,
		IgnoreBlocks: o.IgnoreBlocks,
		Search:       o.Search,
		UserAgent:    o.UA,
		Certs:        o.Certs,
		DeferImages:  interactive && !o.MCP,
	}
}

// execute runs one MOB3 invocation after flag parsing and validation.
func execute(o runOptions, ctrl *profileController) int {
	if err := preparePDFFile(&o); err != nil {
		fmt.Fprintf(os.Stderr, "mob3: %s\n", cleanError(err))
		return 2
	}
	if o.MemLimit > 0 {
		debug.SetMemoryLimit(int64(o.MemLimit) << 20)
	}
	if o.PNG {
		o.Dump = true
	}
	interactive := !o.Dump && frontend.IsTTY(os.Stdin) && frontend.IsTTY(os.Stdout)
	graphicsMode := frontend.ParseGraphicsMode(o.Graphics)
	if graphicsMode == frontend.GraphicsAuto {
		graphicsMode = frontend.DetectGraphics(frontend.GraphicsAuto)
	}
	hostSess := host.NewSession()
	if o.MCP && o.Process != "single" {
		// The isolated MCP server has no engine loader in the parent, so
		// validate the trust store here to keep the -certs exit code and
		// message before a child is started.
		if err := hostSess.SetCertSource(o.Certs); err != nil {
			fmt.Fprintf(os.Stderr, "mob3: -certs: %s\n", cleanError(err))
			return 2
		}
	}
	browserContext := engine.NewBrowserContext()
	if ctrl != nil {
		ctrl.hostSess = hostSess
		ctrl.browser = browserContext
		ctrl.restoreStores()
	}
	if len(o.Cookies) > 0 {
		if err := seedCLICookies(hostSess, o.CookieURL, o.Cookies); err != nil {
			fmt.Fprintf(os.Stderr, "mob3: -cookie: %s\n", cleanError(err))
			return 2
		}
	}
	budget, ok := engine.ParseLayoutBudget(o.LayoutBudget)
	if !ok {
		fmt.Fprintf(os.Stderr, "mob3: invalid -layout-budget %q (use low, standard, high or none)\n", o.LayoutBudget)
		return 2
	}
	zoomPct, ok := engine.ParseZoomPercent(o.Zoom)
	if !ok {
		fmt.Fprintf(os.Stderr, "mob3: invalid -zoom %q (use a percentage from 25 to 200)\n", o.Zoom)
		return 2
	}
	frontend.SetColorMode(frontend.DetectColorMode())
	zoomFactor := zoomPct / 100

	if o.MCP {
		return runMCP(o, ctrl, hostSess, browserContext, graphicsMode, budget, zoomFactor)
	}
	loaderConfig := loaderConfigFor(o, graphicsMode, interactive)
	loader, err := engine.NewConfiguredLoader(hostSess, loaderConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mob3: -certs: %s\n", cleanError(err))
		return 2
	}
	if !interactive {
		return runDump(o, loader, budget, zoomFactor)
	}
	return runInteractive(o, ctrl, hostSess, loader, loaderConfig, browserContext, graphicsMode, budget, zoomFactor)
}
