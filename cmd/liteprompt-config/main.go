// Package main provides the CLI entry point for liteprompt-config.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"liteprompt-config/internal/builder"
	"liteprompt-config/internal/config"
	"liteprompt-config/internal/module"
	sortpkg "liteprompt-config/internal/sort"
	"liteprompt-config/internal/output"
)

const version = "1.0.0"

func main() {
	// Define flags
	var (
		outputPath string
		verbose    bool
		strict     bool
		showVersion bool
		showHelp   bool
	)

	flag.StringVar(&outputPath, "output", "", "Path to write result (default: stdout)")
	flag.StringVar(&outputPath, "o", "", "Path to write result (default: stdout)")
	flag.BoolVar(&verbose, "verbose", false, "Print debug information to stderr")
	flag.BoolVar(&verbose, "v", false, "Print debug information to stderr")
	flag.BoolVar(&strict, "strict", false, "Stop on first validation error")
	flag.BoolVar(&showVersion, "version", false, "Print version and exit")
	flag.BoolVar(&showHelp, "help", false, "Print help and exit")
	flag.BoolVar(&showHelp, "h", false, "Print help and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: liteprompt-config [FLAGS] <config-file> <template-file> [user-query]\n\n")
		fmt.Fprintf(os.Stderr, "Arguments:\n")
		fmt.Fprintf(os.Stderr, "  config-file    Path to configuration file with module list\n")
		fmt.Fprintf(os.Stderr, "  template-file  Path to meta-prompt template file\n")
		fmt.Fprintf(os.Stderr, "  user-query     User query text (if not provided, read from stdin)\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if showVersion {
		fmt.Printf("liteprompt-config version %s\n", version)
		os.Exit(0)
	}

	if showHelp {
		flag.Usage()
		os.Exit(0)
	}

	args := flag.Args()
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: config-file and template-file are required\n")
		flag.Usage()
		os.Exit(1)
	}

	configFile := args[0]
	templateFile := args[1]
	userQuery := ""

	// Get user query from argument or stdin
	if len(args) >= 3 {
		userQuery = strings.Join(args[2:], " ")
	} else {
		// Read from stdin
		scanner := bufio.NewScanner(os.Stdin)
		var lines []string
		for scanner.Scan() {
			lines = append(lines, scanner.Text())
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}
		userQuery = strings.Join(lines, "\n")
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "[DEBUG] Config file: %s\n", configFile)
		fmt.Fprintf(os.Stderr, "[DEBUG] Template file: %s\n", templateFile)
		fmt.Fprintf(os.Stderr, "[DEBUG] User query: %q\n", userQuery)
	}

	// Load configuration (list of module paths)
	modulePaths, err := config.LoadConfig(configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "[DEBUG] Found %d module(s) in config\n", len(modulePaths))
	}

	// Parse modules
	var modules []module.Module
	var parseErrors []error

	for _, path := range modulePaths {
		m, err := module.ParseModule(path)
		if err != nil {
			parseErrors = append(parseErrors, fmt.Errorf("%s: %w", path, err))
			if strict {
				fmt.Fprintf(os.Stderr, "Error parsing module: %v\n", err)
				os.Exit(2)
			}
			if verbose {
				fmt.Fprintf(os.Stderr, "[WARN] Skipping module %s: %v\n", path, err)
			}
			continue
		}
		modules = append(modules, *m)
		if verbose {
			fmt.Fprintf(os.Stderr, "[DEBUG] Parsed module: %s (priority=%d, active=%t)\n", m.ID, m.Priority, m.Active)
		}
	}

	// Check for duplicate IDs
	duplicates := sortpkg.CheckDuplicateIDs(modules)
	if len(duplicates) > 0 {
		for _, dup := range duplicates {
			fmt.Fprintf(os.Stderr, "Warning: duplicate module ID: %s (using first occurrence)\n", dup)
		}
		// Keep only first occurrence of each ID
		seen := make(map[string]bool)
		var uniqueModules []module.Module
		for _, m := range modules {
			if !seen[m.ID] {
				seen[m.ID] = true
				uniqueModules = append(uniqueModules, m)
			}
		}
		modules = uniqueModules
	}

	// Filter and sort modules
	activeModules := sortpkg.FilterAndSort(modules)

	if verbose {
		fmt.Fprintf(os.Stderr, "[DEBUG] %d active module(s) after filtering\n", len(activeModules))
	}

	// Build prompt
	result, err := builder.BuildPrompt(templateFile, activeModules, userQuery)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error building prompt: %v\n", err)
		os.Exit(4)
	}

	// Output result
	err = output.WriteOutput(result, outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
		os.Exit(1)
	}

	// Exit with appropriate code
	if len(parseErrors) > 0 && !strict {
		os.Exit(3)
	}

	os.Exit(0)
}
