package frontend

import (
	"strconv"
	"strings"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textedit"
	"github.com/mob3net/mob3/v7/internal/textwidth"
	"github.com/mob3net/mob3/v7/internal/theme"
)

// configRowKind selects how a config row is edited.
type configRowKind uint8

const (
	configToggle configRowKind = iota + 1
	configChoice
	configText
	configAction
)

// configOption is one choice value and its displayed label.
type configOption struct {
	value string
	label string
}

// configDefinition is the fixed label and editor for one mutable setting. The
// current value comes from the engine.
type configDefinition struct {
	field   protocol.ConfigField
	label   string
	kind    configRowKind
	options []configOption
	invert  bool
	saved   bool
	// frontendOnly settings are applied and stored by the front end without a
	// ConfigSet round-trip to the engine.
	frontendOnly bool
}

func zoomOptions() []configOption {
	out := make([]configOption, len(zoomPresets))
	for i, pct := range zoomPresets {
		value := strconv.Itoa(pct)
		out[i] = configOption{value: value, label: value + "%"}
	}
	return out
}

var configDefinitions = []configDefinition{
	{field: protocol.ConfigNoJS, label: "JavaScript", kind: configToggle, invert: true, saved: true},
	{field: protocol.ConfigNoPDF, label: "PDF viewer", kind: configToggle, invert: true, saved: true},
	{field: protocol.ConfigHome, label: "Home page", kind: configText, saved: true},
	{field: protocol.ConfigZoom, label: "Zoom", kind: configChoice, options: zoomOptions(), saved: true},
	{field: protocol.ConfigTextScale, label: "Text scaling", kind: configChoice, options: []configOption{
		{value: "auto", label: "auto"}, {value: "off", label: "off"},
	}, saved: true},
	{field: protocol.ConfigUserAgent, label: "User agent", kind: configText, saved: true},
	{field: protocol.ConfigSearch, label: "Search URL", kind: configText, saved: true},
	{field: protocol.ConfigNoUnicode, label: "Unicode", kind: configToggle, invert: true, saved: true},
	{field: protocol.ConfigDark, label: "Dark mode", kind: configToggle, saved: true},
	{field: protocol.ConfigTheme, label: "Theme", kind: configAction, saved: true},
	{field: protocol.ConfigToolbar, label: "Toolbar", kind: configChoice, options: []configOption{
		{value: "full", label: "full"}, {value: "minimal", label: "minimal"},
	}, saved: true, frontendOnly: true},
	{field: protocol.ConfigKeys, label: "Keys", kind: configAction, saved: true, frontendOnly: true},
	{field: protocol.ConfigIgnoreBlocks, label: "Blocklist override", kind: configToggle},
	{field: protocol.ConfigMemLimit, label: "Memory limit (MB)", kind: configText},
	{field: protocol.ConfigLayoutBudget, label: "Layout budget", kind: configChoice, options: []configOption{
		{value: "low", label: "low"}, {value: "standard", label: "standard"},
		{value: "high", label: "high"}, {value: "none", label: "none"},
	}},
	{field: protocol.ConfigCerts, label: "Certificate store", kind: configChoice, options: []configOption{
		{value: "system", label: "system"}, {value: "embedded", label: "embedded"},
	}},
}

// ConfigRowView is one painted row of the settings window.
type ConfigRowView struct {
	Label string
	Value string
}

// ConfigView is the front-end state of the settings window.
type ConfigView struct {
	Rows          []ConfigRowView
	Index         int
	Top           int
	Editing       bool
	EditValue     string
	EditCursor    int
	EditSelectAll bool
	Err           string
	Loading       bool

	Editor          bool
	EditorTitle     string
	EditorText      string
	EditorCursor    int
	EditorTop       int
	EditorErr       string
	EditorName      string
	EditorSelectAll bool
}

// configOverlay is the front-end-owned settings window.
type configOverlay struct {
	configActive    bool
	configIndex     int
	configTop       int
	configEditing   bool
	configEditValue string
	configEditCur   int
	configEditAll   bool
	configValues    map[protocol.ConfigField]string
	configErr       string
	configBase      protocol.State
	configView      ConfigView

	editor      *jsonEditor
	themeEditor jsonEditor
	keysEditor  jsonEditor
}

func (w *configOverlay) isOpen() bool       { return w.configActive }
func (w *configOverlay) layer() windowLayer { return layerConfig }
func (w *configOverlay) persistent() bool   { return false }

func (w *configOverlay) reset(l *Tab) {
	w.stopEditor(l)
	w.configActive = false
	w.configEditing = false
	if l.Presenter != nil {
		l.Presenter.SetConfig(nil)
	}
}

func (w *configOverlay) install(l *Tab) bool {
	if l.Presenter != nil && w.configActive {
		l.Presenter.SetConfig(&w.configView)
	}
	return false
}

