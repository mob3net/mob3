package app

import (
	"context"
	"encoding/json"
	"errors"
)

// parentRunner handles MCP tools that need parent-owned host or profile state
// and forwards every other command to the engine runner.
type parentRunner struct {
	automationRunner
	save        func() (string, error)
	setCookie   func(json.RawMessage) (string, error)
	listCookies func(json.RawMessage) (string, error)
}

func (r parentRunner) RunCommand(ctx context.Context, name string, args json.RawMessage) (string, error) {
	switch name {
	case "save_profile":
		if r.save == nil {
			return "", errors.New("no profile configured; start the server with -mcp -profile PATH")
		}
		return r.save()
	case "set_cookie":
		if r.setCookie == nil {
			return "", errors.New("cookie store is unavailable")
		}
		return r.setCookie(args)
	case "cookies":
		if r.listCookies == nil {
			return "", errors.New("cookie store is unavailable")
		}
		return r.listCookies(args)
	default:
		return r.automationRunner.RunCommand(ctx, name, args)
	}
}
