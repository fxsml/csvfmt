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
	DecimalColumns []int      // indices of columns with actual decimal values to convert
	Records        [][]string // all records including header
	TotalRows      int        // total rows including header
}

// ConversionSpec is the fully resolved user intent.
type ConversionSpec struct {
	Source           FormatConfig
	Target           FormatConfig
	ColumnsToConvert []int
}
