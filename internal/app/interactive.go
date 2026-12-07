package app

import (
	"fmt"
	"os"

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/fileaccess"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/host"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
)

// runInteractive boots the terminal session after flags, loader and shared
// browser context are ready. It falls back to the one-shot dump path when the
// terminal cannot enter raw mode.
func runInteractive(o runOptions, ctrl *profileController, hostSess *host.Session, loader *engine.Loader, loaderConfig engine.LoaderConfig, browserContext *engine.BrowserContext, graphicsMode frontend.GraphicsMode, budget engine.LayoutBudget, zoomFactor float64) int {
	if ctrl != nil {
		defer ctrl.Close()
	}
	stdin := os.Stdin
	state, err := frontend.MakeRaw(stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mob3: interactive mode unavailable (%s); rendering to stdout.\n", cleanError(err))
		return runDump(o, loader, budget, zoomFactor)
	}
	w, h, ok := frontend.TerminalSize(os.Stdout)
	if !ok {
		w, h = 100, 30
	}
	if o.Width > 0 {
		w = o.Width
	}
	cellW, cellH, ok := frontend.TerminalCellPixels(os.Stdout)
	if !ok || cellW <= 0 {
		cellW = 8
	}
	if !ok || cellH <= 0 {
		cellH = 16
	}
	engine.SetZoom(zoomFactor)

	sessions := newInteractiveSessionFactory(o, browserContext, budget, zoomFactor, cellW, cellH, graphicsMode)
	tabs := newInteractiveTabs(hostSess, loaderConfig, o.Home, cellW, cellH, sessions.newSession)
	tabs.setThemeJSON(o.ThemeJSON)
	if o.Process == "per-tab" {
		tabs.newBackend = newProcessBackendFactory(
			hostSess, browserContext, workerArgs(o, os.Args[1:]),
			capabilitiesFor(nativeGraphicsMode(graphicsMode), cellW, cellH),
			zoomFactor, int(graphicsMode), func() string { return tabs.themeJSON },
		)
	}

	presenter := frontend.NewPresenter(os.Stdout, !o.NoColor)
	presenter.EnableAsyncImages()
	presenterMode := graphicsMode
	if presenterMode == frontend.GraphicsAuto || presenterMode == frontend.GraphicsBlocks || presenterMode == frontend.GraphicsNone {
		presenterMode = frontend.DetectGraphics(frontend.GraphicsAuto)
	}
	presenter.SetGraphics(presenterMode, cellW, cellH)

	kittyKeys := frontend.KittyKeyboardEnabled()
	_, _ = os.Stdout.WriteString(enterTerminal(kittyKeys))

	stuck := make(chan *frontend.Tab, 4)
	tabs.setDiscard(func(tab *frontend.Tab) {
		select {
		case stuck <- tab:
		default:
		}
	})
	failed := make(chan frontend.TabFailure, 4)
	tabs.setFailure(func(tab *frontend.Tab, message string) {
		select {
		case failed <- frontend.TabFailure{Tab: tab, Message: message}:
		default:
		}
	})

	initialDownloadDir := ""
	initialUploadDir := ""
	if ctrl != nil {
		initialDownloadDir = ctrl.state.Settings.DownloadDir
		initialUploadDir = ctrl.state.Settings.UploadDir
	}
	access := fileaccess.New(fileaccess.Config{Enabled: !o.NoFileTransfer})
	downloads := newDownloadManager(hostSess, access, initialDownloadDir)
	defer downloads.Close()
	uploads := newUploadControl(access, hostSess, initialUploadDir)

	top, contentH := frontend.ContentBounds(h)
	loopTabs, activeTab, err := openInitialTabs(&o, ctrl, tabs, loader, w, h, top, contentH)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mob3: session: %s\n", cleanError(err))
		leaveTerminal(os.Stdout, kittyKeys, presenter)
		frontend.RestoreTerm(stdin, state)
		return 1
	}
	if len(o.PDFData) > 0 && activeTab != nil && activeTab.Session != nil {
		_ = activeTab.Session.Send(protocol.Command{Body: protocol.LoadPDF{
			Data: o.PDFData, Name: o.PDFName, Push: true,
		}})
	}

	var loop *frontend.SessionLoop
	var saveErr error
	cleanup := func() {
		if loop != nil {
			loop.CloseAll()
		}
		leaveTerminal(os.Stdout, kittyKeys, presenter)
		frontend.RestoreTerm(stdin, state)
		if saveErr != nil {
			fmt.Fprintf(os.Stderr, "mob3: profile not saved: %s\n", cleanError(saveErr))
		}
	}
	defer cleanup()

	keys := make(chan string, 32)
	go frontend.ReadKeyEvents(stdin, keys, nil)

	winch := make(chan os.Signal, 1)
	quitSig := make(chan os.Signal, 1)
	frontend.StartSignalHandlers(winch, quitSig)
	defer frontend.StopSignalHandlers(winch, quitSig)

	loop = &frontend.SessionLoop{
		Tabs: loopTabs, Active: activeTab, Presenter: presenter,
		Keys: keys, Resize: winch, Quit: quitSig, Stuck: stuck, Failed: failed,
		OpenTab:      tabs.open,
		CloseTab:     tabs.close,
		ReopenTab:    tabs.reopen,
		KillTab:      tabs.kill,
		TerminalSize: func() (int, int, bool) { return frontend.TerminalSize(os.Stdout) },
		CellW:        cellW, CellH: cellH,

		GraphicsModes:   graphicsModesFor(graphicsMode),
		CurrentGraphics: graphicsMode,
		Dark:            o.Dark,
		Theme:           o.Theme,
		ThemeJSON:       o.ThemeJSON,
		KeysJSON:        o.KeysJSON,
		ViewPrefs:       o.ViewPrefs,
		ViewPrefsSet:    true,
		ThemeUpdated: func(t theme.Theme, raw string) {
			o.Theme = t
			o.ThemeJSON = raw
			engine.SetTheme(t)
			tabs.setThemeJSON(raw)
		},
		Profile:   ctrl,
		Downloads: downloads,
		Uploads:   uploads,
	}
	if ctrl != nil {
		ctrl.capture = func() profileState { return ctrl.captureState(o, loop) }
		loop.SeedHistory(ctrl.state.History.URLs)
		loop.SeedBookmarks(ctrl.state.Bookmarks.Entries)
		presenter.SetProfileStatus(ctrl.State())
		defer func() {
			saveErr = ctrl.saveOnExit()
		}()
	} else {
		presenter.SetProfileHidden(true)
	}
	if err := loop.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "mob3: %s\n", cleanError(err))
		return 1
	}
	return 0
}

