package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTempCSV(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.csv")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDetectDelimiter_Comma(t *testing.T) {
	lines := []string{
		"Name,Price,Qty",
		"Widget,12.50,100",
		"Gadget,8.99,50",
	}
	got := detectDelimiter(lines)
	if got != ',' {
		t.Errorf("expected comma, got %q", string(got))
	}
}

func TestDetectDelimiter_Semicolon(t *testing.T) {
	lines := []string{
		"Name;Price;Qty",
		"Widget;12,50;100",
		"Gadget;8,99;50",
	}
	got := detectDelimiter(lines)
	if got != ';' {
		t.Errorf("expected semicolon, got %q", string(got))
	}
}

func TestDetectFormat_EN(t *testing.T) {
	path := writeTempCSV(t, "Name,Price,Qty\nWidget,12.50,100\nGadget,8.99,50\n")

	result, err := DetectFormat(path)
	if err != nil {
		t.Fatal(err)
	}

	if result.Format.Delimiter != ',' {
		t.Errorf("delimiter: got %q, want ','", string(result.Format.Delimiter))
	}
	if result.Format.DecimalSeparator != '.' {
		t.Errorf("decimal: got %q, want '.'", string(result.Format.DecimalSeparator))
	}
	if len(result.Headers) != 3 {
		t.Errorf("headers: got %d, want 3", len(result.Headers))
	}
	if result.TotalRows != 3 {
		t.Errorf("total rows: got %d, want 3", result.TotalRows)
	}
}

func TestDetectFormat_DE(t *testing.T) {
	path := writeTempCSV(t, "Name;Preis;Menge\nWidget;12,50;100\nGadget;8,99;50\n")

	result, err := DetectFormat(path)
	if err != nil {
		t.Fatal(err)
	}

	if result.Format.Delimiter != ';' {
		t.Errorf("delimiter: got %q, want ';'", string(result.Format.Delimiter))
	}
	if result.Format.DecimalSeparator != ',' {
		t.Errorf("decimal: got %q, want ','", string(result.Format.DecimalSeparator))
	}
}

func TestClassifyColumns_NumericDetection(t *testing.T) {
	records := [][]string{
		{"Name", "Price", "Qty", "Code"},
		{"A", "12.50", "100", "ABC"},
		{"B", "8.99", "50", "DEF"},
		{"C", "45.00", "75", "GHI"},
	}

	numCols, decSep := classifyColumns(records, ',')

	if decSep != '.' {
		t.Errorf("decimal: got %q, want '.'", string(decSep))
	}

	// Price (1) has decimals — should be included.
	// Qty (2) is integers only — should be excluded (nothing to convert).
	// Code (3) is not numeric — should be excluded.
	hasCol := func(cols []int, col int) bool {
		for _, c := range cols {
			if c == col {
				return true
			}
		}
		return false
	}

	if !hasCol(numCols, 1) {
		t.Errorf("column 1 (Price) should be included, got: %v", numCols)
	}
	if hasCol(numCols, 2) {
		t.Errorf("column 2 (Qty) should NOT be included (integers only), got: %v", numCols)
	}
	if hasCol(numCols, 3) {
		t.Errorf("column 3 (Code) should NOT be included, got: %v", numCols)
	}
}
