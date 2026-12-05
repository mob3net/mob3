package app

import (
	"context"
	"encoding/json"
	"errors"
)

// profileRunner handles the save_profile tool in the MCP parent, where the
// profile controller and host stores live, and forwards every other command
// to the engine runner.
type profileRunner struct {
	automationRunner
	save func() (string, error)
}

func (r profileRunner) RunCommand(ctx context.Context, name string, args json.RawMessage) (string, error) {
	if name != "save_profile" {
		return r.automationRunner.RunCommand(ctx, name, args)
	}
	if r.save == nil {
		return "", errors.New("no profile configured; start the server with -mcp -profile PATH")
	}
	return r.save()
}
