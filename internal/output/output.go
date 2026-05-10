// Package output provides functions for outputting the result.
package output

import (
	"fmt"
	"os"
)

// WriteOutput writes the result to stdout or a file.
func WriteOutput(content string, outputPath string) error {
	if outputPath == "" {
		// Output to stdout
		fmt.Print(content)
		return nil
	}

	// Write to file
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		return fmt.Errorf("failed to write to output file: %w", err)
	}

	return nil
}
