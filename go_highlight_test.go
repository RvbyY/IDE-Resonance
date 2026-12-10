package main

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestRenderCanvasPreservesTerminalBackground(t *testing.T) {
	styledText := lipgloss.NewStyle().Foreground(lipgloss.Color(goKeywordColor)).Render("editor")
	rendered := renderCanvas(styledText, 20, 4)
	if got := lipgloss.Width(rendered); got != 20 {
		t.Errorf("canvas width = %d, want 20", got)
	}
	if got := lipgloss.Height(rendered); got != 4 {
		t.Errorf("canvas height = %d, want 4", got)
	}
	firstRow := strings.Split(rendered, "\n")[0]
	wantRow := styledText + strings.Repeat(" ", 14)
	if firstRow != wantRow {
		t.Error("canvas changed the terminal background after styled content")
	}
	if got, want := strings.Split(rendered, "\n")[3], strings.Repeat(" ", 20); got != want {
		t.Error("canvas changed the terminal background on empty rows")
	}
}

func TestGoHighlighterColorsRequestedTokenKinds(t *testing.T) {
	line := []rune("func main() { var count int; if count > 0 { return } }")
	checks := []struct {
		text  string
		color string
	}{
		{"func", goKeywordColor},
		{"main", goFunctionColor},
		{"var", goKeywordColor},
		{"int", goTypeColor},
		{"if", goKeywordColor},
		{"return", goKeywordColor},
	}

	highlights := goHighlighter(line)
	for _, check := range checks {
		t.Run(check.text, func(t *testing.T) {
			start := strings.Index(string(line), check.text)
			found := false
			for _, highlight := range highlights {
				if highlight.Start == start && highlight.End == start+len([]rune(check.text)) {
					found = string(highlight.Foreground) == check.color
					break
				}
			}
			if !found {
				t.Fatalf("token %q was not highlighted with %s", check.text, check.color)
			}
		})
	}
}

func TestGoHighlighterColorsStructElements(t *testing.T) {
	line := []rune("type Person struct { Name string }")
	highlights := goHighlighter(line)
	expected := map[string]string{
		"Person": goTypeColor,
		"Name":   goStructureColor,
		"string": goTypeColor,
	}
	for text, color := range expected {
		start := strings.Index(string(line), text)
		found := false
		for _, highlight := range highlights {
			if highlight.Start == start && highlight.End == start+len([]rune(text)) &&
				string(highlight.Foreground) == color {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("structure element %q was not highlighted with %s", text, color)
		}
	}
}
