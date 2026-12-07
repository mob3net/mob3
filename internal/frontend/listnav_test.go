package frontend

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestMoveListKeys(t *testing.T) {
	cases := []struct {
		key     string
		index   int
		count   int
		want    int
		handled bool
	}{
		{"up", 1, 3, 0, true},
		{"k", 1, 3, 0, true},
		{"ctrl-p", 1, 3, 0, true},
		{"down", 1, 3, 2, true},
		{"j", 1, 3, 2, true},
		{"ctrl-n", 1, 3, 2, true},
		{"home", 2, 3, 0, true},
		{"g", 2, 3, 0, true},
		{"end", 0, 3, 2, true},
		{"G", 0, 3, 2, true},
		{"up", 0, 3, 0, true},
		{"down", 2, 3, 2, true},
		{"down", 5, 3, 2, true},
		{"up", -1, 3, 0, true},
		{"end", 1, 0, 0, true},
		{"up", 1, 0, 0, true},
		{"d", 1, 3, 1, false},
		{"u", 1, 3, 1, false},
		{" ", 1, 3, 1, false},
		{"space", 1, 3, 1, false},
		{"pgdn", 1, 3, 1, false},
		{"b", 1, 3, 1, false},
		{"x", 1, 3, 1, false},
	}
	for _, c := range cases {
		got, handled := moveList(c.key, c.index, c.count)
		if got != c.want || handled != c.handled {
			t.Errorf("moveList(%q, %d, %d) = %d, %v; want %d, %v",
				c.key, c.index, c.count, got, handled, c.want, c.handled)
		}
	}
}

func TestMoveListUsesActiveKeymap(t *testing.T) {
	parsed, err := keymap.Parse([]byte(`{"bindings":{"list.down":"alt-j"}}`))
	if err != nil {
		t.Fatal(err)
	}
	SetKeymap(parsed.Map, "")
	defer SetKeymap(nil, "")
	if got, ok := moveList("alt-j", 0, 3); !ok || got != 1 {
		t.Fatalf("alt-j = %d, %v", got, ok)
	}
	if _, ok := moveList("j", 0, 3); ok {
		t.Fatal("old list key still handled")
	}
}

func TestListWindowHelpers(t *testing.T) {
	if got := listStart(0, 3, 10); got != 0 {
		t.Fatalf("listStart top = %d", got)
	}
	if got := listStart(5, 3, 10); got != 4 {
		t.Fatalf("listStart middle = %d", got)
	}
	if got := listStart(9, 3, 10); got != 7 {
		t.Fatalf("listStart bottom = %d", got)
	}
	if got := listEnsureVisible(0, 5, 3, 10); got != 0 {
		t.Fatalf("ensure top = %d", got)
	}
	if got := listEnsureVisible(5, 0, 3, 10); got != 3 {
		t.Fatalf("ensure down = %d", got)
	}
	if got := listWheelTop(5, 1, 3, 10); got != 7 {
		t.Fatalf("wheel down = %d", got)
	}
	if got := listWheelTop(0, -1, 3, 10); got != 0 {
		t.Fatalf("wheel top = %d", got)
	}
	rects := []protocol.Rect{{X: 2, Y: 4, W: 3, H: 1}, {X: 2, Y: 5, W: 3, H: 1}}
	if got, ok := listRowAt(rects, 7, 3, 5); !ok || got != 8 {
		t.Fatalf("row = %d, %v", got, ok)
	}
	if _, ok := listRowAt(rects, 7, 9, 5); ok {
		t.Fatal("outside row was accepted")
	}
	if got, changed := listHover(rects, 7, MouseEvent{Motion: true, X: 3, Y: 6}, 7); !changed || got != 8 {
		t.Fatalf("hover = %d, %v", got, changed)
	}
	if got, ok := listClick(rects, 7, MouseEvent{Press: true, Button: MouseButtonLeft, X: 3, Y: 5}); !ok || got != 7 {
		t.Fatalf("click = %d, %v", got, ok)
	}
	layout := MenuLayout{BoxX: 2, BoxY: 2, BoxW: 10, BoxH: 5, Close: protocol.Rect{X: 9, Y: 2, W: 2, H: 1}}
	if !mouseCloseHit(layout, MouseEvent{Press: true, Button: MouseButtonLeft, X: 10, Y: 3}) {
		t.Fatal("close hit was missed")
	}
	if !mouseOutside(layout, MouseEvent{Press: true, Button: MouseButtonLeft, X: 1, Y: 3}) {
		t.Fatal("outside click was missed")
	}
}

func TestListHoverWindowOnlyScrollsAtEdges(t *testing.T) {
	if index, top := listHoverWindow(5, 2, 4, 12, 6); index != 6 || top != 2 {
		t.Fatalf("middle hover = %d/%d, want 6/2", index, top)
	}
	if index, top := listHoverWindow(2, 2, 4, 12, 2); index != 1 || top != 1 {
		t.Fatalf("top edge = %d/%d, want 1/1", index, top)
	}
	if index, top := listHoverWindow(5, 2, 4, 12, 5); index != 6 || top != 3 {
		t.Fatalf("bottom edge = %d/%d, want 6/3", index, top)
	}
}

func TestMoveChoiceClamps(t *testing.T) {
	if got := moveChoice(0, -1, 3); got != 0 {
		t.Fatalf("moveChoice below zero = %d", got)
	}
	if got := moveChoice(2, 1, 3); got != 2 {
		t.Fatalf("moveChoice above end = %d", got)
	}
	if got := moveChoice(0, 1, 0); got != 0 {
		t.Fatalf("moveChoice empty list = %d", got)
	}
}
