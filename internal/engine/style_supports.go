package engine

import "strings"

// supportsCondition evaluates a CSS @supports condition. Syntax the parser
// cannot evaluate returns false, so a page's guarded fallback stays in force
// instead of being applied by accident.
func supportsCondition(cond string) bool {
	p := &supportsParser{s: cond}
	v, ok := p.parseOr()
	p.skipSpace()
	return ok && p.i == len(p.s) && v
}

type supportsParser struct {
	s string
	i int
}

func (p *supportsParser) skipSpace() {
	for p.i < len(p.s) && isCSSSpace(p.s[p.i]) {
		p.i++
	}
}

// consumeWord matches an and/or/not keyword, case-insensitively, without
// swallowing a longer identifier.
func (p *supportsParser) consumeWord(w string) bool {
	if len(p.s)-p.i < len(w) || !strings.EqualFold(p.s[p.i:p.i+len(w)], w) {
		return false
	}
	end := p.i + len(w)
	if end < len(p.s) && isCSSIdentChar(p.s[end]) {
		return false
	}
	p.i = end
	return true
}

func (p *supportsParser) parseOr() (bool, bool) {
	v, ok := p.parseAnd()
	if !ok {
		return false, false
	}
	for {
		p.skipSpace()
		if !p.consumeWord("or") {
			return v, true
		}
		rhs, ok := p.parseAnd()
		if !ok {
			return false, false
		}
		v = v || rhs
	}
}

func (p *supportsParser) parseAnd() (bool, bool) {
	v, ok := p.parseNot()
	if !ok {
		return false, false
	}
	for {
		p.skipSpace()
		if !p.consumeWord("and") {
			return v, true
		}
		rhs, ok := p.parseNot()
		if !ok {
			return false, false
		}
		v = v && rhs
	}
}

func (p *supportsParser) parseNot() (bool, bool) {
	p.skipSpace()
	if p.consumeWord("not") {
		v, ok := p.parseNot()
		return !v, ok
	}
	return p.parsePrimary()
}

func (p *supportsParser) parsePrimary() (bool, bool) {
	p.skipSpace()
	if p.i >= len(p.s) {
		return false, false
	}
	if p.s[p.i] == '(' {
		start := p.i + 1
		end := matchingParen(p.s, p.i)
		if end < 0 {
			return false, false
		}
		inner := strings.TrimSpace(p.s[start:end])
		p.i = end + 1
		if indexTopLevel(inner, ':') > 0 {
			return supportsDeclaration(inner), true
		}
		return supportsCondition(inner), true
	}
	name, args, ok := p.readFunction()
	if !ok {
		return false, false
	}
	switch name {
	case "selector":
		_, err := ParseSelector(args)
		return err == nil, true
	default:
		// An unknown feature test is valid syntax that the engine does not
		// support, so it evaluates false.
		return false, true
	}
}

// readFunction reads a name(...) supports feature at the current position.
func (p *supportsParser) readFunction() (string, string, bool) {
	start := p.i
	for p.i < len(p.s) && (isCSSIdentChar(p.s[p.i]) || p.s[p.i] == '-') {
		p.i++
	}
	if p.i == start {
		return "", "", false
	}
	name := strings.ToLower(p.s[start:p.i])
	p.skipSpace()
	if p.i >= len(p.s) || p.s[p.i] != '(' {
		return "", "", false
	}
	end := matchingParen(p.s, p.i)
	if end < 0 {
		return "", "", false
	}
	args := p.s[p.i+1 : end]
	p.i = end + 1
	return name, args, true
}

// supportsDeclaration reports whether the engine implements a declaration.
// Support is decided by property name; value grammars are approximated, which
// matches how feature queries are written in practice.
func supportsDeclaration(decl string) bool {
	idx := indexTopLevel(decl, ':')
	if idx <= 0 {
		return false
	}
	prop := strings.ToLower(strings.TrimSpace(decl[:idx]))
	if prop == "" {
		return false
	}
	if strings.HasPrefix(prop, "--") {
		// Custom properties are always supported.
		return true
	}
	return supportsProperties[prop]
}

