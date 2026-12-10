package textarea

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestViewRendersOnlyVisibleRows(t *testing.T) {
	m := New()
	m.ShowLineNumbers = false
	m.SetWidth(40)
	m.SetHeight(5)
	m.SetValue(strings.Repeat("line\n", 1000))
	m.MoveToBegin()

	var rendered []int
	m.SetPromptFunc(0, func(info PromptInfo) string {
		rendered = append(rendered, info.LineNumber)
		return ""
	})
	m.View()

	if len(rendered) != m.Height() {
		t.Fatalf("rendered %d rows, want %d", len(rendered), m.Height())
	}
	for i, line := range rendered {
		if line != i {
			t.Errorf("rendered visual row %d at position %d", line, i)
		}
	}
}

func TestHighlighterRunsOnlyForVisibleLogicalLines(t *testing.T) {
	m := New()
	m.ShowLineNumbers = false
	m.SetWidth(40)
	m.SetHeight(5)
	m.SetValue(strings.Repeat("line\n", 1000))
	m.MoveToBegin()

	highlighted := 0
	m.SetHighlighter(func(line []rune) []Highlight {
		highlighted++
		return nil
	})
	m.View()

	if highlighted != m.Height() {
		t.Fatalf("highlighter processed %d lines, want only %d visible lines", highlighted, m.Height())
	}
}

func TestUpdateRendersOnlyVisibleRows(t *testing.T) {
	m := New()
	m.ShowLineNumbers = false
	m.SetWidth(40)
	m.SetHeight(5)
	m.SetValue(strings.Repeat("line\n", 1000))
	m.MoveToEnd()
	m.Focus()

	var rendered []int
	m.SetPromptFunc(0, func(info PromptInfo) string {
		rendered = append(rendered, info.LineNumber)
		return ""
	})
	m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})

	if len(rendered) != m.Height() {
		t.Fatalf("updated render processed %d rows, want %d", len(rendered), m.Height())
	}
	if got, want := rendered[0], m.ScrollYOffset(); got != want {
		t.Errorf("first rendered row = %d, want scroll offset %d", got, want)
	}
}

func TestViewScrollsToCursorForLongBuffers(t *testing.T) {
	m := New()
	m.ShowLineNumbers = false
	m.SetWidth(40)
	m.SetHeight(5)
	m.SetValue(strings.Repeat("line\n", 1000))
	m.MoveToEnd()

	var rendered []int
	m.SetPromptFunc(0, func(info PromptInfo) string {
		rendered = append(rendered, info.LineNumber)
		return ""
	})
	m.View()

	if got, want := rendered[0], m.ScrollYOffset(); got != want {
		t.Fatalf("first rendered row = %d, want scroll offset %d", got, want)
	}
	if got, want := rendered[len(rendered)-1], m.ScrollYOffset()+m.Height()-1; got != want {
		t.Errorf("last rendered row = %d, want %d", got, want)
	}
}

func TestViewVirtualizesWrappedLines(t *testing.T) {
	m := New()
	m.ShowLineNumbers = false
	m.SetWidth(12)
	m.SetHeight(4)
	m.SetValue(strings.Repeat("12345678901234567890\n", 20))
	m.MoveToEnd()

	var rendered []int
	m.SetPromptFunc(0, func(info PromptInfo) string {
		rendered = append(rendered, info.LineNumber)
		return ""
	})
	m.View()

	if len(rendered) != m.Height() {
		t.Fatalf("rendered %d wrapped rows, want %d", len(rendered), m.Height())
	}
	if got, want := rendered[0], m.ScrollYOffset(); got != want {
		t.Errorf("first rendered wrapped row = %d, want scroll offset %d", got, want)
	}
}

func TestVisualIndexTracksEditsAndWidthChanges(t *testing.T) {
	m := New()
	m.ShowLineNumbers = false
	m.SetWidth(12)
	m.SetHeight(5)
	m.SetValue("123456789012345\nshort\nanother long line")
	assertVisualIndex(t, &m)

	m.Focus()
	m.MoveToBegin()
	m, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	assertVisualIndex(t, &m)

	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assertVisualIndex(t, &m)

	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	assertVisualIndex(t, &m)

	m.SetWidth(5)
	assertVisualIndex(t, &m)

	m.SetValue("replacement\nwith several words that wrap")
	assertVisualIndex(t, &m)
}

func assertVisualIndex(t *testing.T, m *Model) {
	t.Helper()

	total := 0
	for row, line := range m.value {
		wantRows := max(len(m.memoizedWrap(line, m.width)), 1)
		if got := m.lineVisualRows[row]; got != wantRows {
			t.Fatalf("line %d has %d indexed rows, want %d", row, got, wantRows)
		}
		if got := m.prefixVisualRows(row); got != total {
			t.Fatalf("prefix through line %d is %d, want %d", row, got, total)
		}
		for visualRow := total; visualRow < total+wantRows; visualRow++ {
			gotRow, gotStart := m.rowAtVisualLine(visualRow)
			if gotRow != row || gotStart != total {
				t.Fatalf("visual row %d maps to line %d at %d, want line %d at %d", visualRow, gotRow, gotStart, row, total)
			}
		}
		total += wantRows
	}
	if got := m.totalVisualLines(); got != total {
		t.Fatalf("total visual rows = %d, want %d", got, total)
	}
}

func BenchmarkUpdateLargeBuffer(b *testing.B) {
	m := New()
	m.SetWidth(80)
	m.SetHeight(24)
	m.SetValue(strings.Repeat("package main\n", 10000))
	m.MoveToEnd()
	m.Focus()
	msg := tea.KeyPressMsg{Code: 'x', Text: "x"}

	b.ResetTimer()
	for range b.N {
		m, _ = m.Update(msg)
	}
}
