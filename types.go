package main

// FormatConfig describes a CSV locale format.
type FormatConfig struct {
	Delimiter        rune // field delimiter: ',' or ';' or '\t'
	DecimalSeparator rune // decimal point: '.' or ','
}

// DetectResult holds auto-detection output.
type DetectResult struct {
	Format         FormatConfig
	Headers        []string   // column names from first row
	NumericColumns []int      // indices of columns that look numeric
	Records        [][]string // all records including header
	TotalRows      int        // total rows including header
}

// ConversionSpec is the fully resolved user intent.
type ConversionSpec struct {
	Source           FormatConfig
	Target           FormatConfig
	ColumnsToConvert []int
}
