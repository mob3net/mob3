package engine

import "time"

const (
	jsRedrawInterval = 250 * time.Millisecond
	// A timer-driven rebuild is spaced by this multiple of the previous
	// rebuild duration, so a dirty page spends at most about a quarter of one
	// core on style/layout work instead of one half.
	jsRebuildWaitFactor = 4
	// jsInputDefer briefly postpones due keyboard, mouse and scroll timers
	// while the user is actively moving the viewport. The deadline is extended
	// by each input command, so a scroll burst stays responsive and timers run
	// again once the burst stops.
	jsInputDefer = 200 * time.Millisecond
)

// StartJSWithHooks creates a fresh runtime for the tab's top-level frame and
// runs the page's scripts in order.
func (s *Session) StartJSWithHooks(page *Page, h SessionHooks) {
	s.startJSFrame(s.Frame, page, h)
}

// startJSFrame creates the runtime owned by f and runs page's scripts in order.
func (s *Session) startJSFrame(f *Frame, page *Page, h SessionHooks) {
	if f == nil {
		return
	}
	if f == s.Frame {
		s.jsRun.Store(nil)
	}
	f.stopJS()
	if s.NoJS || page == nil {
		return
	}
	j := NewJSRuntime(h.NewJSHost(f), page)
	if s.JSPageBudget > 0 {
		j.SetPageBudget(s.JSPageBudget)
	}
	f.JS = j
	if f == s.Frame {
		s.jsRun.Store(j)
	}
	if s.sessionIn != nil {
		j.StartPageAsync(page)
	} else {
		j.StartPage(page)
	}
	h.SetModuleErr(j.ModuleErr())
}

// StopJS tears down the top-level frame's runtime.
func (s *Session) StopJS() {
	if s.Frame != nil {
		if s.jsRun.Load() == s.Frame.JS {
			s.jsRun.Store(nil)
		}
		s.Frame.stopJS()
	}
}

// stopJS tears down the frame's runtime.
func (f *Frame) stopJS() {
	if f == nil || f.JS == nil {
		return
	}
	f.JS.Stop()
	f.JS = nil
}

// NextJSTimerDelay returns the next frame timer or hover-rebuild deadline.
func (s *Session) NextJSTimerDelay(h SessionHooks) (time.Duration, bool) {
	if s.Frame == nil || !s.active {
		return 0, false
	}
	d, ok := s.Frame.nextJSTimerDelay(h)
	if s.JS != nil && s.JS.Dirty() {
		// A dirty DOM must not ask for an immediate wake while runJSTimers is
		// still holding it behind the coalescing window; that spins the event
		// loop until the window expires. Wake at the remaining wait instead.
		if wait := s.jsRedrawWaitRemaining(time.Now()); !ok || wait < d {
			d, ok = wait, true
		}
	}
	if now := time.Now(); s.jsInputDeferActive(now) {
		if remaining := time.Until(s.lastUserInput.Add(jsInputDefer)); remaining > d {
			d = remaining
		}
	}
	return d, ok
}

// jsRedrawWait is the minimum gap between timer-driven rebuilds. It grows with
// the previous rebuild so a slow style/layout pass cannot run back to back.
func (s *Session) jsRedrawWait() time.Duration {
	wait := jsRedrawInterval
	if d := time.Duration(jsRebuildWaitFactor) * s.LastBuild; d > wait {
		wait = d
	}
	return wait
}

// jsRedrawWaitRemaining reports how long a dirty page must still wait before
// its next timer-driven rebuild. A page that has not rebuilt yet is immediate.
func (s *Session) jsRedrawWaitRemaining(now time.Time) time.Duration {
	if s.LastRebuild.IsZero() {
		return 0
	}
	wait := s.jsRedrawWait()
	if elapsed := now.Sub(s.LastRebuild); elapsed < wait {
		return wait - elapsed
	}
	return 0
}

func (s *Session) jsInputDeferActive(now time.Time) bool {
	return !s.lastUserInput.IsZero() && now.Before(s.lastUserInput.Add(jsInputDefer))
}

func (f *Frame) nextJSTimerDelay(h SessionHooks) (time.Duration, bool) {
	if h.ConsoleOpen() {
		return 0, false
	}
	if f.JS != nil && f.JS.LoadPending() {
		return 0, true
	}
	var next time.Time
	if pending, at := h.HoverRebuild(); pending {
		next = at
	}
	if pending, at := h.ImageRebuild(); pending && (next.IsZero() || at.Before(next)) {
		next = at
	}
	if f.JS != nil {
		if d, ok := f.JS.NextTimerDelay(); ok {
			at := time.Now().Add(d)
			if next.IsZero() || at.Before(next) {
				next = at
			}
		}
	}
	if next.IsZero() {
		return 0, false
	}
	d := time.Until(next)
	if d < 0 {
		d = 0
	}
	return d, true
}

// RunJSTimers runs the frame's due timers and rebuilds when the DOM changed.
func (s *Session) RunJSTimers(h SessionHooks) bool {
	if s.Frame == nil || !s.active {
		return false
	}
	if s.jsInputDeferActive(time.Now()) {
		return false
	}
	return s.Frame.runJSTimers(s, h)
}

func (f *Frame) runJSTimers(s *Session, h SessionHooks) bool {
	now := time.Now()
	if h.ConsoleOpen() {
		return false
	}
	if f.JS != nil && f.JS.LoadPending() {
		f.JS.StepLoad()
		if f.JS.LoadPending() {
			return true
		}
	}
	rebuilt := false
	if pending, at := h.HoverRebuild(); pending && !now.Before(at) {
		h.ClearHoverRebuild()
		rebuilt = true
	}
	if pending, at := h.ImageRebuild(); pending && !now.Before(at) {
		h.ClearImageRebuild()
		rebuilt = true
	}
	if rebuilt {
		hover := s.Hover
		hoverX, hoverY := s.HoverX, s.HoverY
		h.Rebuild()
		// A hover-driven style pass can move the link under the pointer but
		// the pointer has not moved. Re-resolve the footer link at the same
		// document cell instead of leaving the footer on "Ready" until the
		// next mouse report.
		if hover >= 0 && hoverX >= 0 && hoverY >= 0 {
			s.Hover = s.LinkAt(hoverX, hoverY)
		}
		return true
	}
	if f.JS == nil {
		return false
	}
	f.JS.Tick(now)
	if h.ApplyPendingJS(false, 0, false) {
		return false
	}
	if !f.JS.Dirty() {
		return false
	}
	if s.jsRedrawWaitRemaining(time.Now()) > 0 {
		return false
	}
	f.JS.ConsumeDirty()
	h.Rebuild()
	return true
}

// FinishJSImport completes a background dynamic import for the top-level frame.
func (s *Session) FinishJSImport(task ImportTask) {
	if s.Frame != nil {
		s.Frame.finishJSImport(task)
	}
}

func (f *Frame) finishJSImport(task ImportTask) {
	if f.JS != nil {
		f.JS.FinishImport(task)
	}
}
