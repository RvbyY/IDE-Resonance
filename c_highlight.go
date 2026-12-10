package main

import (
	"path/filepath"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/textarea"
)

var cKeywords = map[string]struct{}{
	"auto": {}, "break": {}, "case": {}, "char": {}, "const": {},
	"continue": {}, "default": {}, "do": {}, "double": {}, "else": {},
	"enum": {}, "extern": {}, "float": {}, "for": {}, "goto": {},
	"if": {}, "inline": {}, "int": {}, "long": {}, "register": {},
	"restrict": {}, "return": {}, "short": {}, "signed": {},
	"sizeof": {}, "static": {}, "struct": {}, "switch": {},
	"typedef": {}, "union": {}, "unsigned": {}, "void": {},
	"volatile": {}, "while": {},
}

var cBuiltinTypes = map[string]struct{}{
	"_Bool": {}, "_Complex": {}, "_Imaginary": {},
}

var cConstants = map[string]struct{}{
	"NULL": {}, "false": {}, "true": {},
}

type cHighlightState struct {
	firstIdentifier int
	previousWord    string
	inStruct        bool
	pendingStruct   bool
}

func cHighlighter(line []rune) []textarea.Highlight {
	highlights := make([]textarea.Highlight, 0)
	state := cHighlightState{firstIdentifier: -1}

	for i := 0; i < len(line); {
		switch {
		case line[i] == '#' && isCPreprocessorStart(line, i):
			end := i + 1
			for end < len(line) && unicode.IsSpace(line[end]) {
				end++
			}
			directiveEnd := scanCIdentifier(line, end)
			if directiveEnd > end {
				highlights = append(highlights, goHighlight(i, directiveEnd, goKeywordColor))
				i = directiveEnd
			} else {
				i++
			}
		case line[i] == '/' && i+1 < len(line) && line[i+1] == '/':
			highlights = append(highlights, goHighlight(i, len(line), goCommentColor))
			return highlights
		case line[i] == '/' && i+1 < len(line) && line[i+1] == '*':
			end := scanCBlockComment(line, i)
			highlights = append(highlights, goHighlight(i, end, goCommentColor))
			i = end
		case line[i] == '"' || line[i] == '\'':
			end := scanCQuotedText(line, i)
			highlights = append(highlights, goHighlight(i, end, goStringColor))
			i = end
		case isCIdentifierStart(line[i]):
			start := i
			i = scanCIdentifier(line, i)
			word := string(line[start:i])
			color := cIdentifierColor(line, start, i, word, state)
			highlights = append(highlights, goHighlight(start, i, color))
			if state.firstIdentifier < 0 {
				state.firstIdentifier = start
			}
			if word == "struct" || word == "union" || word == "enum" {
				state.pendingStruct = true
			}
			state.previousWord = word
		case unicode.IsDigit(line[i]):
			start := i
			i = scanCNumber(line, i)
			highlights = append(highlights, goHighlight(start, i, goNumberColor))
			state.previousWord = ""
		default:
			if line[i] == '{' && state.pendingStruct {
				state.inStruct = true
				state.pendingStruct = false
			} else if line[i] == '}' {
				state.inStruct = false
				state.pendingStruct = false
			}
			if !unicode.IsSpace(line[i]) {
				state.previousWord = ""
			}
			i++
		}
	}

	return highlights
}

func isCPreprocessorStart(line []rune, start int) bool {
	for i := 0; i < start; i++ {
		if !unicode.IsSpace(line[i]) {
			return false
		}
	}
	return true
}

func cIdentifierColor(line []rune, start, end int, word string, state cHighlightState) string {
	switch {
	case isCTypeName(word) || state.previousWord == "struct" ||
		state.previousWord == "union" || state.previousWord == "enum":
		return goTypeColor
	case isCKeyword(word):
		return goKeywordColor
	case isCConstant(word):
		return goConstantColor
	case nextNonSpace(line, end) == '(':
		return goFunctionColor
	case isCStructField(line, end, state):
		return goStructureColor
	case len(word) > 0 && word[0] == '#':
		return goKeywordColor
	default:
		return goVariableColor
	}
}

func isCKeyword(word string) bool {
	_, ok := cKeywords[word]
	return ok
}

func isCConstant(word string) bool {
	if _, ok := cConstants[word]; ok {
		return true
	}
	return len(word) > 1 && word[0] >= 'A' && word[0] <= 'Z' &&
		strings.IndexFunc(word, func(r rune) bool {
			return unicode.IsLower(r)
		}) < 0
}

func isCBuiltinType(word string) bool {
	_, ok := cBuiltinTypes[word]
	return ok
}

func isCIdentifierStart(char rune) bool {
	return unicode.IsLetter(char) || char == '_'
}

func scanCIdentifier(line []rune, start int) int {
	i := start + 1
	for i < len(line) && (unicode.IsLetter(line[i]) || unicode.IsDigit(line[i]) || line[i] == '_') {
		i++
	}
	return i
}

func scanCNumber(line []rune, start int) int {
	i := start + 1
	for i < len(line) && (unicode.IsLetter(line[i]) || unicode.IsDigit(line[i]) ||
		strings.ContainsRune("._", line[i])) {
		i++
	}
	return i
}

func scanCQuotedText(line []rune, start int) int {
	quote := line[start]
	for i := start + 1; i < len(line); i++ {
		if line[i] == '\\' {
			i = min(i+1, len(line)-1)
			continue
		}
		if line[i] == quote {
			return i + 1
		}
	}
	return len(line)
}

func scanCBlockComment(line []rune, start int) int {
	for i := start + 2; i+1 < len(line); i++ {
		if line[i] == '*' && line[i+1] == '/' {
			return i + 2
		}
	}
	return len(line)
}

func isCStructField(line []rune, end int, state cHighlightState) bool {
	if !state.inStruct || !isCTypeName(state.previousWord) ||
		nextNonSpace(line, end) == '(' {
		return false
	}
	next := end
	for next < len(line) && unicode.IsSpace(line[next]) {
		next++
	}
	return next < len(line) && strings.ContainsRune(";,[=", line[next])
}

func isCTypeName(word string) bool {
	return isCBuiltinType(word) ||
		word == "char" || word == "double" || word == "float" ||
		word == "int" || word == "long" || word == "short" ||
		word == "signed" || word == "unsigned" || word == "void"
}

func syntaxHighlighter(filename string) textarea.Highlighter {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".go":
		return goHighlighter
	case ".c", ".h":
		return cHighlighter
	default:
		return nil
	}
}

func sourceLanguage(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".go":
		return "GO"
	case ".c":
		return "C"
	case ".h":
		return "C HEADER"
	default:
		return "TEXT"
	}
}
