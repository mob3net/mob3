package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// restartableRunner owns the current MCP engine and can replace it after a
// crash. The host and browser context stay in the parent, so cookies,
// localStorage and the explicit profile survive a restart; page and JS state
// do not.
type restartableRunner struct {
	mu      sync.Mutex
	runner  automationRunner
	stop    func()
	start   func() (automationRunner, func(), error)
	lastURL string
}

func (r *restartableRunner) current() (automationRunner, error) {
	if r.runner == nil {
		return nil, errors.New("automation session is not running")
	}
	return r.runner, nil
}

func (r *restartableRunner) Navigate(ctx context.Context, target string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	runner, err := r.current()
	if err != nil {
		return err
	}
	if err := runner.Navigate(ctx, target); err != nil {
		return err
	}
	r.lastURL = target
	return nil
}

func (r *restartableRunner) Snapshot() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	runner, err := r.current()
	if err != nil {
		return err.Error()
	}
	text := runner.Snapshot()
	r.noteURL(text)
	return text
}

func (r *restartableRunner) Screenshot(scale int) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	runner, err := r.current()
	if err != nil {
		return nil, err
	}
	return runner.Screenshot(scale)
}

func (r *restartableRunner) RunCommand(ctx context.Context, name string, args json.RawMessage) (string, error) {
	if name == "restart" {
		return r.restart(ctx, args)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	runner, err := r.current()
	if err != nil {
		return "", err
	}
	text, err := runner.RunCommand(ctx, name, args)
	if err == nil {
		r.noteURL(text)
	}
	return text, err
}

func (r *restartableRunner) restart(ctx context.Context, args json.RawMessage) (string, error) {
	var p struct {
		URL string `json:"url"`
	}
	if len(args) > 0 && string(args) != "null" {
		if err := json.Unmarshal(args, &p); err != nil {
			return "", fmt.Errorf("invalid restart arguments: %w", err)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	target := strings.TrimSpace(p.URL)
	if target == "" {
		target = r.lastURL
	}
	if target == "" {
		target = "about:home"
	}
	if r.stop != nil {
		r.stop()
	}
	runner, stop, err := r.start()
	if err != nil {
		r.runner, r.stop = nil, nil
		return "", fmt.Errorf("restart engine: %w", err)
	}
	r.runner, r.stop = runner, stop
	if err := runner.Navigate(ctx, target); err != nil {
		return "", err
	}
	r.lastURL = target
	text := runner.Snapshot()
	r.noteURL(text)
	return text, nil
}

func (r *restartableRunner) noteURL(text string) {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "URL: ") {
			if u := strings.TrimSpace(strings.TrimPrefix(line, "URL: ")); u != "" {
				r.lastURL = u
			}
			return
		}
	}
}

func (r *restartableRunner) close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stop != nil {
		r.stop()
	}
	r.runner, r.stop = nil, nil
}
