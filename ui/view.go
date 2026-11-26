package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View renders the UI
func (m Model) View() string {
	// Split pane layout: left for query building, right for results
	leftWidth := m.width / 2
	rightWidth := m.width - leftWidth

	// Left pane: Header, Input, Suggestions, SQL Preview, Help
	leftPane := m.renderLeftPane(leftWidth)

	// Right pane: Query Results
	rightPane := m.renderRightPane(rightWidth)

	// Join panes side by side
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
}

func (m Model) suggestionAvailableHeight(innerWidth int) int {
	return m.height - lipgloss.Height(m.renderHeader(innerWidth)) -
		lipgloss.Height(m.renderInput(innerWidth)) -
		lipgloss.Height(m.renderQueryHelp(innerWidth)) - 3
}

func (m Model) getMaxSuggestions() int {
	innerWidth := m.width/2 - 3
	maxDisplay := m.suggestionAvailableHeight(innerWidth) - 4
	if maxDisplay < 2 {
		return 2
	}
	if maxDisplay > 10 {
		return 10
	}
	return maxDisplay
}

func (m Model) getMaxResultRows() int {
	innerWidth := (m.width - m.width/2) - 3
	availHeight := m.height - lipgloss.Height(m.renderSQLPreview(innerWidth)) -
		lipgloss.Height(m.renderResultHelp(innerWidth)) - 2
	maxRows := availHeight - 10
	if maxRows < 1 {
		return 1
	}
	return maxRows
}

func (m Model) resultTableWidth() int {
	return (m.width - m.width/2) - 7
}

// renderLeftPane renders the left side of the split pane
func (m Model) renderLeftPane(width int) string {
	// Account for pane border (1) + padding left/right (2) = 3 chars overhead
	innerWidth := width - 3

	header := m.renderHeader(innerWidth)
	input := m.renderInput(innerWidth)
	help := m.renderQueryHelp(innerWidth)

	// Reserve space for header, input, help, and 3 newline separators
	availSugH := m.suggestionAvailableHeight(innerWidth)
	if availSugH < 3 {
		availSugH = 3
	}
	suggestions := m.renderSuggestions(innerWidth, availSugH)

	var b strings.Builder
	b.WriteString(header)
	b.WriteString("\n")
	b.WriteString(input)
	b.WriteString("\n")
	b.WriteString(suggestions)
	b.WriteString("\n")
	b.WriteString(help)

	content := b.String()

	// Highlight active pane
	borderColor := "#414868"
	if m.activePane == PaneQuery {
		borderColor = "#7aa2f7"
	}

	paneStyle := lipgloss.NewStyle().
		Width(width-1).
		Height(m.height).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color(borderColor)).
		BorderRight(true).
		Padding(0, 1)

	return paneStyle.Render(content)
}

// renderRightPane renders the right side of the split pane
func (m Model) renderRightPane(width int) string {
	// Highlight active pane
	borderColor := "#414868"
	if m.activePane == PaneResult {
		borderColor = "#7aa2f7"
	}

	// Account for pane border (1) + padding left/right (2) = 3 chars overhead
	innerWidth := width - 3

	paneStyle := lipgloss.NewStyle().
		Width(width-1).
		Height(m.height).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color(borderColor)).
		BorderLeft(true).
		Padding(0, 1)

	// Measure fixed components first, give the remainder to the results box.
	sqlPreview := m.renderSQLPreview(innerWidth)
	resultHelp := m.renderResultHelp(innerWidth)
	sqlH := lipgloss.Height(sqlPreview)
	helpH := lipgloss.Height(resultHelp)
	// 2 newline separators between the three sections
	availH := m.height - sqlH - helpH - 2
	if availH < 4 {
		availH = 4
	}
	results := m.renderResults(innerWidth, availH)

	var content strings.Builder
	content.WriteString(sqlPreview)
	content.WriteString("\n")
	content.WriteString(results)
	content.WriteString("\n")
	content.WriteString(resultHelp)

	return paneStyle.Render(content.String())
}
