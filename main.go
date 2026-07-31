package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:      "csvfmt",
		Usage:     "convert CSV locale format",
		UsageText: "csvfmt -i FILE [options]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "i",
				Aliases:  []string{"input"},
				Usage:    "input CSV file",
				Required: true,
			},
			&cli.StringFlag{
				Name:    "o",
				Aliases: []string{"output"},
				Usage:   "output file (default: INPUT with .fmt.csv suffix)",
			},
			&cli.StringFlag{
				Name:  "src-delim",
				Usage: "source delimiter: comma, semicolon, tab (default: auto)",
			},
			&cli.StringFlag{
				Name:  "src-decimal",
				Usage: "source decimal separator: dot, comma (default: auto)",
			},
			&cli.StringFlag{
				Name:  "dst-delim",
				Usage: "target delimiter: comma, semicolon, tab (default: opposite of source)",
			},
			&cli.StringFlag{
				Name:  "dst-decimal",
				Usage: "target decimal separator: dot, comma (default: opposite of source)",
			},
			&cli.StringFlag{
				Name:  "decimal-columns",
				Usage: "comma-separated column names to convert decimal separators (default: auto-detected)",
			},
		},
		Action: run,
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(c *cli.Context) error {
	inputPath := c.String("i")

	detected, err := DetectFormat(inputPath)
	if err != nil {
		return fmt.Errorf("detecting format: %w", err)
	}

	srcDelim := detected.Format.Delimiter
	if s := c.String("src-delim"); s != "" {
		if srcDelim, err = parseDelim(s); err != nil {
			return err
		}
	}

	srcDecimal := detected.Format.DecimalSeparator
	if s := c.String("src-decimal"); s != "" {
		if srcDecimal, err = parseDecimal(s); err != nil {
			return err
		}
	}

	dstDelim := oppositeDelimRune(srcDelim)
	if s := c.String("dst-delim"); s != "" {
		if dstDelim, err = parseDelim(s); err != nil {
			return err
		}
	}

	dstDecimal := oppositeDecimalRune(srcDecimal)
	if s := c.String("dst-decimal"); s != "" {
		if dstDecimal, err = parseDecimal(s); err != nil {
			return err
		}
	}

	// Re-read if source delimiter was overridden (also updates headers).
	records := detected.Records
	headers := detected.Headers
	if srcDelim != detected.Format.Delimiter {
		if records, err = ReadCSV(inputPath, srcDelim); err != nil {
			return fmt.Errorf("re-reading file: %w", err)
		}
		if len(records) > 0 {
			headers = records[0]
		}
	}

	columnsToConvert := detected.DecimalColumns
	if s := c.String("decimal-columns"); s != "" {
		names := strings.Split(s, ",")
		if columnsToConvert, err = columnsFromNames(names, headers); err != nil {
			return err
		}
	}

	converted := ConvertRecords(records, ConversionSpec{
		Source:           FormatConfig{Delimiter: srcDelim, DecimalSeparator: srcDecimal},
		Target:           FormatConfig{Delimiter: dstDelim, DecimalSeparator: dstDecimal},
		ColumnsToConvert: columnsToConvert,
	})

	outputPath := c.String("o")
	if outputPath == "" {
		outputPath = defaultOutput(inputPath)
	}

	if err := WriteCSV(outputPath, dstDelim, converted); err != nil {
		return err
	}

	dataRows := 0
	if len(converted) > 1 {
		dataRows = len(converted) - 1
	}
	convertedColNames := make([]string, 0, len(columnsToConvert))
	for _, idx := range columnsToConvert {
		if idx < len(headers) {
			convertedColNames = append(convertedColNames, headers[idx])
		}
	}

	fmt.Printf("input:    %s\n", inputPath)
	fmt.Printf("output:   %s\n", outputPath)
	fmt.Printf("rows:     %d\n", dataRows)
	fmt.Printf("src:      delim=%s  decimal=%s\n", runeLabel(srcDelim), runeLabel(srcDecimal))
	fmt.Printf("dst:      delim=%s  decimal=%s\n", runeLabel(dstDelim), runeLabel(dstDecimal))
	if len(convertedColNames) > 0 {
		fmt.Printf("columns:  %s\n", strings.Join(convertedColNames, ", "))
	} else {
		fmt.Printf("columns:  (none converted)\n")
	}
	return nil
}

func runeLabel(r rune) string {
	switch r {
	case ',':
		return "comma"
	case ';':
		return "semicolon"
	case '\t':
		return "tab"
	case '.':
		return "dot"
	}
	return string(r)
}

func parseDelim(s string) (rune, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case ",", "comma":
		return ',', nil
	case ";", "semicolon":
		return ';', nil
	case `\t`, "tab", "\t":
		return '\t', nil
	}
	return 0, fmt.Errorf("unrecognised delimiter %q: use comma, semicolon, or tab", s)
}

func parseDecimal(s string) (rune, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case ".", "dot":
		return '.', nil
	case ",", "comma":
		return ',', nil
	}
	return 0, fmt.Errorf("unrecognised decimal separator %q: use dot or comma", s)
}

func oppositeDelimRune(r rune) rune {
	if r == ',' {
		return ';'
	}
	return ','
}

func oppositeDecimalRune(r rune) rune {
	if r == '.' {
		return ','
	}
	return '.'
}

func defaultOutput(input string) string {
	ext := filepath.Ext(input)
	return strings.TrimSuffix(input, ext) + ".fmt.csv"
}

func columnsFromNames(names []string, headers []string) ([]int, error) {
	index := make(map[string]int, len(headers))
	for i, h := range headers {
		index[strings.TrimSpace(h)] = i
	}
	result := make([]int, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		i, ok := index[name]
		if !ok {
			return nil, fmt.Errorf("column %q not found; available: %s", name, strings.Join(headers, ", "))
		}
		result = append(result, i)
	}
	return result, nil
}
