package engine

// FormState is the page's current form focus. The browser still owns editing
// and submission; keeping the focus pointers in the engine makes them part of
// the page model rather than shell state.
type FormState struct {
	// InputFocus is the focused text, textarea, range or file control.
	InputFocus *Node
	// InputSelectAll marks the whole value as selected by Ctrl-A.
	InputSelectAll bool
	// ControlFocus is the focused select, checkbox, radio or button.
	ControlFocus *Node
	// ControlOption is the active option inside ControlFocus, when any.
	ControlOption *Node
	// inputEdits keeps bounded undo/redo history for edited text fields,
	// keyed by node. It is cleared when the page changes.
	inputEdits map[*Node]*inputEditHistory
	inputOrder []*Node
	// markedFocus holds the nodes carrying the CSS :focus and :focus-within
	// flags, so the next sync can clear them.
	markedFocus []*Node
}

// SyncFocusMarks updates the CSS focus markers for the focused node. Layout
// calls it before each style pass; every focus change rebuilds.
func (s *FormState) SyncFocusMarks(n *Node) {
	for _, marked := range s.markedFocus {
		marked.Focused = false
		marked.FocusWithin = false
	}
	s.markedFocus = s.markedFocus[:0]
	if n == nil {
		return
	}
	n.Focused = true
	for p := n; p != nil; p = p.Parent {
		if p.Type != ElementNode {
			continue
		}
		p.FocusWithin = true
		s.markedFocus = append(s.markedFocus, p)
	}
}

// Current returns the focused node in input-then-control order.
func (s FormState) Current() *Node {
	if s.InputFocus != nil {
		return s.InputFocus
	}
	return s.ControlFocus
}

// ClearInput drops text-input focus and any selection.
func (s *FormState) ClearInput() {
	s.InputFocus = nil
	s.InputSelectAll = false
}

// ClearInputFocus clears the focused text control, resetting its cursor and
// focus marker, and returns the previous node.
func (s *FormState) ClearInputFocus() *Node {
	s.InputSelectAll = false
	old := s.InputFocus
	if old != nil {
		s.BreakInputRun(old)
		old.InputFocused = false
		old.InputCursor = 0
		s.InputFocus = nil
	}
	return old
}

// FocusInput makes n the focused text control, resetting selection and cursor.
// It returns the previous focused node, if any.
func (s *FormState) FocusInput(n *Node) *Node {
	if s.InputFocus == n {
		return nil
	}
	s.InputSelectAll = false
	old := s.InputFocus
	if old != nil {
		old.InputFocused = false
		old.InputCursor = 0
	}
	s.InputFocus = n
	if n != nil {
		n.InputFocused = true
		n.InputCursor = len(InputValue(n))
	}
	if old != nil {
		s.BreakInputRun(old)
	}
	if n != nil {
		s.BreakInputRun(n)
	}
	return old
}

// ClearControl drops non-text control focus.
func (s *FormState) ClearControl() {
	s.ControlFocus = nil
	s.ControlOption = nil
}
