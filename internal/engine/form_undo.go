package engine

import "unicode/utf8"

// Per-field undo history is bounded by fields and by entries. Coalescing
// consecutive typing or deleting keeps the common case at one entry per run.
const (
	maxInputUndoFields  = 8
	maxInputUndoEntries = 50
)

type inputEditState struct {
	value string
	caret int
}

type inputEditHistory struct {
	undo      []inputEditState
	redo      []inputEditState
	lastClass string
}

// historyFor returns one field's history, creating it when asked. The oldest
// field is dropped once the per-page budget is full.
func (s *FormState) historyFor(n *Node, create bool) *inputEditHistory {
	if n == nil {
		return nil
	}
	if s.inputEdits == nil {
		if !create {
			return nil
		}
		s.inputEdits = make(map[*Node]*inputEditHistory)
	}
	if h, ok := s.inputEdits[n]; ok {
		return h
	}
	if !create {
		return nil
	}
	if len(s.inputOrder) >= maxInputUndoFields {
		oldest := s.inputOrder[0]
		s.inputOrder = s.inputOrder[1:]
		delete(s.inputEdits, oldest)
	}
	h := &inputEditHistory{}
	s.inputEdits[n] = h
	s.inputOrder = append(s.inputOrder, n)
	return h
}

// RecordInputEdit records the value before a user edit. A run of the same kind
// of edit coalesces into the snapshot that started the run.
func (s *FormState) RecordInputEdit(n *Node, before inputEditState, class string) {
	h := s.historyFor(n, true)
	coalesce := class != "" && class != "replace" && class == h.lastClass && len(h.undo) > 0
	if !coalesce {
		h.undo = append(h.undo, before)
		if len(h.undo) > maxInputUndoEntries {
			h.undo = h.undo[1:]
		}
	}
	h.redo = nil
	h.lastClass = class
}

// UndoInput restores the value before the last edit. current is the state the
// caller is leaving, so it can be replayed by redo.
func (s *FormState) UndoInput(n *Node, current inputEditState) (inputEditState, bool) {
	h := s.historyFor(n, false)
	if h == nil || len(h.undo) == 0 {
		return inputEditState{}, false
	}
	state := h.undo[len(h.undo)-1]
	h.undo = h.undo[:len(h.undo)-1]
	h.redo = append(h.redo, current)
	if len(h.redo) > maxInputUndoEntries {
		h.redo = h.redo[1:]
	}
	h.lastClass = ""
	return state, true
}

// RedoInput replays one undone edit.
func (s *FormState) RedoInput(n *Node, current inputEditState) (inputEditState, bool) {
	h := s.historyFor(n, false)
	if h == nil || len(h.redo) == 0 {
		return inputEditState{}, false
	}
	state := h.redo[len(h.redo)-1]
	h.redo = h.redo[:len(h.redo)-1]
	h.undo = append(h.undo, current)
	if len(h.undo) > maxInputUndoEntries {
		h.undo = h.undo[1:]
	}
	h.lastClass = ""
	return state, true
}

// BreakInputRun ends the current coalescing run without touching the value.
func (s *FormState) BreakInputRun(n *Node) {
	if h := s.historyFor(n, false); h != nil {
		h.lastClass = ""
	}
}

// ClearInputHistory drops every field's undo state when the page changes.
func (s *FormState) ClearInputHistory() {
	s.inputEdits = nil
	s.inputOrder = nil
}

func inputState(n *Node) inputEditState {
	value := InputValue(n)
	caret := n.InputCursor
	if caret < 0 || caret > len(value) {
		caret = len(value)
	}
	return inputEditState{value: value, caret: caret}
}

// inputEditClass groups edits that should undo together.
func inputEditClass(k string, selectAll bool) string {
	if selectAll {
		return "replace"
	}
	switch k {
	case "backspace", "alt-backspace", "ctrl-backspace", "ctrl-w":
		return "back"
	case "delete", "alt-delete", "ctrl-delete", "alt-d", "ctrl-k":
		return "forward"
	case "ctrl-u":
		return "clear"
	}
	if utf8.RuneCountInString(k) == 1 {
		r, _ := utf8.DecodeRuneInString(k)
		if r >= 32 && r != 127 {
			return "type"
		}
	}
	return ""
}
