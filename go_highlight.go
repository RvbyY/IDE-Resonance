package main

import (
	"strings"
	"unicode"

	"charm.land/bubbles/v2/textarea"
)

const (
	goKeywordColor   = "#fcade7"
	goTypeColor      = "#bffcad"
	goStructureColor = "#fcdfad"
	goFunctionColor  = "#71d0fc"
	goVariableColor  = "#c2adfc"
	goConstantColor  = "#ffbeb8"
	goStringColor    = "#79c3a4"
	goCommentColor   = "#5c6370"
	goNumberColor    = "#ffbeb8"
)

var goKeywords = map[string]struct{}{
	"break": {}, "case": {}, "chan": {}, "const": {}, "continue": {},
	"default": {}, "defer": {}, "else": {}, "fallthrough": {}, "for": {},
	"func": {}, "go": {}, "goto": {}, "if": {}, "import": {}, "interface": {},
	"map": {}, "package": {}, "range": {}, "return": {}, "select": {},
	"struct": {}, "switch": {}, "type": {}, "var": {},
}

var goBuiltinTypes = map[string]struct{}{
	"any": {}, "bool": {}, "byte": {}, "comparable": {}, "complex64": {},
	"complex128": {}, "error": {}, "float32": {}, "float64": {}, "int": {},
	"int8": {}, "int16": {}, "int32": {}, "int64": {}, "rune": {},
	"string": {}, "uint": {}, "uint8": {}, "uint16": {}, "uint32": {},
	"uint64": {}, "uintptr": {},
}

var goConstants = map[string]struct{}{
	"false": {}, "iota": {}, "nil": {}, "true": {},
}

func goHighlighter(line []rune) []textarea.Highlight {
	highlights := make([]textarea.Highlight, 0)
	state := goHighlightState{firstIdentifier: -1}

	for i := 0; i < len(line); {
		switch {
		case isGoCommentStart(line, i):
			end, lineComment := scanGoComment(line, i)
			highlights = append(highlights, goHighlight(i, end, goCommentColor))
			if lineComment {
				return highlights
			}
			i = end
		case isGoQuote(line[i]):
			end := scanGoString(line, i)
			highlights = append(highlights, goHighlight(i, end, goStringColor))
			i = end
		case isGoIdentifierStart(line[i]):
			start := i
			i = scanGoIdentifier(line, i)
			word := string(line[start:i])
			color := goIdentifierColor(line, start, i, word, state)
			highlights = append(highlights, goHighlight(start, i, color))
			if state.firstIdentifier < 0 {
				state.firstIdentifier = start
			}
			state.previousWord = word
		case unicode.IsDigit(line[i]):
			start := i
			i = scanGoNumber(line, i)
			highlights = append(highlights, goHighlight(start, i, goNumberColor))
			state.previousWord = ""
		default:
			if !unicode.IsSpace(line[i]) {
				state.previousWord = ""
			}
			i++
		}
	}

	return highlights
}

type goHighlightState struct {
	firstIdentifier int
	previousWord    string
}

func goIdentifierColor(line []rune, start, end int, word string, state goHighlightState) string {
	switch {
	case isGoKeyword(word):
		return goKeywordColor
	case isGoConstant(word) || state.previousWord == "const":
		return goConstantColor
	case state.previousWord == "var":
		return goVariableColor
	case isGoBuiltinType(word) || state.previousWord == "type":
		return goTypeColor
	case isGoPackageName(state.previousWord):
		return goStructureColor
	case nextNonSpace(line, end) == '(':
		return goFunctionColor
	case unicode.IsUpper(line[start]) || isGoStructField(line, start, end, state.firstIdentifier):
		return goStructureColor
	case isShortVariableDeclaration(line, end):
		return goVariableColor
	case nextNonSpace(line, end) == ':':
		return goStructureColor
	default:
		return goVariableColor
	}
}

func isGoCommentStart(line []rune, start int) bool {
	return line[start] == '/' && start+1 < len(line) &&
		(line[start+1] == '/' || line[start+1] == '*')
}

func scanGoComment(line []rune, start int) (int, bool) {
	if line[start+1] == '/' {
		return len(line), true
	}

	end := start + 2
	for end+1 < len(line) && !(line[end] == '*' && line[end+1] == '/') {
		end++
	}
	if end+1 < len(line) {
		return end + 2, false
	}
	return len(line), false
}

func isGoQuote(char rune) bool {
	return char == '"' || char == '\'' || char == '`'
}

func scanGoString(line []rune, start int) int {
	quote := line[start]
	for i := start + 1; i < len(line); i++ {
		if quote != '`' && line[i] == '\\' {
			i = min(i+1, len(line)-1)
			continue
		}
		if line[i] == quote {
			return i + 1
		}
	}
	return len(line)
}

func isGoIdentifierStart(char rune) bool {
	return unicode.IsLetter(char) || char == '_'
}

func scanGoIdentifier(line []rune, start int) int {
	i := start + 1
	for i < len(line) && (unicode.IsLetter(line[i]) || unicode.IsDigit(line[i]) || line[i] == '_') {
		i++
	}
	return i
}

func scanGoNumber(line []rune, start int) int {
	i := start + 1
	for i < len(line) && (unicode.IsLetter(line[i]) || unicode.IsDigit(line[i]) || strings.ContainsRune("._", line[i])) {
		i++
	}
	return i
}

func goHighlight(start, end int, color string) textarea.Highlight {
	return textarea.Highlight{Start: start, End: end, Foreground: color}
}

func isGoKeyword(word string) bool {
	_, ok := goKeywords[word]
	return ok
}

func isGoBuiltinType(word string) bool {
	_, ok := goBuiltinTypes[word]
	return ok
}

func isGoConstant(word string) bool {
	_, ok := goConstants[word]
	return ok
}

func isGoPackageName(previousWord string) bool {
	return previousWord == "import" || previousWord == "package"
}

func isShortVariableDeclaration(line []rune, i int) bool {
	for i < len(line) && unicode.IsSpace(line[i]) {
		i++
	}
	return i+1 < len(line) && line[i] == ':' && line[i+1] == '='
}

func nextNonSpace(line []rune, i int) rune {
	for i < len(line) && unicode.IsSpace(line[i]) {
		i++
	}
	if i < len(line) {
		return line[i]
	}
	return 0
}

func isGoStructField(line []rune, start, end, firstIdentifier int) bool {
	if firstIdentifier != start || end >= len(line) || !unicode.IsSpace(line[end]) {
		return false
	}
	next := end
	for next < len(line) && unicode.IsSpace(line[next]) {
		next++
	}
	return next < len(line) && (unicode.IsLetter(line[next]) || line[next] == '_')
}
