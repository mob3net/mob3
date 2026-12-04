package engine

import "github.com/mob3net/mob3/v7/internal/frontend"

func ParseGraphicsMode(s string) GraphicsMode { return frontend.ParseGraphicsMode(s) }

func DetectGraphics(mode GraphicsMode) GraphicsMode { return frontend.DetectGraphics(mode) }
