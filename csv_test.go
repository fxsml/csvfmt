package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadWriteCSV_Roundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.csv")

	original := [][]string{
		{"Name", "Price", "Qty"},
		{"Widget", "12.50", "100"},
		{"Gadget", "8.99", "50"},
	}

	if err := WriteCSV(path, ',', original); err != nil {
		t.Fatalf("WriteCSV: %v", err)
	}

	got, err := ReadCSV(path, ',')
	if err != nil {
		t.Fatalf("ReadCSV: %v", err)
	}

	if !reflect.DeepEqual(got, original) {
		t.Errorf("roundtrip mismatch:\ngot:  %v\nwant: %v", got, original)
	}
}

func TestReadCSV_Semicolon(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.csv")

	content := "Name;Price;Qty\nWidget;12,50;100\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	records, err := ReadCSV(path, ';')
	if err != nil {
		t.Fatalf("ReadCSV: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(records))
	}
	if records[1][1] != "12,50" {
		t.Errorf("price: got %q, want %q", records[1][1], "12,50")
	}
}

func TestWriteCSV_Semicolon(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.csv")

	records := [][]string{
		{"Name", "Price"},
		{"Widget", "12,50"},
	}

	if err := WriteCSV(path, ';', records); err != nil {
		t.Fatalf("WriteCSV: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	expected := "Name;Price\nWidget;12,50\n"
	if string(data) != expected {
		t.Errorf("file content:\ngot:  %q\nwant: %q", string(data), expected)
	}
}
