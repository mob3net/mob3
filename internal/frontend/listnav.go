package frontend

import (
	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/movekeys"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

// moveList applies the shared list context to a selection index. Half-page and
// page keys stay unhandled so overlays can keep Space as choose/toggle.
func moveList(key string, index, count int) (int, bool) {
	action, ok := currentKeymap().LookupIn(keymap.ContextList, key)
	if !ok {
		return index, false
	}
	switch action {
	case keymap.ActionListUp:
		return moveChoice(index, -1, count), true
	case keymap.ActionListDown:
		return moveChoice(index, 1, count), true
	case keymap.ActionListTop:
		return moveChoice(index, -index, count), true
	case keymap.ActionListBottom:
		return moveChoice(index, count-1-index, count), true
	}
	return index, false
}

// moveChoice shifts a selection by delta and clamps it to the list.
func moveChoice(index, delta, count int) int {
	if count < 1 {
		return 0
	}
	index = listIndex(index, count) + delta
	return listIndex(index, count)
}

// listIndex clamps one selection index to a non-empty list.
func listIndex(index, count int) int {
	if count < 1 {
		return 0
	}
	if index < 0 {
		return 0
	}
	if index >= count {
		return count - 1
	}
	return index
}

// listStart returns the first visible row that keeps index near the middle of
// a window with rows entries.
func listStart(index, rows, count int) int {
	if rows < 1 || count < 1 {
		return 0
	}
	index = listIndex(index, count)
	if rows >= count {
		return 0
	}
	start := index - (rows-1)/2
	if start < 0 {
		return 0
	}
	if max := count - rows; start > max {
		return max
	}
	return start
}

// listClampTop clamps an independently scrolled window.
func listClampTop(top, rows, count int) int {
	if rows < 1 || count < 1 {
		return 0
	}
	if rows >= count {
		return 0
	}
	if top < 0 {
		return 0
	}
	if max := count - rows; top > max {
		return max
	}
	return top
}

// listEnsureVisible adjusts top only enough to keep index inside the window.
func listEnsureVisible(index, top, rows, count int) int {
	if rows < 1 || count < 1 {
		return 0
	}
	index = listIndex(index, count)
	if rows >= count {
		return 0
	}
	maxTop := count - rows
	if top < 0 {
		top = 0
	}
	if top > maxTop {
		top = maxTop
	}
	if index < top {
		top = index
	}
	if index >= top+rows {
		top = index - rows + 1
	}
	if top < 0 {
		return 0
	}
	if top > maxTop {
		return maxTop
	}
	return top
}

// listWheelTop scrolls a visible window by one wheel step and clamps it.
func listWheelTop(top, wheel, rows, count int) int {
	if rows < 1 || count < 1 {
		return 0
	}
	if rows >= count {
		return 0
	}
	top += movekeys.WheelDelta(wheel)
	if top < 0 {
		return 0
	}
	if max := count - rows; top > max {
		return max
	}
	return top
}

// listRowAt maps a pointer cell to an absolute row index in a drawn list.
func listRowAt(rects []protocol.Rect, top, x, y int) (int, bool) {
	for i, r := range rects {
		if mouseInRect(r, x, y) {
			return top + i, true
		}
	}
	return 0, false
}

// listHover returns a new selection index when a pointer motion lands on a
// different row. It never handles clicks.
func listHover(rects []protocol.Rect, top int, ev MouseEvent, current int) (int, bool) {
	if !ev.Motion {
		return current, false
	}
	x, y := mouseCell(ev)
	index, ok := listRowAt(rects, top, x, y)
	if !ok || index == current {
		return current, false
	}
	return index, true
}

// listClick returns the row under a left-button press.
func listClick(rects []protocol.Rect, top int, ev MouseEvent) (int, bool) {
	if ev.Motion || !ev.Press || ev.Button != MouseButtonLeft {
		return 0, false
	}
	x, y := mouseCell(ev)
	return listRowAt(rects, top, x, y)
}

// listHoverWindow updates a selection for a hovered row without scrolling,
// except when the hovered row is the first or last visible row. At an edge it
// scrolls one row and selects the newly revealed edge row.
func listHoverWindow(index, top, rows, count, hovered int) (int, int) {
	if rows < 1 || count < 1 {
		return 0, 0
	}
	top = listClampTop(top, rows, count)
	hovered = listIndex(hovered, count)
	if hovered == top && top > 0 {
		top--
		return top, top
	}
	if hovered == top+rows-1 && top+rows < count {
		top++
		return top + rows - 1, top
	}
	return hovered, top
}

// mouseCell converts a one-based terminal report into zero-based cells.
func mouseCell(ev MouseEvent) (x, y int) {
	return ev.X - 1, ev.Y - 1
}

// mouseInRect reports whether a zero-based cell is inside r.
func mouseInRect(r protocol.Rect, x, y int) bool {
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

// mouseCloseHit reports a left-button press on the close control.
func mouseCloseHit(layout MenuLayout, ev MouseEvent) bool {
	if ev.Motion || !ev.Press || ev.Button != MouseButtonLeft {
		return false
	}
	x, y := mouseCell(ev)
	return mouseInRect(layout.Close, x, y)
}

// mouseOutside reports a left-button press outside the modal box.
func mouseOutside(layout MenuLayout, ev MouseEvent) bool {
	if ev.Motion || !ev.Press || ev.Button != MouseButtonLeft {
		return false
	}
	x, y := mouseCell(ev)
	return x < layout.BoxX || x >= layout.BoxX+layout.BoxW ||
		y < layout.BoxY || y >= layout.BoxY+layout.BoxH
}