// supportsProperties mirrors the properties handled by applyDeclWithAbort.
var supportsProperties = map[string]bool{
	"-webkit-line-clamp":    true,
	"align-items":           true,
	"align-self":            true,
	"aspect-ratio":          true,
	"background":            true,
	"background-color":      true,
	"background-image":      true,
	"background-position":   true,
	"background-size":       true,
	"border":                true,
	"border-bottom":         true,
	"border-bottom-color":   true,
	"border-bottom-style":   true,
	"border-bottom-width":   true,
	"border-color":          true,
	"border-left":           true,
	"border-left-color":     true,
	"border-left-style":     true,
	"border-left-width":     true,
	"border-right":          true,
	"border-right-color":    true,
	"border-right-style":    true,
	"border-right-width":    true,
	"border-style":          true,
	"border-top":            true,
	"border-top-color":      true,
	"border-top-style":      true,
	"border-top-width":      true,
	"border-width":          true,
	"bottom":                true,
	"box-sizing":            true,
	"clear":                 true,
	"clip":                  true,
	"clip-path":             true,
	"color":                 true,
	"column-count":          true,
	"column-gap":            true,
	"column-width":          true,
	"columns":               true,
	"content":               true,
	"display":               true,
	"flex":                  true,
	"flex-basis":            true,
	"flex-direction":        true,
	"flex-flow":             true,
	"flex-grow":             true,
	"flex-shrink":           true,
	"flex-wrap":             true,
	"float":                 true,
	"font":                  true,
	"font-size":             true,
	"font-style":            true,
	"font-weight":           true,
	"gap":                   true,
	"grid-area":             true,
	"grid-auto-flow":        true,
	"grid-column":           true,
	"grid-column-end":       true,
	"grid-column-start":     true,
	"grid-row":              true,
	"grid-row-end":          true,
	"grid-row-gap":          true,
	"grid-row-start":        true,
	"grid-template":         true,
	"grid-template-areas":   true,
	"grid-template-columns": true,
	"grid-template-rows":    true,
	"height":                true,
	"inset":                 true,
	"inset-block":           true,
	"inset-block-end":       true,
	"inset-block-start":     true,
	"inset-inline":          true,
	"inset-inline-end":      true,
	"inset-inline-start":    true,
	"justify-content":       true,
	"justify-items":         true,
	"justify-self":          true,
	"left":                  true,
	"line-clamp":            true,
	"line-height":           true,
	"list-style":            true,
	"list-style-type":       true,
	"margin":                true,
	"margin-block":          true,
	"margin-block-end":      true,
	"margin-block-start":    true,
	"margin-bottom":         true,
	"margin-inline":         true,
	"margin-inline-end":     true,
	"margin-inline-start":   true,
	"margin-left":           true,
	"margin-right":          true,
	"margin-top":            true,
	"max-height":            true,
	"max-width":             true,
	"min-height":            true,
	"min-width":             true,
	"object-fit":            true,
	"object-position":       true,
	"opacity":               true,
	"order":                 true,
	"overflow":              true,
	"overflow-x":            true,
	"overflow-y":            true,
	"padding":               true,
	"padding-block":         true,
	"padding-block-end":     true,
	"padding-block-start":   true,
	"padding-bottom":        true,
	"padding-inline":        true,
	"padding-inline-end":    true,
	"padding-inline-start":  true,
	"padding-left":          true,
	"padding-right":         true,
	"padding-top":           true,
	"place-items":           true,
	"place-self":            true,
	"pointer-events":        true,
	"position":              true,
	"right":                 true,
	"row-gap":               true,
	"text-align":            true,
	"text-decoration":       true,
	"text-decoration-line":  true,
	"text-indent":           true,
	"text-overflow":         true,
	"text-transform":        true,
	"top":                   true,
	"transform":             true,
	"vertical-align":        true,
	"visibility":            true,
	"white-space":           true,
	"word-break":            true,
	"word-wrap":             true,
	"overflow-wrap":         true,
	"width":                 true,
	"z-index":               true,
}
