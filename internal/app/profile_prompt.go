package app

import (
	"fmt"
	"os"
	"unicode/utf8"

	"github.com/mob3net/mob3/v7/internal/frontend"
)

// maxPasswordBytes bounds the prompt buffer. The profile package enforces the
// minimum length and the KDF cost.
const maxPasswordBytes = 1024

// promptContinueLocked shows the lock notice and asks whether to continue
// without a profile. Enter or y continues; Esc, n or Ctrl-C quits. A terminal
// failure continues without persistence rather than discarding the launch.
func promptContinueLocked(lockPath string) bool {
	fmt.Fprint(os.Stdout, profileBusyNotice(lockPath))
	state, err := frontend.MakeRaw(os.Stdin)
	if err != nil {
		profileNotice("cannot read the continue prompt: %s", cleanError(err))
		return true
	}
	defer frontend.RestoreTerm(os.Stdin, state)

	fmt.Fprint(os.Stdout, "Continue without a profile? (Enter or y; Esc to quit): ")
	var buf [1]byte
	for {
		n, err := os.Stdin.Read(buf[:])
		if n == 0 {
			if err != nil {
				fmt.Fprint(os.Stdout, "\r\n")
				return true
			}
			continue
		}
		cont, ok := continueLockedKey(buf[0])
		if !ok {
			continue
		}
		fmt.Fprint(os.Stdout, "\r\n")
		return cont
	}
}

// continueLockedKey maps a prompt key to a decision. ok is false for keys that
// do not decide, so they are ignored.
func continueLockedKey(key byte) (cont, ok bool) {
	switch key {
	case '\r', '\n', 'y', 'Y':
		return true, true
	case 0x1b, 0x03, 'n', 'N': // Esc, Ctrl-C, n
		return false, true
	}
	return false, false
}

// promptPassword reads a password with terminal echo off. It returns ok=false
// for Esc, Ctrl-C, or a terminal failure. The caller zeroes the returned slice.
func promptPassword(label string) ([]byte, bool) {
	state, err := frontend.MakeRaw(os.Stdin)
	if err != nil {
		profileNotice("cannot read a profile password: %s", cleanError(err))
		return nil, false
	}
	defer frontend.RestoreTerm(os.Stdin, state)

	fmt.Fprint(os.Stderr, label)
	password := make([]byte, 0, 32)
	var buf [1]byte
	for {
		n, err := os.Stdin.Read(buf[:])
		if n == 0 {
			if err != nil {
				fmt.Fprint(os.Stderr, "\r\n")
				return nil, false
			}
			continue
		}
		switch {
		case buf[0] == '\r' || buf[0] == '\n':
			fmt.Fprint(os.Stderr, "\r\n")
			return password, true
		case buf[0] == 0x1b || buf[0] == 0x03: // Esc or Ctrl-C
			fmt.Fprint(os.Stderr, "\r\n")
			return nil, false
		case buf[0] == 0x7f || buf[0] == 0x08:
			if len(password) > 0 {
				_, size := utf8.DecodeLastRune(password)
				password = password[:len(password)-size]
				fmt.Fprint(os.Stderr, "\b \b")
			}
		case buf[0] >= 0x20:
			if len(password) < maxPasswordBytes {
				password = append(password, buf[0])
				fmt.Fprint(os.Stderr, "*")
			}
		}
	}
}
