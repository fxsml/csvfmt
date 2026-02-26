package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: csv-converter <input.csv> <output.csv>\n")
		os.Exit(1)
	}
	inputPath := os.Args[1]
	outputPath := os.Args[2]

	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: file not found: %s\n", inputPath)
		os.Exit(1)
	}

	// Detect format.
	detected, err := DetectFormat(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error detecting format: %v\n", err)
		os.Exit(1)
	}

	// Interactive prompts.
	spec, err := RunInteractivePrompt(detected)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Re-read if user changed the source delimiter.
	records := detected.Records
	if spec.Source.Delimiter != detected.Format.Delimiter {
		records, err = ReadCSV(inputPath, spec.Source.Delimiter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error re-reading file: %v\n", err)
			os.Exit(1)
		}
	}

	// Convert.
	converted := ConvertRecords(records, *spec)

	// Preview.
	if len(converted) > 1 {
		headers := converted[0]
		dataRows := converted[1:]
		previewCount := min(5, len(dataRows))
		fmt.Print(RenderPreview(headers, dataRows[:previewCount], previewCount))
		fmt.Printf("Converted %d data rows.\n", len(dataRows))
	}

	// Write output.
	if err := WriteCSV(outputPath, spec.Target.Delimiter, converted); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Written to %s\n", outputPath)
}
