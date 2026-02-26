package main

import (
	"strings"
)

// ConvertNumber converts a single numeric string from source to target format.
// Non-numeric or empty values are returned unchanged.
func ConvertNumber(value string, source, target FormatConfig) string {
	if value == "" {
		return value
	}

	if source.DecimalSeparator == target.DecimalSeparator {
		return value
	}

	// Determine the thousands separator for each format.
	// Convention: if decimal is '.', thousands is ',', and vice versa.
	sourceThousands := thousandsSep(source.DecimalSeparator)
	targetDecimal := string(target.DecimalSeparator)

	// Step 1: Strip source thousands separators.
	result := strings.ReplaceAll(value, string(sourceThousands), "")

	// Step 2: Replace source decimal separator with target.
	result = strings.ReplaceAll(result, string(source.DecimalSeparator), targetDecimal)

	return result
}

// thousandsSep returns the conventional thousands separator for a given decimal separator.
func thousandsSep(decimal rune) rune {
	if decimal == '.' {
		return ','
	}
	return '.'
}

// ConvertRecords applies decimal separator conversion to the specified columns.
// The first row (header) is never converted. Returns a new slice.
func ConvertRecords(records [][]string, spec ConversionSpec) [][]string {
	convertSet := make(map[int]bool, len(spec.ColumnsToConvert))
	for _, col := range spec.ColumnsToConvert {
		convertSet[col] = true
	}

	result := make([][]string, len(records))

	// Copy header as-is.
	if len(records) > 0 {
		result[0] = make([]string, len(records[0]))
		copy(result[0], records[0])
	}

	// Convert data rows.
	for i := 1; i < len(records); i++ {
		row := make([]string, len(records[i]))
		for j, cell := range records[i] {
			if convertSet[j] {
				row[j] = ConvertNumber(cell, spec.Source, spec.Target)
			} else {
				row[j] = cell
			}
		}
		result[i] = row
	}

	return result
}
