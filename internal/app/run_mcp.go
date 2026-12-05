package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/host"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

// mcpStartError carries the process exit code for an initial MCP engine start
// failure. A restart reports the same message as a tool error instead.
type mcpStartError struct {
	code int
	msg  string
}

func (e *mcpStartError) Error() string { return e.msg }

// runMCP starts one headless automation session and serves the MCP transport.
// The default keeps the engine in a child process so an engine crash cannot
// take down the server; -process=single keeps it in this process. The restart
// tool replaces the engine while the host, browser context and profile stay in
// the parent.
func runMCP(o runOptions, ctrl *profileController, hostSess *host.Session, browserContext *engine.BrowserContext, graphicsMode frontend.GraphicsMode, budget engine.LayoutBudget, zoomFactor float64) int {
	start := func() (automationRunner, func(), error) {
		if o.Process == "single" {
			loader, err := engine.NewConfiguredLoader(hostSess, loaderConfigFor(o, graphicsMode, false))
			if err != nil {
				return nil, nil, &mcpStartError{code: 2, msg: "mob3: -certs: " + cleanError(err)}
			}
			auto := engine.NewAutomationWithConfig(engine.AutomationConfig{
				Loader: loader, BrowserContext: browserContext,
				Width: o.Width, Height: o.Height, Zoom: zoomFactor,
				NoJS: o.NoJS, NoPDF: o.NoPDF,
				MemLimitBytes: int64(o.MemLimit) << 20, LayoutBudget: budget,
				Home: o.Home, Reader: o.Reader, Dark: o.Dark,
			})
			auto.SetPNGEncoder(frontend.RenderPNG)
			session, err := (&protocol.InProc{EventQueue: 8}).Open(context.Background(), 1, &automationHandler{a: auto})
			if err != nil {
				return nil, nil, &mcpStartError{code: 1, msg: "mob3 mcp: session: " + cleanError(err)}
			}
			return &automationClient{s: session}, func() { _ = session.Close() }, nil
		}
		eng, err := spawnProcessEngine(hostSess, browserContext, executablePath(), os.Args[1:], nil, processWorkerConfig{
			Kind:  workerKindAutomation,
			Width: o.Width, Height: o.Height,
			Zoom: zoomFactor, Graphics: int(graphicsMode),
			TabID: 1, SessionID: 1,
		})
		if err != nil {
			return nil, nil, &mcpStartError{code: 1, msg: "mob3 mcp: engine: " + cleanError(err)}
		}
		return &automationClient{s: eng.Session(), exit: eng}, eng.Close, nil
	}
	active, stop, err := start()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		var startErr *mcpStartError
		if errors.As(err, &startErr) {
			return startErr.code
		}
		return 1
	}
	restartable := &restartableRunner{runner: active, stop: stop, start: start}
	defer restartable.close()
	saveProfile := func() (string, error) {
		if ctrl == nil {
			return "", fmt.Errorf("no profile configured; start the server with -mcp -profile PATH")
		}
		return ctrl.SaveMCPProfile()
	}
	setCookie := func(args json.RawMessage) (string, error) {
		return setMCPCookie(hostSess, args)
	}
	listCookies := func(args json.RawMessage) (string, error) {
		return listMCPCookies(hostSess, args)
	}
	runner := parentRunner{
		automationRunner: restartable, save: saveProfile,
		setCookie: setCookie, listCookies: listCookies,
	}
	ctx := context.Background()
	if err := runner.Navigate(ctx, o.Target); err != nil {
		fmt.Fprintf(os.Stderr, "mob3 mcp: initial page: %s\n", cleanError(err))
	}
	return RunMCP(runner, os.Stdin, os.Stdout, os.Stderr)
}
