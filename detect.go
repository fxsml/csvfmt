package main

import (
	"bufio"
	"math"
	"os"
	"regexp"
	"strings"
)

var (
	// EN number: optional minus, digits with optional comma thousands, optional dot decimals.
	reENNumber = regexp.MustCompile(`^-?(\d{1,3}(,\d{3})*|\d+)(\.\d+)?$`)
	// DE number: optional minus, digits with optional dot thousands, optional comma decimals.
	reDENumber = regexp.MustCompile(`^-?(\d{1,3}(\.\d{3})*|\d+)(,\d+)?$`)
)

// candidateDelimiters are the delimiters we test for.
var candidateDelimiters = []rune{',', ';', '\t'}

// DetectFormat analyzes a CSV file and returns detection results.
func DetectFormat(path string) (*DetectResult, error) {
	rawLines, err := readRawLines(path, 20)
	if err != nil {
		return nil, err
	}

	delimiter := detectDelimiter(rawLines)

	records, err := ReadCSV(path, delimiter)
	if err != nil {
		return nil, err
	}

	var headers []string
	if len(records) > 0 {
		headers = records[0]
	}

	numericCols, decimalSep := classifyColumns(records, delimiter)

	return &DetectResult{
		Format: FormatConfig{
			Delimiter:        delimiter,
			DecimalSeparator: decimalSep,
		},
		Headers:        headers,
		DecimalColumns: numericCols,
		Records:        records,
		TotalRows:      len(records),
	}, nil
}

// readRawLines reads the first n lines of a file as raw text.
func readRawLines(path string, n int) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() && len(lines) < n {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

// detectDelimiter scores candidate delimiters by consistency across lines.
// The delimiter with the lowest variance in per-line count (and count > 0) wins.
func detectDelimiter(lines []string) rune {
	if len(lines) == 0 {
		return ','
	}

	bestDelim := ','
	bestScore := math.MaxFloat64

	for _, delim := range candidateDelimiters {
		counts := make([]float64, 0, len(lines))
		for _, line := range lines {
			c := float64(strings.Count(line, string(delim)))
			counts = append(counts, c)
		}

		mean := avg(counts)
		if mean == 0 {
			continue // delimiter never appears
		}

		variance := varianceOf(counts, mean)
		// Score: lower variance + higher mean count is better.
		// We invert mean so that higher counts produce lower scores.
		score := variance / mean
		if score < bestScore {
			bestScore = score
			bestDelim = delim
		}
	}

	return bestDelim
}

// classifyColumns determines which columns are numeric and which decimal separator is used.
func classifyColumns(records [][]string, delimiter rune) (numericCols []int, decimalSep rune) {
	if len(records) < 2 {
		// Default based on delimiter.
		if delimiter == ';' {
			return nil, ','
		}
		return nil, '.'
	}

	numCols := len(records[0])
	dataRows := records[1:]

	var totalEN, totalDE int

	for col := 0; col < numCols; col++ {
		var nonEmpty, enMatches, deMatches int

		for _, row := range dataRows {
			if col >= len(row) {
				continue
			}
			cell := strings.TrimSpace(row[col])
			if cell == "" {
				continue
			}
			nonEmpty++
			if reENNumber.MatchString(cell) {
				enMatches++
			}
			if reDENumber.MatchString(cell) {
				deMatches++
			}
		}

		if nonEmpty == 0 {
			continue
		}

		// A column is numeric if >80% of non-empty values match either pattern.
		enRatio := float64(enMatches) / float64(nonEmpty)
		deRatio := float64(deMatches) / float64(nonEmpty)

		if enRatio > 0.8 || deRatio > 0.8 {
			numericCols = append(numericCols, col)
			totalEN += enMatches
			totalDE += deMatches
		}
	}

	// Determine decimal separator from which pattern dominates.
	// Cross-validate with delimiter as a strong prior.
	if delimiter == ';' {
		decimalSep = ','
	} else if delimiter == ',' {
		decimalSep = '.'
	} else {
		// Tab-delimited: rely on pattern matching.
		if totalDE > totalEN {
			decimalSep = ','
		} else {
			decimalSep = '.'
		}
	}

	// Keep only columns that actually contain the decimal separator.
	// Pure integer columns have nothing to convert.
	filtered := make([]int, 0, len(numericCols))
	for _, col := range numericCols {
		for _, row := range dataRows {
			if col < len(row) && strings.ContainsRune(strings.TrimSpace(row[col]), decimalSep) {
				filtered = append(filtered, col)
				break
			}
		}
	}

	return filtered, decimalSep
}

func avg(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func varianceOf(values []float64, mean float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		d := v - mean
		sum += d * d
	}
	return sum / float64(len(values))
}
