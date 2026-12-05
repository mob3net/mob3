package app

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestRestartableRunnerReopensLastPage(t *testing.T) {
	first := &fakeAutomation{}
	stops := 0
	var started []*fakeAutomation
	r := &restartableRunner{
		runner: first,
		stop:   func() { stops++ },
		start: func() (automationRunner, func(), error) {
			a := &fakeAutomation{}
			started = append(started, a)
			return a, func() { stops++ }, nil
		},
	}
	ctx := context.Background()
	if err := r.Navigate(ctx, "https://example.com/one"); err != nil {
		t.Fatal(err)
	}
	text, err := r.RunCommand(ctx, "restart", nil)
	if err != nil {
		t.Fatalf("restart: %v", err)
	}
	if stops != 1 {
		t.Fatalf("stops = %d, want 1", stops)
	}
	if len(started) != 1 {
		t.Fatalf("started = %d, want 1", len(started))
	}
	if started[0].nav != "https://example.com/one" {
		t.Fatalf("reopened %q", started[0].nav)
	}
	if !strings.Contains(text, "https://example.com/one") {
		t.Fatalf("snapshot = %q", text)
	}
}

func TestRestartableRunnerUsesGivenURL(t *testing.T) {
	var started []*fakeAutomation
	r := &restartableRunner{
		runner: &fakeAutomation{},
		stop:   func() {},
		start: func() (automationRunner, func(), error) {
			a := &fakeAutomation{}
			started = append(started, a)
			return a, func() {}, nil
		},
	}
	args := json.RawMessage(`{"url":"https://example.com/two"}`)
	if _, err := r.RunCommand(context.Background(), "restart", args); err != nil {
		t.Fatalf("restart: %v", err)
	}
	if len(started) != 1 || started[0].nav != "https://example.com/two" {
		t.Fatalf("started = %+v", started)
	}
}

func TestRestartableRunnerStartFailure(t *testing.T) {
	r := &restartableRunner{
		runner: &fakeAutomation{},
		stop:   func() {},
		start: func() (automationRunner, func(), error) {
			return nil, nil, errTestStart
		},
	}
	if _, err := r.RunCommand(context.Background(), "restart", nil); err == nil {
		t.Fatal("restart succeeded")
	}
	if _, err := r.Screenshot(1); err == nil {
		t.Fatal("screenshot after failed restart succeeded")
	}
	if got := r.Snapshot(); !strings.Contains(got, "not running") {
		t.Fatalf("snapshot = %q", got)
	}
}

var errTestStart = unknownTool("start failed")

func TestMCPRestartTool(t *testing.T) {
	first := &fakeAutomation{}
	started := false
	r := &restartableRunner{
		runner: first,
		stop:   func() {},
		start: func() (automationRunner, func(), error) {
			started = true
			return &fakeAutomation{}, func() {}, nil
		},
	}
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"navigate","arguments":{"url":"https://example.com/start"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"restart","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list","params":{}}`,
	}, "\n")
	var out, errOut bytes.Buffer
	if code := RunMCP(r, strings.NewReader(input), &out, &errOut); code != 0 {
		t.Fatalf("RunMCP = %d: %s", code, errOut.String())
	}
	if !started {
		t.Fatal("restart did not start a new runner")
	}
	resps := mcpResponses(t, out.String())
	if got := mcpText(t, resps[2]); !strings.Contains(got, "https://example.com/start") {
		t.Fatalf("restart snapshot = %q", got)
	}
	list, _ := resps[3]["result"].(map[string]any)
	tools, _ := list["tools"].([]any)
	found := false
	for _, item := range tools {
		tool, _ := item.(map[string]any)
		if tool["name"] == "restart" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("restart missing from tools/list")
	}
}
