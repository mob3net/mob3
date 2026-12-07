package frontend

import (
	"strings"
	"unicode/utf8"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// pasteTarget is a front-end surface that can accept one terminal paste.
type pasteTarget interface {
	pasteText(l *Tab, text string) bool
}

// handlePaste routes one bracketed-paste token to the focused front-end text
// surface, or to the engine when a page form control has focus.
func (l *Tab) handlePaste(text string) error {
	stack, count := l.windowStack()
	if count > 0 && stack[0].layer() > layerConsole {
		if target, ok := stack[0].(pasteTarget); ok {
			target.pasteText(l, text)
		}
		return nil
	}
	if l.consoleOverlay.isOpen() {
		l.consoleOverlay.pasteText(l, text)
		return nil
	}
	if count > 0 {
		if target, ok := stack[0].(pasteTarget); ok {
			target.pasteText(l, text)
		}
		return nil
	}
	if l.State.Page.KeysEngine && l.Session != nil {
		return l.Session.Send(protocol.Command{Body: protocol.Paste{Text: text}})
	}
	return nil
}

// pasteLineText keeps one-line editors on one line and removes terminal
// controls. Tabs and newlines become spaces.
func pasteLineText(text string, maxRunes int) string {
	var b strings.Builder
	count := 0
	for _, r := range text {
		switch r {
		case '\n', '\r', '\t':
			r = ' '
		}
		if r < 32 || r == 127 {
			continue
		}
		if maxRunes > 0 && count >= maxRunes {
			break
		}
		b.WriteRune(r)
		count++
	}
	return b.String()
}

func insertPasteText(value string, cursor int, selectAll *bool, text string, maxRunes int) (string, int) {
	if selectAll != nil && *selectAll {
		value = ""
		cursor = 0
		*selectAll = false
	}
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(value) {
		cursor = len(value)
	}
	if maxRunes > 0 {
		room := maxRunes - utf8.RuneCountInString(value)
		if room < 0 {
			room = 0
		}
		runes := []rune(text)
		if len(runes) > room {
			runes = runes[:room]
		}
		text = string(runes)
	}
	return value[:cursor] + text + value[cursor:], cursor + len(text)
}

func (w *promptOverlay) pasteText(l *Tab, text string) bool {
	if !w.promptActive {
		return false
	}
	w.paste(l, text)
	return true
}

func (w *findOverlay) pasteText(l *Tab, text string) bool {
	if !w.findActive {
		return false
	}
	w.find.text, w.find.cursor = insertPasteText(
		w.find.text, w.find.cursor, nil, pasteLineText(text, findBarMaxRunes), findBarMaxRunes,
	)
	if l.Session != nil {
		_ = l.Session.Send(protocol.Command{Body: protocol.Find{
			Scope: protocol.FindPage, Query: w.find.text,
		}})
	}
	w.sync(l)
	return true
}

func (w *configOverlay) pasteText(l *Tab, text string) bool {
	if !w.configActive {
		return false
	}
	if w.editor != nil {
		w.insertEditorText(l, editorPasteText(text))
		w.ensureEditorCursor(l)
		w.sync(l)
		return true
	}
	if w.configEditing {
		w.configEditValue, w.configEditCur = insertPasteText(
			w.configEditValue, w.configEditCur, &w.configEditAll, pasteLineText(text, 8192), 8192,
		)
		w.sync(l)
		return true
	}
	return false
}

func (w *dialogOverlay) pasteText(l *Tab, text string) bool {
	if !w.dialogActive || w.dialog.Kind != protocol.DialogPrompt {
		return false
	}
	w.dialogView.Value, w.dialogView.Cursor = insertPasteText(
		w.dialogView.Value, w.dialogView.Cursor, &w.dialogView.SelectAll, pasteLineText(text, 8192), 8192,
	)
	w.sync(l)
	return true
}

func (w *profileOverlay) pasteText(l *Tab, text string) bool {
	if !w.active || w.mode != profileModeInput {
		return false
	}
	w.inputValue, w.inputCursor = insertPasteText(
		w.inputValue, w.inputCursor, &w.inputSelectAll, pasteLineText(text, 4096), 4096,
	)
	w.sync(l)
	return true
}

func (w *downloadOverlay) pasteText(l *Tab, text string) bool {
	if !w.downloadActive || w.mode != downloadViewPrompt {
		return false
	}
	w.path, w.cursor = insertPasteText(
		w.path, w.cursor, &w.selectAll, pasteLineText(text, 4096), 4096,
	)
	w.sync(l)
	return true
}

func (w *consoleOverlay) pasteText(l *Tab, text string) bool {
	if !w.consoleActive {
		return false
	}
	if w.consoleFindActive {
		w.consoleFind.text, w.consoleFind.cursor = insertPasteText(
			w.consoleFind.text, w.consoleFind.cursor, nil, pasteLineText(text, findBarMaxRunes), findBarMaxRunes,
		)
		w.consoleFindSet = false
		if l.Session != nil {
			_ = l.Session.Send(protocol.Command{Body: protocol.Find{
				Scope: protocol.FindHTML, Query: w.consoleFind.text,
			}})
		}
		w.present(l)
		return true
	}
	if !w.consoleEdit {
		return false
	}
	w.consoleText, w.consoleCursor = insertPasteText(
		w.consoleText, w.consoleCursor, nil, pasteLineText(text, 8192), 8192,
	)
	w.present(l)
	return true
}