// start opens the settings window over the page and asks the engine for the
// current mutable values. Cached values paint immediately while the request is
// in flight.
func (w *configOverlay) start(l *Tab) {
	if w.configActive || l.dialogOverlay.isOpen() {
		return
	}
	l.dismissOverlays()
	w.configActive = true
	w.configIndex = 0
	w.configTop = 0
	w.configEditing = false
	w.configErr = ""
	w.editor = nil
	w.configBase = l.State.Page
	w.sync(l)
	l.setFrontendOverlay(true)
	if l.Session != nil {
		_ = l.Session.Send(protocol.Command{Body: protocol.Config{Action: protocol.ConfigGet}})
	}
}

func (w *configOverlay) sync(l *Tab) {
	w.buildView()
	st := l.State.Page
	st.FrontendChrome = true
	st.KeysEngine = true
	st.Menu = protocol.MenuNone
	st.PromptActive = false
	st.FindActive = false
	l.State.Page = st
	if l.Presenter != nil {
		l.Presenter.SetState(st)
		l.Presenter.SetConfig(&w.configView)
		_ = l.Presenter.Refresh()
	}
}

func (w *configOverlay) close(l *Tab) {
	if !w.configActive {
		return
	}
	w.stopEditor(l)
	w.configActive = false
	w.configEditing = false
	l.State.Page = w.configBase
	if l.Presenter != nil {
		l.Presenter.SetConfig(nil)
		l.Presenter.SetState(w.configBase)
		_ = l.Presenter.Refresh()
	}
	l.setFrontendOverlay(false)
}

func (w *configOverlay) applyState(l *Tab, st protocol.State) bool {
	w.configBase = st
	if st.KeysEngine {
		w.close(l)
		return true
	}
	nextPageState(l, st)
	w.sync(l)
	return true
}

func (w *configOverlay) applyConfigState(l *Tab, st protocol.ConfigState) {
	values := make(map[protocol.ConfigField]string, len(st.Values))
	for _, v := range st.Values {
		if configFieldKnown(v.Field) {
			values[v.Field] = protocol.StripControls(v.Value)
		}
	}
	w.configValues = values
	w.configErr = protocol.StripControls(st.Err)
	if !w.configActive {
		return
	}
	if raw, ok := values[protocol.ConfigNoUnicode]; ok {
		on := raw == "on"
		SetNoUnicode(on)
		page := l.State.Page
		page.NoUnicode = on
		l.State.Page = page
		w.configBase.NoUnicode = on
	}
	if w.configIndex < 0 || w.configIndex >= len(configDefinitions) {
		w.configIndex = 0
	}
	w.sync(l)
}

func (w *configOverlay) buildView() {
	if w.editor != nil {
		w.configView = ConfigView{
			Editor:          true,
			EditorTitle:     w.editorTitle(),
			EditorText:      string(w.editor.runes),
			EditorCursor:    w.editor.cursor,
			EditorTop:       w.editor.top,
			EditorErr:       w.editor.err,
			EditorName:      w.editor.name,
			EditorSelectAll: w.editor.selectAll,
		}
		return
	}
	rows := make([]ConfigRowView, len(configDefinitions))
	for i, def := range configDefinitions {
		label := def.label
		if def.saved {
			label += "*"
		}
		rows[i] = ConfigRowView{Label: label, Value: w.displayValue(def)}
	}
	w.configView = ConfigView{
		Rows:          rows,
		Index:         w.configIndex,
		Top:           w.configTop,
		Editing:       w.configEditing,
		EditValue:     w.configEditValue,
		EditCursor:    w.configEditCur,
		EditSelectAll: w.configEditAll,
		Err:           w.configErr,
		Loading:       w.configValues == nil,
	}
}

func (w *configOverlay) displayValue(def configDefinition) string {
	if def.kind == configAction {
		name := currentTheme.Name
		if def.field == protocol.ConfigKeys {
			name = currentKeymapName()
		}
		if name == "" {
			return "edit"
		}
		return name
	}
	raw := w.currentValue(def)
	if w.configValues == nil {
		return "…"
	}
	switch def.kind {
	case configToggle:
		if def.invert {
			return toggleValue(raw)
		}
		return raw
	case configChoice:
		for _, opt := range def.options {
			if opt.value == raw {
				return opt.label
			}
		}
		if def.field == protocol.ConfigZoom && raw != "" {
			return raw + "%"
		}
		return raw
	}
	if raw == "" {
		return "(empty)"
	}
	return raw
}

func (w *configOverlay) currentValue(def configDefinition) string {
	if def.field == protocol.ConfigToolbar {
		if minimalToolbarEnabled() {
			return "minimal"
		}
		return "full"
	}
	if w.configValues == nil {
		return ""
	}
	return w.configValues[def.field]
}

