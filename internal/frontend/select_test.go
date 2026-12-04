package frontend

import (
	"fmt"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func selectOptions(n int) []string {
	opts := make([]string, n)
	for i := range opts {
		opts[i] = fmt.Sprintf("Option %d", i)
	}
	return opts
}

func TestSelectWheelScrollsContentNotChoice(t *testing.T) {
	st := chromeState()
	st.Height = 8 // four visible option rows
	l := &Tab{}
	l.State.Page = st
	w := &selectOverlay{selectActive: true, selectBase: st}
	w.selectView = SelectView{Options: selectOptions(12), Selected: 2, Index: 2, Top: 2}

	w.handleMouse(l, MouseEvent{Wheel: 1})
	if w.selectView.Index != 2 {
		t.Fatalf("wheel moved the highlighted choice to %d", w.selectView.Index)
	}
	if w.selectView.Top != 5 {
		t.Fatalf("wheel down top = %d, want 5", w.selectView.Top)
	}
	if layout := LayoutSelect(st, &w.selectView); layout.Top != 5 {
		t.Fatalf("wheel down layout top = %d, want 5", layout.Top)
	}

	w.handleMouse(l, MouseEvent{Wheel: -1})
	if w.selectView.Index != 2 || w.selectView.Top != 2 {
		t.Fatalf("wheel up = index %d top %d, want 2/2", w.selectView.Index, w.selectView.Top)
	}
}

func TestSelectKeyboardKeepsChoiceVisible(t *testing.T) {
	st := chromeState()
	st.Height = 8 // four visible option rows
	l := &Tab{}
	l.State.Page = st
	w := &selectOverlay{selectActive: true, selectBase: st}
	w.selectView = SelectView{Options: selectOptions(12), Selected: 2, Index: 2, Top: 6}

	// The highlight is below the visible window: the next move scrolls it back
	// into view.
	w.handleKey(l, "down")
	if w.selectView.Index != 3 || w.selectView.Top != 3 {
		t.Fatalf("down = index %d top %d, want 3/3", w.selectView.Index, w.selectView.Top)
	}

	// Moving down past the bottom keeps the choice on the last visible row.
	for i := 0; i < 7; i++ {
		w.handleKey(l, "down")
	}
	if w.selectView.Index != 10 || w.selectView.Top != 7 {
		t.Fatalf("bottom = index %d top %d, want 10/7", w.selectView.Index, w.selectView.Top)
	}

	// Moving back up scrolls once the choice leaves the top.
	w.handleKey(l, "up")
	w.handleKey(l, "up")
	if w.selectView.Index != 8 || w.selectView.Top != 7 {
		t.Fatalf("up = index %d top %d, want 8/7", w.selectView.Index, w.selectView.Top)
	}
	w.handleKey(l, "up")
	if w.selectView.Index != 7 || w.selectView.Top != 7 {
		t.Fatalf("up past top = index %d top %d, want 7/7", w.selectView.Index, w.selectView.Top)
	}
}

func TestSelectOpensAtSelected(t *testing.T) {
	st := chromeState()
	st.Height = 8
	l := &Tab{}
	l.State.Page = st
	w := &selectOverlay{}
	w.start(l, protocol.Select{Options: selectOptions(12), Selected: 8})
	if w.selectView.Index != 8 || w.selectView.Top != 8 {
		t.Fatalf("open = index %d top %d, want 8/8", w.selectView.Index, w.selectView.Top)
	}
}
