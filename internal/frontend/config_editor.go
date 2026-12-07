package frontend

// configEditorTarget selects which document the shared JSON editor applies.
type configEditorTarget uint8

const (
	editorTheme configEditorTarget = iota + 1
	editorKeys
)

// jsonEditor is the shared multiline JSON editor state for the Config window.
// Only one document is edited at a time, so configOverlay points at the active
// one.
type jsonEditor struct {
	target    configEditorTarget
	runes     []rune
	cursor    int
	top       int
	err       string
	name      string
	selectAll bool
}