func (w *configOverlay) beginEdit(l *Tab) {
	def := configDefinitions[w.configIndex]
	if def.kind != configText {
		return
	}
	w.configEditing = true
	w.configEditValue = w.currentValue(def)
	w.configEditCur = len(w.configEditValue)
	w.configEditAll = true
	w.configErr = ""
	w.sync(l)
}

func (w *configOverlay) commitEdit(l *Tab) {
	if !w.configEditing {
		return
	}
	def := configDefinitions[w.configIndex]
	value := w.configEditValue
	w.configEditing = false
	w.configEditAll = false
	if w.configValues == nil {
		w.configValues = map[protocol.ConfigField]string{}
	}
	old := w.currentValue(def)
	w.configValues[def.field] = value
	w.configErr = ""
	if value != old {
		l.noteSetting(def.field, value)
		if !def.frontendOnly && l.Session != nil {
			_ = l.Session.Send(protocol.Command{Body: protocol.Config{Action: protocol.ConfigSet, Field: def.field, Value: value}})
		}
	}
	w.sync(l)
}

func (w *configOverlay) cancelEdit(l *Tab) {
	w.configEditing = false
	w.configEditAll = false
	w.configErr = ""
	w.sync(l)
}

// change toggles a checkbox or cycles a choice by delta.
func (w *configOverlay) change(l *Tab, delta int) {
	def := configDefinitions[w.configIndex]
	cur := w.currentValue(def)
	next := cur
	switch def.kind {
	case configToggle:
		if cur == "on" {
			next = "off"
		} else {
			next = "on"
		}
	case configChoice:
		if len(def.options) == 0 {
			return
		}
		idx := optionIndex(def, cur)
		idx = (idx + delta) % len(def.options)
		if idx < 0 {
			idx += len(def.options)
		}
		next = def.options[idx].value
	default:
		return
	}
	if next == cur {
		return
	}
	if w.configValues == nil {
		w.configValues = map[protocol.ConfigField]string{}
	}
	w.configValues[def.field] = next
	w.configErr = ""
	l.noteSetting(def.field, next)
	if !def.frontendOnly && l.Session != nil {
		_ = l.Session.Send(protocol.Command{Body: protocol.Config{Action: protocol.ConfigSet, Field: def.field, Value: next}})
	}
	w.sync(l)
}

func toggleValue(raw string) string {
	if raw == "on" {
		return "off"
	}
	if raw == "off" {
		return "on"
	}
	return raw
}

func optionIndex(def configDefinition, cur string) int {
	for i, opt := range def.options {
		if opt.value == cur {
			return i
		}
	}
	if def.field == protocol.ConfigZoom {
		if pct, err := strconv.Atoi(cur); err == nil {
			return zoomPresetIndex(pct)
		}
	}
	return 0
}

func configFieldKnown(field protocol.ConfigField) bool {
	for _, def := range configDefinitions {
		if def.field == field {
			return true
		}
	}
	return false
}

// noteSetting reports a config-window change to the session loop so it can be
// persisted in the profile.
func (l *Tab) noteSetting(field protocol.ConfigField, value string) {
	if l.SettingsChanged != nil {
		l.SettingsChanged(field, value)
	}
}

func (w *configOverlay) handleKey(l *Tab, k string) (handled, quit bool) {
	if w.editor != nil {
		if strings.HasPrefix(k, "paste:") {
			w.insertEditorText(l, editorPasteText(strings.TrimPrefix(k, "paste:")))
			w.ensureEditorCursor(l)
			w.sync(l)
			return true, false
		}
		return w.handleEditorKey(l, k)
	}
	if w.configEditing {
		switch k {
		case "enter":
			w.commitEdit(l)
			return true, false
		case "esc", "ctrl-c":
			w.cancelEdit(l)
			return true, false
		}
		text, cur, _ := textedit.EditLineKey(w.configEditValue, w.configEditCur, k, textedit.EditConfig{
			SelAll:            &w.configEditAll,
			CollapseSelection: true,
			MaxRunes:          8192,
		})
		w.configEditValue = text
		if cur > len(text) {
			cur = len(text)
		}
		w.configEditCur = cur
		w.sync(l)
		return true, false
	}
	if k == "ctrl-c" {
		if l.Session != nil {
			l.Session.Abort()
		}
	}
	switch k {
	case "esc", "q", "ctrl-c":
		w.close(l)
		return true, false
	case "T":
		w.openThemeEditor(l)
		return true, false
	case "enter", " ":
		switch configDefinitions[w.configIndex].kind {
		case configText:
			w.beginEdit(l)
		case configAction:
			w.openConfigAction(l)
		default:
			w.change(l, 1)
		}
		return true, false
	case "left":
		if configDefinitions[w.configIndex].kind == configChoice {
			w.change(l, -1)
		}
		return true, false
	case "right":
		if configDefinitions[w.configIndex].kind == configChoice {
			w.change(l, 1)
		}
		return true, false
	}
	if next, ok := moveList(k, w.configIndex, len(configDefinitions)); ok {
		w.configIndex = next
		w.configTop = listEnsureVisible(w.configIndex, w.configTop, configVisibleRows(l.State.Page), len(configDefinitions))
		w.sync(l)
	}
	return true, false
}

