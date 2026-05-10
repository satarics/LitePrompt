// Package config provides functions for loading configuration files.
package config

import (
	"bufio"
	"os"
	"strings"
)

// LoadConfig reads a configuration file and returns a list of module paths.
// Lines starting with # are treated as comments and empty lines are ignored.
func LoadConfig(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var paths []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		paths = append(paths, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return paths, nil
}
