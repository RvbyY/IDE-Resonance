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
	firstIdentifier := -1
	previousWord := ""

	for i := 0; i < len(line); {
		switch {
		case line[i] == '/' && i+1 < len(line) && line[i+1] == '/':
			highlights = append(highlights, textarea.Highlight{Start: i, End: len(line), Foreground: goCommentColor})
			return highlights
		case line[i] == '/' && i+1 < len(line) && line[i+1] == '*':
			end := i + 2
			for end+1 < len(line) && !(line[end] == '*' && line[end+1] == '/') {
				end++
			}
			if end+1 < len(line) {
				end += 2
			} else {
				end = len(line)
			}
			highlights = append(highlights, textarea.Highlight{Start: i, End: end, Foreground: goCommentColor})
			i = end
		case line[i] == '"' || line[i] == '\'' || line[i] == '`':
			start, quote := i, line[i]
			i++
			for i < len(line) {
				if quote != '`' && line[i] == '\\' {
					i = min(i+2, len(line))
					continue
				}
				if line[i] == quote {
					i++
					break
				}
				i++
			}
			highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goStringColor})
		case unicode.IsLetter(line[i]) || line[i] == '_':
			start := i
			i++
			for i < len(line) && (unicode.IsLetter(line[i]) || unicode.IsDigit(line[i]) || line[i] == '_') {
				i++
			}
			word := string(line[start:i])
			switch {
			case isGoKeyword(word):
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goKeywordColor})
			case isGoConstant(word) || previousWord == "const":
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goConstantColor})
			case previousWord == "var":
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goVariableColor})
			case isGoBuiltinType(word) || previousWord == "type":
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goTypeColor})
			case isGoPackageName(previousWord):
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goStructureColor})
			case nextNonSpace(line, i) == '(':
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goFunctionColor})
			case unicode.IsUpper([]rune(word)[0]) || isGoStructField(line, start, i, firstIdentifier):
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goStructureColor})
			case isShortVariableDeclaration(line, i):
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goVariableColor})
			case nextNonSpace(line, i) == ':':
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goStructureColor})
			default:
				highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goVariableColor})
			}
			if firstIdentifier < 0 {
				firstIdentifier = start
			}
			previousWord = word
		case unicode.IsDigit(line[i]):
			start := i
			i++
			for i < len(line) && (unicode.IsLetter(line[i]) || unicode.IsDigit(line[i]) || strings.ContainsRune("._", line[i])) {
				i++
			}
			highlights = append(highlights, textarea.Highlight{Start: start, End: i, Foreground: goNumberColor})
			previousWord = ""
		default:
			if !unicode.IsSpace(line[i]) {
				previousWord = ""
			}
			i++
		}
	}

	return highlights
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