func (w *configOverlay) openThemeEditor(l *Tab) {
	w.openEditor(l, &w.themeEditor, editorTheme, string(currentThemeJSON), currentTheme.Name)
}

func (w *configOverlay) openKeysEditor(l *Tab) {
	text := strings.TrimSpace(l.KeysJSON)
	if text == "" {
		text = defaultKeysJSON
	}
	w.openEditor(l, &w.keysEditor, editorKeys, text, currentKeymapName())
}

func (w *configOverlay) openConfigAction(l *Tab) {
	switch configDefinitions[w.configIndex].field {
	case protocol.ConfigKeys:
		w.openKeysEditor(l)
	default:
		w.openThemeEditor(l)
	}
}

const defaultKeysJSON = `{
  "version": 1,
  "bindings": {}
}`

func (w *configOverlay) openEditor(l *Tab, editor *jsonEditor, target configEditorTarget, text, name string) {
	editor.target = target
	editor.runes = []rune(text)
	editor.cursor = len(editor.runes)
	editor.top = 0
	editor.err = ""
	editor.name = name
	editor.selectAll = false
	w.editor = editor
	w.ensureEditorCursor(l)
	w.sync(l)
}

func (w *configOverlay) stopEditor(l *Tab) {
	w.editor = nil
}

func (w *configOverlay) editorTitle() string {
	if w.editor == nil {
		return ""
	}
	title := " Theme"
	switch w.editor.target {
	case editorKeys:
		title = " Keys"
	}
	if w.editor.name != "" {
		title += " — " + protocol.StripControls(w.editor.name)
	}
	return title
}

