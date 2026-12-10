package main

import (
	"strings"
	"testing"
)

func TestCHighlighterColorsCConstructsWithGoPalette(t *testing.T) {
	line := []rune(`int main(void) { const char *name = "world"; return helper(name); }`)
	checks := []struct {
		text  string
		color string
	}{
		{"int", goTypeColor},
		{"main", goFunctionColor},
		{"void", goTypeColor},
		{"const", goKeywordColor},
		{"char", goTypeColor},
		{"name", goVariableColor},
		{`"world"`, goStringColor},
		{"return", goKeywordColor},
		{"helper", goFunctionColor},
	}

	assertCColor := func(text, color string) {
		t.Helper()
		start := strings.Index(string(line), text)
		for _, highlight := range cHighlighter(line) {
			if highlight.Start == start && highlight.End == start+len([]rune(text)) &&
				string(highlight.Foreground) == color {
				return
			}
		}
		t.Errorf("token %q was not highlighted with %s", text, color)
	}

	for _, check := range checks {
		t.Run(check.text, func(t *testing.T) {
			assertCColor(check.text, check.color)
		})
	}
}

func TestCHighlighterColorsStructureAndConstants(t *testing.T) {
	line := []rune("struct Point { int x; } MAX_SIZE")
	expected := map[string]string{
		"struct":   goKeywordColor,
		"Point":    goTypeColor,
		"int":      goTypeColor,
		"x":        goStructureColor,
		"MAX_SIZE": goConstantColor,
	}
	highlights := cHighlighter(line)
	for text, color := range expected {
		start := strings.Index(string(line), text)
		if text == "int" {
			start = strings.Index(string(line), " int x") + 1
		}
		found := false
		for _, highlight := range highlights {
			if highlight.Start == start && highlight.End == start+len([]rune(text)) &&
				string(highlight.Foreground) == color {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("token %q was not highlighted with %s", text, color)
		}
	}
}

func TestCHighlighterColorsCommentsAndPreprocessor(t *testing.T) {
	line := []rune(`#include "header.h" // comment`)
	highlights := cHighlighter(line)
	expected := []struct {
		start, end int
		color      string
	}{
		{0, len("#include"), goKeywordColor},
		{9, 19, goStringColor},
		{20, len(line), goCommentColor},
	}
	for _, want := range expected {
		found := false
		for _, highlight := range highlights {
			if highlight.Start == want.start && highlight.End == want.end &&
				string(highlight.Foreground) == want.color {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected highlight [%d:%d] with %s, got %#v",
				want.start, want.end, want.color, highlights)
		}
	}
}

func TestSyntaxHighlighterAndLanguageForCFiles(t *testing.T) {
	for _, filename := range []string{"main.c", "header.h", "HEADER.H"} {
		if syntaxHighlighter(filename) == nil {
			t.Errorf("syntaxHighlighter(%q) = nil", filename)
		}
		if got := sourceLanguage(filename); got != "C" && got != "C HEADER" {
			t.Errorf("sourceLanguage(%q) = %q", filename, got)
		}
	}
	if syntaxHighlighter("readme.txt") != nil {
		t.Error("non-source file unexpectedly has a syntax highlighter")
	}
}
