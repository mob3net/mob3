package engine

import (
	"github.com/mob3net/mob3/v7/internal/host"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

func newTestLoader() *Loader { return NewLoader(host.NewSession()) }

func newTestSession(w, h int) *Session {
	s := NewSession(w, h)
	s.setLoader(newTestLoader())
	return s
}

var errResourceTooLarge = protocol.ErrResourceTooLarge
