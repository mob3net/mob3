package main

import (
	"os"

	"github.com/mob3net/mob3/v7/internal/app"
)

func main() {
	os.Exit(app.Run(os.Args[1:]))
}
