package main

import (
	"reflect"
	"testing"
)

func TestConvertNumber(t *testing.T) {
	en := FormatConfig{DecimalSeparator: '.'}
	de := FormatConfig{DecimalSeparator: ','}

	tests := []struct {
		name   string
		input  string
		source FormatConfig
		target FormatConfig
		want   string
	}{
		{"empty", "", en, de, ""},
		{"same format", "1234.56", en, en, "1234.56"},
		{"EN to DE simple", "1234.56", en, de, "1234,56"},
		{"DE to EN simple", "1234,56", de, en, "1234.56"},
		{"EN to DE with thousands", "1,234.56", en, de, "1234,56"},
		{"DE to EN with thousands", "1.234,56", de, en, "1234.56"},
		{"EN to DE integer", "1234", en, de, "1234"},
		{"negative EN to DE", "-1234.56", en, de, "-1234,56"},
		{"negative DE to EN", "-1.234,56", de, en, "-1234.56"},
		{"EN to DE large", "1,234,567.89", en, de, "1234567,89"},
		{"DE to EN large", "1.234.567,89", de, en, "1234567.89"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ConvertNumber(tt.input, tt.source, tt.target)
			if got != tt.want {
				t.Errorf("ConvertNumber(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestConvertRecords(t *testing.T) {
	records := [][]string{
		{"Name", "Price", "Quantity"},
		{"Widget", "1.234,56", "100"},
		{"Gadget", "789,01", "50"},
	}

	spec := ConversionSpec{
		Source: FormatConfig{Delimiter: ';', DecimalSeparator: ','},
		Target: FormatConfig{Delimiter: ',', DecimalSeparator: '.'},
		ColumnsToConvert: []int{1},
	}

	got := ConvertRecords(records, spec)

	// Header unchanged.
	if !reflect.DeepEqual(got[0], []string{"Name", "Price", "Quantity"}) {
		t.Errorf("header modified: got %v", got[0])
	}

	// Price column converted.
	if got[1][1] != "1234.56" {
		t.Errorf("row 1 price: got %q, want %q", got[1][1], "1234.56")
	}
	if got[2][1] != "789.01" {
		t.Errorf("row 2 price: got %q, want %q", got[2][1], "789.01")
	}

	// Quantity column NOT converted.
	if got[1][2] != "100" {
		t.Errorf("row 1 quantity should be unchanged: got %q", got[1][2])
	}
}
