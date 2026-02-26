package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// RenderPreview returns a styled table string showing the first maxRows of converted data.
func RenderPreview(headers []string, dataRows [][]string, maxRows int) string {
	if maxRows > len(dataRows) {
		maxRows = len(dataRows)
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	cellStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	t := table.New().
		Headers(headers...).
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("238"))).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			return cellStyle
		})

	for _, row := range dataRows[:maxRows] {
		t.Row(row...)
	}

	return fmt.Sprintf("\n%s\n", t.String())
}