// editorPasteText keeps JSON line breaks and turns tabs into spaces; other
// terminal controls are dropped.
func editorPasteText(text string) string {
	var b strings.Builder
	for _, r := range text {
		switch {
		case r == '\n':
			b.WriteRune(r)
		case r == '\r':
		case r == '\t':
			b.WriteString("  ")
		case r < 32 || r == 127:
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (w *configOverlay) handleEditorKey(l *Tab, k string) (handled, quit bool) {
	switch k {
	case "esc":
		if !w.applyEditorText(l) {
			w.ensureEditorCursor(l)
			w.sync(l)
			return true, false
		}
		w.stopEditor(l)
		w.sync(l)
		return true, false
	case "ctrl-c":
		w.stopEditor(l)
		w.sync(l)
		return true, false
	case "ctrl-a":
		w.editor.selectAll = true
	case "ctrl-r":
		text := defaultThemeJSON()
		if w.editor.target == editorKeys {
			text = defaultKeysJSON
		}
		w.editor.runes = []rune(text)
		w.editor.cursor = len(w.editor.runes)
		w.editor.top = 0
		w.editor.selectAll = false
		w.editor.err = ""
		w.applyEditorText(l)
		w.ensureEditorCursor(l)
		w.sync(l)
		return true, false
	case "ctrl-y":
		if l.State.Clipboard == nil {
			l.clipboardUnavailable()
		} else if _, err := l.State.Clipboard.Write([]byte(OSC52(string(w.editor.runes)))); err != nil {
			l.clipboardUnavailable()
		} else if w.editor.target == editorKeys {
			l.showStatus("Keys JSON copied")
		} else {
			l.showStatus("Theme JSON copied")
		}
		return true, false
	case "left":
		w.editor.selectAll = false
		if w.editor.cursor > 0 {
			w.editor.cursor--
		}
	case "right":
		w.editor.selectAll = false
		if w.editor.cursor < len(w.editor.runes) {
			w.editor.cursor++
		}
	case "home":
		w.editor.selectAll = false
		w.editor.cursor = themeLineStart(w.editor.runes, w.editor.cursor)
	case "end":
		w.editor.selectAll = false
		w.editor.cursor = themeLineEnd(w.editor.runes, w.editor.cursor)
	case "up":
		w.editor.selectAll = false
		w.editor.cursor = themeMoveLine(w.editor.runes, w.editor.cursor, -1)
	case "down":
		w.editor.selectAll = false
		w.editor.cursor = themeMoveLine(w.editor.runes, w.editor.cursor, 1)
	case "pageup":
		w.editor.selectAll = false
		w.editor.cursor = themeMoveLine(w.editor.runes, w.editor.cursor, -themeVisibleRows(l.State.Page))
	case "pagedown":
		w.editor.selectAll = false
		w.editor.cursor = themeMoveLine(w.editor.runes, w.editor.cursor, themeVisibleRows(l.State.Page))
	case "backspace":
		if w.editor.selectAll {
			w.editor.runes = nil
			w.editor.cursor = 0
			w.editor.selectAll = false
			w.editor.err = ""
		} else if w.editor.cursor > 0 {
			w.editor.runes = append(w.editor.runes[:w.editor.cursor-1], w.editor.runes[w.editor.cursor:]...)
			w.editor.cursor--
			w.editor.err = ""
		}
	case "delete":
		if w.editor.selectAll {
			w.editor.runes = nil
			w.editor.cursor = 0
			w.editor.selectAll = false
			w.editor.err = ""
		} else if w.editor.cursor < len(w.editor.runes) {
			w.editor.runes = append(w.editor.runes[:w.editor.cursor], w.editor.runes[w.editor.cursor+1:]...)
			w.editor.err = ""
		}
	case "enter":
		w.insertEditorRune(l, '\n')
	case "tab":
		w.insertEditorText(l, "  ")
	case "ctrl-space":
		w.insertEditorRune(l, ' ')
	default:
		if runes := []rune(k); len(runes) == 1 {
			w.insertEditorRune(l, runes[0])
		}
	}
	w.ensureEditorCursor(l)
	w.sync(l)
	return true, false
}

func (w *configOverlay) insertEditorRune(l *Tab, r rune) {
	if w.editor.selectAll {
		w.editor.runes = nil
		w.editor.cursor = 0
		w.editor.top = 0
		w.editor.selectAll = false
	}
	w.editor.runes = append(w.editor.runes, 0)
	copy(w.editor.runes[w.editor.cursor+1:], w.editor.runes[w.editor.cursor:])
	w.editor.runes[w.editor.cursor] = r
	w.editor.cursor++
	w.editor.err = ""
}

func (w *configOverlay) insertEditorText(l *Tab, text string) {
	runes := []rune(text)
	if len(runes) == 0 {
		return
	}
	if w.editor.selectAll {
		w.editor.runes = nil
		w.editor.cursor = 0
		w.editor.top = 0
		w.editor.selectAll = false
	}
	w.editor.runes = append(w.editor.runes, make([]rune, len(runes))...)
	copy(w.editor.runes[w.editor.cursor+len(runes):], w.editor.runes[w.editor.cursor:])
	copy(w.editor.runes[w.editor.cursor:], runes)
	w.editor.cursor += len(runes)
	w.editor.err = ""
}

func (w *configOverlay) applyEditorText(l *Tab) bool {
	text := string(w.editor.runes)
	switch w.editor.target {
	case editorTheme:
		parsed, err := theme.Parse([]byte(text))
		if err != nil {
			w.editor.err = err.Error()
			return false
		}
		w.editor.err = ""
		w.editor.name = parsed.Name
		if l.ThemeChanged != nil {
			l.ThemeChanged(parsed, text)
		} else {
			SetTheme(parsed, text)
		}
	case editorKeys:
		parsed, err := keymap.Parse([]byte(text))
		if err != nil {
			w.editor.err = err.Error()
			return false
		}
		w.editor.err = ""
		w.editor.name = parsed.Document.Name
		if l.KeysChanged != nil {
			l.KeysChanged(parsed, text)
		} else {
			SetKeymap(parsed.Map, parsed.Document.Name)
		}
	}
	return true
}

func (w *configOverlay) ensureEditorCursor(l *Tab) {
	line, _ := themeLineCol(w.editor.runes, w.editor.cursor)
	visible := themeVisibleRows(l.State.Page)
	if line < w.editor.top {
		w.editor.top = line
	}
	if line >= w.editor.top+visible {
		w.editor.top = line - visible + 1
	}
	if w.editor.top < 0 {
		w.editor.top = 0
	}
}

func themeVisibleRows(st protocol.State) int {
	rows := st.Height - 6
	if rows < 1 {
		rows = 1
	}
	return rows
}

func themeLineCol(runes []rune, cursor int) (line, col int) {
	if cursor > len(runes) {
		cursor = len(runes)
	}
	for i := 0; i < cursor; i++ {
		if runes[i] == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}
	return line, col
}

func themeLineStart(runes []rune, cursor int) int {
	if cursor > len(runes) {
		cursor = len(runes)
	}
	for cursor > 0 && runes[cursor-1] != '\n' {
		cursor--
	}
	return cursor
}

func themeLineEnd(runes []rune, cursor int) int {
	if cursor > len(runes) {
		cursor = len(runes)
	}
	for cursor < len(runes) && runes[cursor] != '\n' {
		cursor++
	}
	return cursor
}

func themeMoveLine(runes []rune, cursor, delta int) int {
	line, col := themeLineCol(runes, cursor)
	target := line + delta
	if target < 0 {
		target = 0
	}
	lines := strings.Split(string(runes), "\n")
	if target >= len(lines) {
		target = len(lines) - 1
	}
	if target < 0 {
		return cursor
	}
	start := 0
	for i := 0; i < target; i++ {
		start += len([]rune(lines[i])) + 1
	}
	width := len([]rune(lines[target]))
	if col > width {
		col = width
	}
	return start + col
}

// themeCursorAt maps a click in the JSON editor text area to a rune cursor.
func (w *configOverlay) themeCursorAt(g themeEditorGeometry, x, y int) int {
	lines := strings.Split(string(w.editor.runes), "\n")
	lineIndex := w.editor.top + y - g.textY
	if lineIndex < 0 {
		lineIndex = 0
	}
	if lineIndex >= len(lines) {
		lineIndex = len(lines) - 1
	}
	cursorLine, cursorCol := themeLineCol(w.editor.runes, w.editor.cursor)
	left := 0
	if lineIndex == cursorLine && cursorCol >= g.textW {
		left = cursorCol - g.textW + 1
	}
	line := []rune(lines[lineIndex])
	cell := x - g.textX + left
	if cell < 0 {
		cell = 0
	}
	used, index := 0, 0
	for index < len(line) {
		w := textwidth.RuneWidth(line[index])
		if w < 1 {
			w = 1
		}
		if used+w > cell {
			break
		}
		used += w
		index++
	}
	offset := 0
	for i := 0; i < lineIndex; i++ {
		offset += len([]rune(lines[i])) + 1
	}
	return offset + index
}

func (w *configOverlay) handleMouse(l *Tab, ev MouseEvent) bool {
	if w.editor != nil {
		if ev.Wheel != 0 {
			w.editor.top += ev.Wheel * 3
			lines := len(strings.Split(string(w.editor.runes), "\n"))
			maxTop := lines - themeVisibleRows(l.State.Page)
			if maxTop < 0 {
				maxTop = 0
			}
			if w.editor.top < 0 {
				w.editor.top = 0
			}
			if w.editor.top > maxTop {
				w.editor.top = maxTop
			}
			w.sync(l)
			return true
		}
		if !ev.Press || ev.Button != MouseButtonLeft {
			return true
		}
		g := themeEditorGeometryFor(l.State.Page)
		x, y := mouseCell(ev)
		if !g.ok || x < g.textX || x >= g.textX+g.textW ||
			y < g.textY || y >= g.textY+g.rows {
			return true
		}
		w.editor.cursor = w.themeCursorAt(g, x, y)
		w.editor.selectAll = false
		w.ensureEditorCursor(l)
		w.sync(l)
		return true
	}
	if ev.Wheel != 0 {
		w.configTop = listWheelTop(w.configTop, ev.Wheel, configVisibleRows(l.State.Page), len(configDefinitions))
		w.sync(l)
		return true
	}
	layout := LayoutConfig(l.State.Page, &w.configView)
	if layout.BoxW <= 0 {
		return true
	}
	if ev.Motion {
		if w.configEditing {
			return true
		}
		x, y := mouseCell(ev)
		if index, ok := listRowAt(layout.Rects, layout.Top, x, y); ok {
			next, top := listHoverWindow(w.configIndex, w.configTop, configVisibleRows(l.State.Page), len(configDefinitions), index)
			if next != w.configIndex || top != w.configTop {
				w.configIndex, w.configTop = next, top
				w.sync(l)
			}
		}
		return true
	}
	if !ev.Press || ev.Button != MouseButtonLeft {
		return true
	}
	if mouseCloseHit(MenuLayout{Close: layout.Close}, ev) {
		w.close(l)
		return true
	}
	x, y := mouseCell(ev)
	if index, ok := listRowAt(layout.Rects, layout.Top, x, y); ok {
		if w.configEditing && index == w.configIndex && x >= layout.ValueX {
			w.configEditCur = textOffsetAt(w.configEditValue, w.configEditCur, w.configEditAll, x-layout.ValueX, layout.ValueW)
			w.configEditAll = false
			w.sync(l)
			return true
		}
		if w.configEditing {
			w.commitEdit(l)
		}
		w.configIndex = index
		def := configDefinitions[index]
		switch def.kind {
		case configText:
			w.beginEdit(l)
		case configAction:
			w.openThemeEditor(l)
		default:
			w.change(l, 1)
		}
		return true
	}
	w.close(l)
	return true
}

func configVisibleRows(st protocol.State) int {
	rows := st.Height - 4
	if rows < 1 {
		rows = 1
	}
	return rows
}

// ConfigLayout describes the settings window in terminal cells.
type ConfigLayout struct {
	Title, Hint string
	Index, Top  int
	BoxX, BoxY  int
	BoxW, BoxH  int
	LabelW      int
	ValueX      int
	ValueW      int
	Rects       []protocol.Rect
	Close       protocol.Rect
}

func LayoutConfig(st protocol.State, v *ConfigView) ConfigLayout {
	if v == nil || len(v.Rows) == 0 || st.Width < 8 || st.Height < 4 {
		return ConfigLayout{}
	}
	boxW := minInt(st.Width-4, 100)
	if boxW < 48 {
		boxW = st.Width
	}
	if boxW < 8 {
		return ConfigLayout{}
	}
	inner := boxW - 4
	labelW := 0
	for _, row := range v.Rows {
		if n := textwidth.StringWidth(row.Label); n > labelW {
			labelW = n
		}
	}
	if labelW > inner/2 {
		labelW = inner / 2
	}
	if labelW < 1 {
		labelW = 1
	}
	valueW := inner - labelW - 2
	if valueW < 1 {
		valueW = 1
		labelW = inner - 3
		if labelW < 1 {
			labelW = 1
		}
	}
	active := listIndex(v.Index, len(v.Rows))
	maxRows := st.Height - 4
	if maxRows < 1 {
		maxRows = 1
	}
	visible := len(v.Rows)
	if visible > maxRows {
		visible = maxRows
	}
	top := listClampTop(v.Top, visible, len(v.Rows))
	boxH := visible + 4
	if boxH > st.Height {
		boxH = st.Height
	}
	x := (st.Width - boxW) / 2
	y := (st.Height - boxH) / 2
	rects := make([]protocol.Rect, 0, visible)
	for i := 0; i < visible; i++ {
		rects = append(rects, protocol.Rect{X: x + 1, Y: y + 2 + i, W: boxW - 2, H: 1})
	}
	return ConfigLayout{
		Title: "Config", Index: active, Top: top,
		BoxX: x, BoxY: y, BoxW: boxW, BoxH: boxH,
		LabelW: labelW, ValueX: x + 2 + labelW + 2, ValueW: valueW,
		Rects: rects,
		Close: protocol.Rect{X: x + boxW - 3, Y: y, W: 3, H: 1},
	}
}

type themeEditorGeometry struct {
	boxX, boxY, boxW, boxH int
	textX, textY, textW    int
	rows                   int
	ok                     bool
}

func themeEditorGeometryFor(st protocol.State) themeEditorGeometry {
	if st.Width < 8 || st.Height < 5 {
		return themeEditorGeometry{}
	}
	boxW := minInt(st.Width-4, 120)
	if boxW < 40 {
		boxW = st.Width
	}
	if boxW < 8 {
		return themeEditorGeometry{}
	}
	boxH := st.Height - 2
	if boxH < 5 {
		boxH = st.Height
	}
	boxX := (st.Width - boxW) / 2
	boxY := (st.Height - boxH) / 2
	textW, rows := boxW-4, boxH-4
	if textW < 1 || rows < 1 {
		return themeEditorGeometry{}
	}
	return themeEditorGeometry{
		boxX: boxX, boxY: boxY, boxW: boxW, boxH: boxH,
		textX: boxX + 2, textY: boxY + 2, textW: textW,
		rows: rows, ok: true,
	}
}

func drawDocumentEditor(c *chromeCanvas, st protocol.State, v *ConfigView) ConfigLayout {
	g := themeEditorGeometryFor(st)
	if c == nil || v == nil || !g.ok {
		return ConfigLayout{}
	}
	title := v.EditorTitle
	if title == "" {
		title = " Editor"
	}
	layout := ConfigLayout{
		Title: title, BoxX: g.boxX, BoxY: g.boxY, BoxW: g.boxW, BoxH: g.boxH,
		Close: protocol.Rect{X: g.boxX + g.boxW - 3, Y: g.boxY, W: 3, H: 1},
	}
	pal := modalPaletteFor(st)
	modalFrame(c, MenuLayout{
		Title: layout.Title, BoxX: layout.BoxX, BoxY: layout.BoxY,
		BoxW: layout.BoxW, BoxH: layout.BoxH, Close: layout.Close,
	}, pal)

	textX, textY := g.textX, g.textY
	textW, rows := g.textW, g.rows
	runes := []rune(v.EditorText)
	lines := strings.Split(string(runes), "\n")
	cursorLine, cursorCol := themeLineCol(runes, v.EditorCursor)
	top := v.EditorTop
	if top > len(lines)-1 {
		top = len(lines) - 1
	}
	if top < 0 {
		top = 0
	}
	for i := 0; i < rows && top+i < len(lines); i++ {
		line := []rune(lines[top+i])
		left := 0
		if top+i == cursorLine && cursorCol >= textW {
			left = cursorCol - textW + 1
		}
		if left > len(line) {
			left = len(line)
		}
		end := left + textW
		if end > len(line) {
			end = len(line)
		}
		fg := pal.fg
		if v.EditorSelectAll {
			c.fill(textX, textY+i, textW, 1, pal.activeBG)
			fg = pal.activeFG
		}
		c.text(textX, textY+i, string(line[left:end]), fg, 0)
		if top+i == cursorLine {
			col := cursorCol - left
			if col >= 0 && col < textW {
				ch := ' '
				if cursorCol >= 0 && cursorCol < len(line) {
					ch = line[cursorCol]
				}
				cx := textX + textwidth.StringWidth(string(line[left:left+col]))
				if cx < c.w && textY+i < c.h {
					c.put(cx, textY+i, ch, pal.caretFG, protocol.AttrBold)
					c.cells[(textY+i)*c.w+cx].BG = pal.activeBG
				}
			}
		}
	}
	hint := " Esc apply · Ctrl-C cancel · Ctrl-A all · Ctrl-R reset · Ctrl-Y copy "
	hintFG := pal.fg
	if v.EditorErr != "" {
		hint = " Ctrl-C cancel · ! " + v.EditorErr
		hintFG = pal.errFG
	}
	c.text(g.boxX+2, g.boxY+g.boxH-2,
		textwidth.Pad(textwidth.Truncate(hint, g.boxW-4), g.boxW-4), hintFG, protocol.AttrBold)
	modalDim(c, MenuLayout{
		BoxX: layout.BoxX, BoxY: layout.BoxY, BoxW: layout.BoxW, BoxH: layout.BoxH,
	}, pal)
	return layout
}

// DrawConfig paints the settings window on a full-screen canvas.
func DrawConfig(c *chromeCanvas, st protocol.State, v *ConfigView) ConfigLayout {
	if v != nil && v.Editor {
		return drawDocumentEditor(c, st, v)
	}
	layout := LayoutConfig(st, v)
	if layout.BoxW <= 0 {
		return layout
	}
	pal := modalPaletteFor(st)
	modalFrame(c, MenuLayout{
		Title: layout.Title, BoxX: layout.BoxX, BoxY: layout.BoxY,
		BoxW: layout.BoxW, BoxH: layout.BoxH, Close: layout.Close,
	}, pal)
	fg := pal.fg
	for i := 0; i < len(layout.Rects); i++ {
		idx := layout.Top + i
		if idx >= len(v.Rows) {
			break
		}
		row := v.Rows[idx]
		y := layout.BoxY + 2 + i
		rowBG, rowFG := pal.bg, fg
		if idx == layout.Index {
			rowBG, rowFG = pal.activeBG, pal.activeFG
		}
		c.fill(layout.BoxX+1, y, layout.BoxW-2, 1, rowBG)
		if idx == layout.Index {
			c.text(layout.BoxX+1, y, choiceCursor, rowFG, protocol.AttrBold)
		}
		c.text(layout.BoxX+2, y,
			textwidth.Pad(textwidth.Truncate(row.Label, layout.LabelW), layout.LabelW),
			rowFG, protocol.AttrBold)
		if idx == layout.Index && v.Editing {
			c.fill(layout.ValueX, y, layout.ValueW, 1, pal.inputBG)
			head, at, tail, show := promptParts("", v.EditValue, v.EditCursor, v.EditSelectAll, layout.ValueW)
			c.text(layout.ValueX, y, head, fg, protocol.AttrBold)
			cx := layout.ValueX + textwidth.StringWidth(head)
			if show {
				c.put(cx, y, at, pal.caretFG, protocol.AttrBold)
				if cx < c.w {
					c.cells[y*c.w+cx].BG = pal.activeBG
				}
				cx++
			}
			c.text(cx, y, tail, fg, protocol.AttrBold)
			continue
		}
		value := row.Value
		if v.Loading {
			value = "…"
		}
		c.text(layout.ValueX, y,
			textwidth.Pad(textwidth.Truncate(value, layout.ValueW), layout.ValueW),
			rowFG, protocol.AttrBold)
	}
	hint := " ↑↓ move · Enter change · Space toggle · Esc close · * saved in profile "
	hintFG := fg
	if v.Editing {
		hint = " Enter apply · Esc cancel "
	} else if v.Err != "" {
		hint = " ! " + v.Err
		hintFG = pal.errFG
	}
	c.text(layout.BoxX+2, layout.BoxY+layout.BoxH-2,
		textwidth.Pad(textwidth.Truncate(hint, layout.BoxW-4), layout.BoxW-4), hintFG, protocol.AttrBold)
	modalDim(c, MenuLayout{
		BoxX: layout.BoxX, BoxY: layout.BoxY, BoxW: layout.BoxW, BoxH: layout.BoxH,
	}, pal)
	return layout
}
