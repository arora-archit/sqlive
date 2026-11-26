package ui

import (
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

func TestPadOrTruncateUsesTerminalCellWidths(t *testing.T) {
	got := padOrTruncate("東京", 5)
	if width := runewidth.StringWidth(got); width != 5 {
		t.Fatalf("padOrTruncate cell width = %d, want 5 (result %q)", width, got)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("padOrTruncate returned invalid UTF-8: %q", got)
	}
}

func TestTruncateMsgKeepsUnicodeIntact(t *testing.T) {
	got := truncateMsg("東京駅", 3)
	if width := runewidth.StringWidth(got); width > 3 {
		t.Fatalf("truncateMsg cell width = %d, want at most 3", width)
	}
	if !utf8.ValidString(got) {
		t.Fatalf("truncateMsg returned invalid UTF-8: %q", got)
	}
}

func TestViewFitsTerminalWidth(t *testing.T) {
	for _, width := range []int{40, 48, 64, 79, 80, 120} {
		m := NewModel(":memory:", nil)
		m.width = width
		m.height = 24
		m.queryResults = &QueryResults{
			Columns: []string{"id", "name", "東京"},
			Rows:    [][]string{{"1", "Ada", "京都"}, {"2", "Linus", "大阪"}},
		}

		view := m.View()
		if got := lipgloss.Width(view); got != width {
			t.Errorf("rendered view width at terminal width %d = %d", width, got)
		}
		if got := lipgloss.Height(view); got > m.height {
			t.Errorf("rendered view height at terminal width %d = %d, exceeds %d", width, got, m.height)
		}

		m.queryResults = nil
		m.activePane = PaneResult
		emptyView := m.View()
		if got := lipgloss.Width(emptyView); got != width {
			t.Errorf("empty view width at terminal width %d = %d", width, got)
		}
		if got := lipgloss.Height(emptyView); got > m.height {
			t.Errorf("empty view height at terminal width %d = %d, exceeds %d", width, got, m.height)
		}
	}
}

func TestViewWithResultsFitsTerminalHeight(t *testing.T) {
	m := NewModel(":memory:", nil)
	m.width = 80
	m.height = 24
	m.queryResults = &QueryResults{
		Columns: []string{"id", "name"},
		Rows:    [][]string{{"1", "Ada"}, {"2", "Linus"}},
	}

	view := m.View()
	if height := lipgloss.Height(view); height > m.height {
		t.Fatalf("rendered view height = %d, exceeds terminal height %d", height, m.height)
	}
}

func TestSuggestionNavigationMatchesVisibleRows(t *testing.T) {
	m := NewModel(":memory:", nil)
	m.width = 80
	m.height = 24
	innerWidth := m.width/2 - 3
	usedHeight := lipgloss.Height(m.renderHeader(innerWidth)) +
		lipgloss.Height(m.renderInput(innerWidth)) +
		lipgloss.Height(m.renderQueryHelp(innerWidth)) + 3
	want := m.height - usedHeight - 4
	if want < 2 {
		want = 2
	}

	if got := m.getMaxSuggestions(); got != want {
		t.Fatalf("max navigable suggestions = %d, want %d visible rows", got, want)
	}
}
