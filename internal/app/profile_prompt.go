package app

import (
	"fmt"
	"os"
	"unicode/utf8"

	"browser/internal/frontend"
)

// maxPasswordBytes bounds the prompt buffer. The profile package enforces the
// minimum length and the KDF cost.
const maxPasswordBytes = 1024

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
