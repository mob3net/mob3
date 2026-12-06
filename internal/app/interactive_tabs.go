package app

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/host"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

// tabCloseGrace is how long a normal close may wait before the backend is
// force-discarded.
const (
	tabCloseGrace    = 2 * time.Second
	probeTimeout     = 10 * time.Second
	probePongTimeout = 2 * time.Second
)

// interactiveTabs owns the per-tab backends for the interactive loop. The host,
// browser context and settings stay shared; each tab gets its own loader,
// document session and budget share.
type interactiveTabs struct {
	hostSess     *host.Session
	loaderConfig engine.LoaderConfig
	home         string
	cellW, cellH int
	closeGrace   time.Duration
	themeJSON    string
	newBackend   tabBackendFactory
	backends     map[*frontend.Tab]tabBackend
	onDiscard    func(*frontend.Tab)
	onFailure    func(*frontend.Tab, string)
}

func (t *interactiveTabs) setThemeJSON(raw string) { t.themeJSON = raw }

func newInteractiveTabs(hostSess *host.Session, loaderConfig engine.LoaderConfig, home string, cellW, cellH int, newSession func(*engine.Loader, int, int) *engine.Session) *interactiveTabs {
	if strings.TrimSpace(home) == "" {
		home = "about:home"
	}
	return &interactiveTabs{
		hostSess: hostSess, loaderConfig: loaderConfig, home: home,
		cellW: cellW, cellH: cellH, closeGrace: tabCloseGrace,
		newBackend: newInProcBackendFactory(newSession),
		backends:   make(map[*frontend.Tab]tabBackend),
	}
}

// newInit builds the per-backend geometry shared by a fresh tab and a crash
// reload.
func (t *interactiveTabs) newInit(w, h, contentTop, contentHeight int) protocol.Init {
	return protocol.Init{
		Width: w, Height: h, ContentTop: contentTop, ContentHeight: contentHeight,
		CellW: t.cellW, CellH: t.cellH, Zoom: 0,
	}
}

// attachBackend installs a backend on an existing tab and watches its process
// exit. The tab keeps its history, tab-bar slot and display state.
func (t *interactiveTabs) attachBackend(tab *frontend.Tab, backend tabBackend, id protocol.SessionID, target string) {
	tab.Session = backend.Session()
	tab.SessionID = id
	tab.Stderr = os.Stderr
	if tab.AttestedURL == nil {
		tab.AttestedURL = t.hostSess.AttestedURL
	}
	tab.TargetURL = target
	tab.Session = frontend.NewProbeSession(tab.Session, probeTimeout, probePongTimeout, func() {
		t.discard(tab)
	})
	tab.State.Clipboard = os.Stdout
	t.backends[tab] = backend
	if exited, ok := backend.(interface {
		Done() <-chan struct{}
		ExitError() error
		UserClosed() bool
	}); ok {
		go func() {
			<-exited.Done()
			if exited.UserClosed() {
				return
			}
			message := "process exited unexpectedly"
			if err := exited.ExitError(); err != nil {
				message = cleanError(err)
			}
			t.reportFailure(tab, message)
		}()
	}
}

// openWithLoader starts one tab on an existing loader and navigates to target.
func (t *interactiveTabs) openWithLoader(id protocol.SessionID, w, h, contentTop, contentHeight int, target string, loader *engine.Loader) (*frontend.Tab, error) {
	backend, err := t.newBackend(loader, id, t.newInit(w, h, contentTop, contentHeight), target)
	if err != nil {
		return nil, err
	}
	tab := &frontend.Tab{AttestedURL: t.hostSess.AttestedURL}
	t.attachBackend(tab, backend, id, target)
	return tab, nil
}

// reopen restarts a dead tab in place. The old backend has already been
// released, so this only starts and attaches a fresh session.
func (t *interactiveTabs) reopen(tab *frontend.Tab, id protocol.SessionID, w, h, contentTop, contentHeight int, target string) error {
	if tab == nil {
		return errors.New("reload: nil tab")
	}
	if backend := t.backends[tab]; backend != nil {
		t.kill(tab)
	}
	loader, err := engine.NewConfiguredLoader(t.hostSess, t.loaderConfig)
	if err != nil {
		return err
	}
	backend, err := t.newBackend(loader, id, t.newInit(w, h, contentTop, contentHeight), target)
	if err != nil {
		return err
	}
	t.attachBackend(tab, backend, id, target)
	return nil
}

func (t *interactiveTabs) setDiscard(fn func(*frontend.Tab)) {
	t.onDiscard = fn
}

func (t *interactiveTabs) setFailure(fn func(*frontend.Tab, string)) {
	t.onFailure = fn
}

func (t *interactiveTabs) reportFailure(tab *frontend.Tab, message string) {
	if t.onFailure != nil {
		t.onFailure(tab, message)
	}
}

func (t *interactiveTabs) discard(tab *frontend.Tab) {
	if t.onDiscard != nil {
		t.onDiscard(tab)
		return
	}
	t.kill(tab)
}

// open creates a fresh loader for a new tab and opens target, or the home page
// when target is empty.
func (t *interactiveTabs) open(id protocol.SessionID, w, h, contentTop, contentHeight int, target string) (*frontend.Tab, error) {
	if strings.TrimSpace(target) == "" {
		target = t.home
	}
	loader, err := engine.NewConfiguredLoader(t.hostSess, t.loaderConfig)
	if err != nil {
		return nil, err
	}
	return t.openWithLoader(id, w, h, contentTop, contentHeight, target, loader)
}

// close releases a tab's backend. If the graceful close wedges, the backend is
// force-discarded so quitting or closing a tab cannot hang the browser.
func (t *interactiveTabs) close(tab *frontend.Tab) {
	if tab == nil {
		return
	}
	if backend := t.backends[tab]; backend != nil {
		done := make(chan struct{})
		go func() {
			backend.Close()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(t.closeGrace):
			backend.Kill()
		}
		delete(t.backends, tab)
		// Close marks the child as user-closed so its late exit does not look
		// like a crash. For a tab that already died, the exit error is the
		// detail the crash view needs, so report it after the close finishes.
		if tab.Dead {
			if exited, ok := backend.(interface{ ExitError() error }); ok {
				if err := exited.ExitError(); err != nil {
					t.reportFailure(tab, cleanError(err))
				}
			}
		}
		return
	}
	if tab.Session != nil {
		_ = tab.Session.Close()
	}
}

// kill discards a tab backend without waiting for the engine to finish.
func (t *interactiveTabs) kill(tab *frontend.Tab) {
	if tab == nil {
		return
	}
	if backend := t.backends[tab]; backend != nil {
		backend.Kill()
		delete(t.backends, tab)
		return
	}
	if tab.Session != nil {
		_ = tab.Session.Close()
	}
}
