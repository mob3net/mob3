package protocol

import (
	"strconv"
	"strings"
)

// MouseEvent is a decoded terminal mouse report.
type MouseEvent struct {
	Button int // 0 left, 1 middle, 2 right, 8 back, 9 forward
	X, Y   int // 1-based terminal cell coordinates
	Press  bool
	Motion bool // drag report while a button is held
	Wheel  int  // -1 wheel up, +1 wheel down, 0 otherwise
	Shift  bool // modifier bit; reserved for terminal-native selection
	Alt    bool // alt modifier on the right button; the browser override
}

const (
	MouseButtonLeft    = 0
	MouseButtonMiddle  = 1
	MouseButtonRight   = 2
	MouseButtonBack    = 8
	MouseButtonForward = 9
)

// decodeMouseButton strips modifier/motion/wheel bits and normalizes xterm's
// 128-131 encoding for buttons 8-11. Some terminals report 8-11 directly.
func decodeMouseButton(code int) int {
	if code&128 != 0 {
		return 8 + (code & 3)
	}
	switch code {
	case 8, 9, 10, 11:
		return code
	}
	return code & 3
}

const (
	mouseWheelUp   = 64
	mouseWheelDown = 65
)

// parseSGRMouse decodes the parameters of an SGR mouse report. params is the
// text between CSI and the final 'M'/'m' (for example "<0;12;5"); release is
// true for the lowercase final byte.
func ParseSGRMouse(params string, release bool) (MouseEvent, bool) {
	params = strings.TrimPrefix(params, "<")
	parts := strings.Split(params, ";")
	if len(parts) != 3 {
		return MouseEvent{}, false
	}
	b, err1 := strconv.Atoi(parts[0])
	x, err2 := strconv.Atoi(parts[1])
	y, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return MouseEvent{}, false
	}
	// Bit 8 is Alt, but the legacy direct encoding also uses 8 and 9 for the
	// back and forward buttons, and 128-131 for the extended form. Only the
	// right button (code 2) can carry Alt without colliding, so code 10 is
	// alt+right rather than the unused direct button 10.
	alt := b&8 != 0 && b&3 == 2 && b&64 == 0 && b&128 == 0
	ev := MouseEvent{X: x, Y: y, Press: !release, Motion: b&32 != 0, Shift: b&4 != 0, Alt: alt}
	switch {
	case b&64 != 0:
		ev.Button = b & 3
		if ev.Button == 1 {
			ev.Wheel = 1
		} else {
			ev.Wheel = -1
		}
	case alt:
		ev.Button = MouseButtonRight
	default:
		ev.Button = decodeMouseButton(b)
	}
	return ev, true
}

// parseX10Mouse decodes a legacy 3-byte X10 mouse report.
func ParseX10Mouse(b, x, y byte) (MouseEvent, bool) {
	btn := int(b) - 32
	x -= 32
	y -= 32
	if x < 1 || y < 1 || btn < 0 {
		return MouseEvent{}, false
	}
	alt := btn&8 != 0 && btn&3 == 2 && btn&64 == 0
	ev := MouseEvent{X: int(x), Y: int(y), Motion: btn&32 != 0, Shift: btn&4 != 0, Alt: alt}
	if alt {
		ev.Button = MouseButtonRight
		ev.Press = true
		return ev, true
	}
	if btn&64 != 0 {
		ev.Press = true
		ev.Button = btn & 3
		if ev.Button == 1 {
			ev.Wheel = 1
		} else {
			ev.Wheel = -1
		}
		return ev, true
	}
	button := decodeMouseButton(btn)
	if button == 3 {
		ev.Button = 0
		ev.Press = false
		return ev, true
	}
	ev.Button = button
	ev.Press = true
	return ev, true
}

// mouseToken encodes a mouse event as an input token.
func MouseToken(ev MouseEvent) string {
	mod := ""
	if ev.Shift {
		mod += ":shift"
	}
	if ev.Alt {
		mod += ":alt"
	}
	if ev.Wheel != 0 {
		dir := "up"
		if ev.Wheel > 0 {
			dir = "down"
		}
		return "mouse:wheel:" + dir + ":" + strconv.Itoa(ev.X) + ":" + strconv.Itoa(ev.Y) + mod
	}
	kind := "release"
	if ev.Press {
		kind = "press"
	}
	if ev.Motion {
		kind = "drag"
	}
	return "mouse:" + kind + ":" + strconv.Itoa(ev.Button) + ":" + strconv.Itoa(ev.X) + ":" + strconv.Itoa(ev.Y) + mod
}

// ParseMouseToken decodes a token produced by mouseToken.
func ParseMouseToken(tok string) (MouseEvent, bool) {
	if !strings.HasPrefix(tok, "mouse:") {
		return MouseEvent{}, false
	}
	parts := strings.Split(strings.TrimPrefix(tok, "mouse:"), ":")
	shift, alt := false, false
	for len(parts) > 1 {
		switch parts[len(parts)-1] {
		case "shift":
			shift = true
			parts = parts[:len(parts)-1]
		case "alt":
			alt = true
			parts = parts[:len(parts)-1]
		default:
			goto modsDone
		}
	}
modsDone:
	switch {
	case len(parts) == 4 && parts[0] == "wheel":
		x, err1 := strconv.Atoi(parts[2])
		y, err2 := strconv.Atoi(parts[3])
		if err1 != nil || err2 != nil {
			return MouseEvent{}, false
		}
		ev := MouseEvent{X: x, Y: y, Shift: shift, Alt: alt}
		if parts[1] == "up" {
			ev.Wheel = -1
		} else {
			ev.Wheel = 1
		}
		return ev, true
	case len(parts) == 4 && (parts[0] == "press" || parts[0] == "release" || parts[0] == "drag"):
		btn, err1 := strconv.Atoi(parts[1])
		x, err2 := strconv.Atoi(parts[2])
		y, err3 := strconv.Atoi(parts[3])
		if err1 != nil || err2 != nil || err3 != nil {
			return MouseEvent{}, false
		}
		return MouseEvent{
			Button: btn, X: x, Y: y, Press: parts[0] != "release",
			Motion: parts[0] == "drag", Shift: shift, Alt: alt,
		}, true
	}
	return MouseEvent{}, false
}

// ParseMouseToken is exported for the session's key/mouse dispatch.