// openInitialTabs opens the explicit target, or restores the saved tab list
// around its active tab. Non-active restored tabs start on about:blank and load
// only when selected, so restoring many tabs does not fetch them all at once.
// applyRestoredTabSettings restores per-tab reader and scripting state before
// the saved page starts loading. Explicit command-line flags win over the
// stored per-tab values.
func applyRestoredTabSettings(tab *frontend.Tab, saved storedTab, o runOptions) {
	if tab == nil || tab.Session == nil {
		return
	}
	noJS := o.NoJS
	if !o.Explicit["no-js"] && saved.NoJS != nil {
		noJS = *saved.NoJS
	}
	reader := o.Reader
	if !o.Explicit["reader"] && saved.Reader != nil {
		reader = *saved.Reader
	}
	jsValue := "off"
	if noJS {
		jsValue = "on"
	}
	_ = tab.Session.Send(protocol.Command{Body: protocol.Config{
		Action: protocol.ConfigSet, Field: protocol.ConfigNoJS, Value: jsValue,
	}})
	arg := 0
	if reader {
		arg = 1
	}
	_ = tab.Session.Send(protocol.Command{Body: protocol.App{Action: protocol.AppSetReader, Arg: arg}})
	// Mirror the preference in the cached tab state so a save before the
	// background tab is first activated still writes the right values.
	flags := tab.State.Page.Flags
	if reader {
		flags |= protocol.StateReader
	} else {
		flags &^= protocol.StateReader
	}
	if noJS {
		flags |= protocol.StateJSDisabled
	} else {
		flags &^= protocol.StateJSDisabled
	}
	tab.State.Page.Flags = flags
}

func openInitialTabs(o *runOptions, ctrl *profileController, tabs *interactiveTabs, loader *engine.Loader, w, h, contentTop, contentHeight int) ([]*frontend.Tab, *frontend.Tab, error) {
	if ctrl == nil || o.TargetSet || len(ctrl.state.Tabs.Tabs) == 0 {
		tab, err := tabs.openWithLoader(1, w, h, contentTop, contentHeight, o.Target, loader)
		if err != nil {
			return nil, nil, err
		}
		return []*frontend.Tab{tab}, tab, nil
	}

	saved := ctrl.state.Tabs.Tabs
	activeIndex := ctrl.state.Tabs.Active
	if activeIndex < 0 || activeIndex >= len(saved) {
		activeIndex = 0
	}
	out := make([]*frontend.Tab, 0, len(saved))
	var active *frontend.Tab
	for i, savedTab := range saved {
		id := protocol.SessionID(i + 1)
		var tab *frontend.Tab
		var err error
		if i == activeIndex {
			tab, err = tabs.openWithLoader(id, w, h, contentTop, contentHeight, "about:blank", loader)
		} else {
			tab, err = tabs.open(id, w, h, contentTop, contentHeight, "about:blank")
		}
		if err != nil {
			if i == activeIndex {
				return nil, nil, err
			}
			continue
		}
		applyRestoredTabSettings(tab, savedTab, *o)
		tab.PendingTitle = savedTab.Title
		if i == activeIndex {
			tab.RestoreScroll = savedTab.Scroll
			tab.TargetURL = savedTab.URL
			if tab.Session != nil {
				_ = tab.Session.Send(protocol.Command{Body: protocol.Navigate{URL: savedTab.URL, Push: true}})
			}
			active = tab
		} else {
			tab.PendingURL = savedTab.URL
			tab.PendingScroll = savedTab.Scroll
		}
		out = append(out, tab)
	}
	if len(out) == 0 || active == nil {
		tab, err := tabs.openWithLoader(1, w, h, contentTop, contentHeight, o.Target, loader)
		if err != nil {
			return nil, nil, err
		}
		return []*frontend.Tab{tab}, tab, nil
	}
	return out, active, nil
}
