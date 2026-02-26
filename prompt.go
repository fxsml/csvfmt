package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
)

// delimiterOptions returns huh options for delimiter selection.
func delimiterOptions() []huh.Option[string] {
	return []huh.Option[string]{
		huh.NewOption("Comma (,)", ","),
		huh.NewOption("Semicolon (;)", ";"),
		huh.NewOption("Tab (\\t)", "\t"),
	}
}

// decimalOptions returns huh options for decimal separator selection.
func decimalOptions() []huh.Option[string] {
	return []huh.Option[string]{
		huh.NewOption("Dot (.)", "."),
		huh.NewOption("Comma (,)", ","),
	}
}

func runeToString(r rune) string { return string(r) }

func stringToRune(s string) rune {
	for _, r := range s {
		return r
	}
	return ','
}

func oppositeDelimiter(r rune) string {
	if r == ',' {
		return ";"
	}
	return ","
}

func oppositeDecimal(r rune) string {
	if r == '.' {
		return ","
	}
	return "."
}

// delimiterLabel returns a human-readable label for a rune.
func delimiterLabel(r rune) string {
	switch r {
	case ',':
		return "Comma (,)"
	case ';':
		return "Semicolon (;)"
	case '\t':
		return "Tab (\\t)"
	case '.':
		return "Dot (.)"
	default:
		return string(r)
	}
}

// labelOrEmpty returns the label for a bound string value, or a placeholder.
func labelOrEmpty(val string) string {
	if val == "" {
		return "—"
	}
	return delimiterLabel(stringToRune(val))
}

// columnSummary returns a short summary of selected column indices.
func columnSummary(selected []int, headers []string) string {
	if len(selected) == 0 {
		return "—"
	}
	names := make([]string, len(selected))
	for i, idx := range selected {
		if idx < len(headers) {
			names[i] = headers[idx]
		}
	}
	return strings.Join(names, ", ")
}

// RunInteractivePrompt runs the interactive form and returns the user's conversion choices.
func RunInteractivePrompt(detected *DetectResult) (*ConversionSpec, error) {
	dataRows := 0
	if detected.TotalRows > 0 {
		dataRows = detected.TotalRows - 1
	}

	// Bound variables with pre-selected defaults.
	sourceDelimiter := runeToString(detected.Format.Delimiter)
	sourceDecimal := runeToString(detected.Format.DecimalSeparator)
	targetDelimiter := oppositeDelimiter(detected.Format.Delimiter)
	targetDecimal := oppositeDecimal(detected.Format.DecimalSeparator)

	selectedColumns := make([]int, len(detected.NumericColumns))
	copy(selectedColumns, detected.NumericColumns)

	// Column options for multi-select.
	colOptions := make([]huh.Option[int], len(detected.Headers))
	for i, header := range detected.Headers {
		colOptions[i] = huh.NewOption(fmt.Sprintf("[%d] %s", i+1, header), i)
	}

	// summaryHeader builds the running summary from current bound values.
	// step indicates how many fields have been confirmed (0-5).
	summaryHeader := func(step int) string {
		fileInfo := fmt.Sprintf("File: %d rows, %d columns", dataRows, len(detected.Headers))

		lines := []struct {
			label string
			value string
		}{
			{"Source delimiter", labelOrEmpty(sourceDelimiter)},
			{"Source decimal", labelOrEmpty(sourceDecimal)},
			{"Target delimiter", labelOrEmpty(targetDelimiter)},
			{"Target decimal", labelOrEmpty(targetDecimal)},
			{"Numeric columns", columnSummary(selectedColumns, detected.Headers)},
		}

		var b strings.Builder
		b.WriteString(fileInfo)
		b.WriteString("\n")
		for i, l := range lines {
			val := "—"
			if i < step {
				val = l.value
			}
			b.WriteString(fmt.Sprintf("\n%-20s %s", l.label+":", val))
		}
		return b.String()
	}

	// Each group has: a Note header (dynamic summary) + one selection field.

	g1 := huh.NewGroup(
		huh.NewNote().
			Title("csv-converter").
			Description(summaryHeader(0)),
		huh.NewSelect[string]().
			Title("Source delimiter").
			Options(delimiterOptions()...).
			Value(&sourceDelimiter),
	)

	g2 := huh.NewGroup(
		huh.NewNote().
			Title("csv-converter").
			DescriptionFunc(func() string { return summaryHeader(1) }, &sourceDelimiter),
		huh.NewSelect[string]().
			Title("Source decimal separator").
			Options(decimalOptions()...).
			Value(&sourceDecimal),
	)

	g3 := huh.NewGroup(
		huh.NewNote().
			Title("csv-converter").
			DescriptionFunc(func() string { return summaryHeader(2) }, &sourceDecimal),
		huh.NewSelect[string]().
			Title("Target delimiter").
			Options(delimiterOptions()...).
			Value(&targetDelimiter),
	)

	g4 := huh.NewGroup(
		huh.NewNote().
			Title("csv-converter").
			DescriptionFunc(func() string { return summaryHeader(3) }, &targetDelimiter),
		huh.NewSelect[string]().
			Title("Target decimal separator").
			Options(decimalOptions()...).
			Value(&targetDecimal),
	)

	g5 := huh.NewGroup(
		huh.NewNote().
			Title("csv-converter").
			DescriptionFunc(func() string { return summaryHeader(4) }, &targetDecimal),
		huh.NewMultiSelect[int]().
			Title("Columns to convert (decimal separator)").
			Description("Pre-selected columns appear to contain numbers.").
			Options(colOptions...).
			Value(&selectedColumns).
			Height(min(len(detected.Headers)+4, 15)),
	)

	confirm := true
	g6 := huh.NewGroup(
		huh.NewNote().
			Title("csv-converter").
			DescriptionFunc(func() string { return summaryHeader(5) }, &selectedColumns),
		huh.NewConfirm().
			Title("Convert?").
			Affirmative("Yes").
			Negative("No").
			Value(&confirm),
	)

	keymap := huh.NewDefaultKeyMap()
	keymap.Select.Prev.SetKeys("shift+tab", "esc")
	keymap.MultiSelect.Prev.SetKeys("shift+tab", "esc")
	keymap.Confirm.Prev.SetKeys("shift+tab", "esc")
	keymap.Note.Prev.SetKeys("shift+tab", "esc")

	form := huh.NewForm(g1, g2, g3, g4, g5, g6).WithKeyMap(keymap)
	if err := form.Run(); err != nil {
		return nil, fmt.Errorf("interactive prompt: %w", err)
	}

	if !confirm {
		return nil, fmt.Errorf("cancelled by user")
	}

	return &ConversionSpec{
		Source: FormatConfig{
			Delimiter:        stringToRune(sourceDelimiter),
			DecimalSeparator: stringToRune(sourceDecimal),
		},
		Target: FormatConfig{
			Delimiter:        stringToRune(targetDelimiter),
			DecimalSeparator: stringToRune(targetDecimal),
		},
		ColumnsToConvert: selectedColumns,
	}, nil
}
