package engine

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// automationSettings is the runtime settings subset exposed by MCP. Nil fields
// are unchanged, so an empty object reads the current values.
type automationSettings struct {
	Graphics     *string `json:"graphics"`
	UserAgent    *string `json:"user_agent"`
	IgnoreBlocks *bool   `json:"ignore_blocks"`
	LayoutBudget *string `json:"layout_budget"`
}

// automationSettingsResult is the JSON answer from the settings tool.
type automationSettingsResult struct {
	Graphics       string `json:"graphics"`
	UserAgent      string `json:"user_agent"`
	IgnoreBlocks   bool   `json:"ignore_blocks"`
	LayoutBudget   string `json:"layout_budget"`
	Truncated      bool   `json:"truncated"`
	ReloadRequired bool   `json:"reload_required,omitempty"`
}

// Settings reads or changes the small runtime settings the MCP client owns.
// Graphics and layout-budget changes rebuild the current page; user-agent and
// ignore-blocks changes affect later requests and ask the caller to reload.
func (a *Automation) Settings(args json.RawMessage) (string, error) {
	if a == nil || a.b == nil {
		return "", errors.New("automation is closed")
	}
	var p automationSettings
	if err := decodeArgs(args, &p); err != nil {
		return "", err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	b := a.b
	if b.loader == nil {
		return "", errors.New("settings unavailable")
	}

	var graphics GraphicsMode
	graphicsSet := false
	if p.Graphics != nil {
		switch strings.ToLower(strings.TrimSpace(*p.Graphics)) {
		case "none":
			graphics = GraphicsNone
		case "blocks":
			graphics = GraphicsBlocks
		default:
			return "", errors.New("graphics must be none or blocks")
		}
		graphicsSet = true
	}
	var budget LayoutBudget
	budgetSet := false
	if p.LayoutBudget != nil {
		var ok bool
		budget, ok = ParseLayoutBudget(*p.LayoutBudget)
		if !ok {
			return "", errors.New("layout_budget must be low, standard, high or none")
		}
		budgetSet = true
	}

	oldUA := b.loader.RequestUserAgent()
	oldIgnore := b.loader.IgnoreBlocks
	if p.UserAgent != nil {
		if msg := b.applyConfigValue(protocol.ConfigUserAgent, *p.UserAgent); msg != "" {
			return "", errors.New(msg)
		}
	}
	if p.IgnoreBlocks != nil {
		if msg := b.applyConfigValue(protocol.ConfigIgnoreBlocks, onOff(*p.IgnoreBlocks)); msg != "" {
			return "", errors.New(msg)
		}
	}
	if budgetSet {
		b.LayoutBudget = budget
	}

	graphicsChanged := graphicsSet && b.graphicsMode != graphics
	switch {
	case graphicsChanged:
		// SetGraphicsMode also rebuilds the page, using the new layout budget.
		b.SetGraphicsMode(graphics)
	case budgetSet:
		b.rebuild()
	}

	graphicsLabel := "none"
	if !b.loader.NoImages && b.graphicsMode == GraphicsBlocks {
		graphicsLabel = "blocks"
	}
	result := automationSettingsResult{
		Graphics:     graphicsLabel,
		UserAgent:    b.loader.RequestUserAgent(),
		IgnoreBlocks: b.loader.IgnoreBlocks,
		LayoutBudget: b.LayoutBudget.Name,
		Truncated:    b.Layout != nil && b.Layout.Truncated,
		ReloadRequired: (p.UserAgent != nil && b.loader.RequestUserAgent() != oldUA) ||
			(p.IgnoreBlocks != nil && b.loader.IgnoreBlocks != oldIgnore),
	}
	data, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
