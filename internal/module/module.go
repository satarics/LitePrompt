// Package module provides types and functions for parsing and validating prompt modules.
package module

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// Module represents a prompt module with metadata and content.
type Module struct {
	ID       string `json:"id"`
	Active   bool   `json:"active"`
	Priority int    `json:"priority"`
	Scope    string `json:"scope,omitempty"`
	Content  string `json:"content"`
	Source   string `json:"source"` // file path for debugging
}

// validIDPattern validates module ID: ^[A-Z][A-Z0-9_]{2,63}$
var validIDPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{2,63}$`)

// validScopes contains allowed scope values
var validScopes = map[string]bool{
	"":          true, // empty is allowed (default)
	"task":      true,
	"output":    true,
	"style":     true,
	"constraint": true,
	"tools":     true,
}

// ParseModule reads a module file and returns a Module struct or an error.
// It auto-detects the format: frontmatter, compact, or plain text.
func ParseModule(path string) (*Module, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}

	content := string(data)
	module := &Module{
		Source: path,
		Active: true, // default value
	}

	// Try frontmatter format first
	if strings.HasPrefix(content, "---") {
		err := parseFrontmatter(content, module)
		if err != nil {
			return nil, fmt.Errorf("frontmatter parse error in %s: %w", path, err)
		}
		return module, nil
	}

	// Try compact format
	if strings.HasPrefix(content, "@id:") {
		err := parseCompact(content, module)
		if err != nil {
			return nil, fmt.Errorf("compact parse error in %s: %w", path, err)
		}
		return module, nil
	}

	// Plain text format - generate ID from filename
	module.Content = strings.TrimSpace(content)
	module.ID = generateIDFromPath(path)
	module.Priority = 100 // default priority for plain text
	return module, nil
}

// parseFrontmatter parses YAML-like frontmatter format
func parseFrontmatter(content string, module *Module) error {
	parts := strings.SplitN(content, "---\n", 3)
	if len(parts) < 3 {
		// Try with \r\n
		parts = strings.SplitN(content, "---\r\n", 3)
		if len(parts) < 3 {
			return fmt.Errorf("invalid frontmatter: missing closing ---")
		}
	}

	metaBlock := parts[1]
	module.Content = strings.TrimSpace(parts[2])

	lines := strings.Split(metaBlock, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		kv := strings.SplitN(line, ":", 2)
		if len(kv) != 2 {
			continue
		}

		key := strings.TrimSpace(kv[0])
		value := strings.TrimSpace(kv[1])

		switch key {
		case "id":
			module.ID = value
		case "active":
			active, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("invalid active value: %s", value)
			}
			module.Active = active
		case "priority":
			priority, err := strconv.Atoi(value)
			if err != nil {
				return fmt.Errorf("invalid priority value: %s", value)
			}
			module.Priority = priority
		case "scope":
			module.Scope = value
		}
	}

	return validateModule(module)
}

// parseCompact parses the compact @key:value format
func parseCompact(content string, module *Module) error {
	lines := strings.SplitN(content, "\n", 2)
	if len(lines) < 2 {
		return fmt.Errorf("compact format requires at least one line of content")
	}

	metaLine := lines[0]
	module.Content = strings.TrimSpace(lines[1])

	// Extract @key:value pairs
	re := regexp.MustCompile(`@(\w+):(\S+)`)
	matches := re.FindAllStringSubmatch(metaLine, -1)

	for _, match := range matches {
		key := match[1]
		value := match[2]

		switch key {
		case "id":
			module.ID = value
		case "active":
			active, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("invalid active value: %s", value)
			}
			module.Active = active
		case "priority":
			priority, err := strconv.Atoi(value)
			if err != nil {
				return fmt.Errorf("invalid priority value: %s", value)
			}
			module.Priority = priority
		case "scope":
			module.Scope = value
		}
	}

	return validateModule(module)
}

// generateIDFromPath creates a module ID from the file path
func generateIDFromPath(path string) string {
	// Extract filename without extension
	name := path
	if idx := strings.LastIndex(path, "/"); idx >= 0 {
		name = path[idx+1:]
	}
	if idx := strings.LastIndex(name, "."); idx >= 0 {
		name = name[:idx]
	}
	// Convert to uppercase and sanitize
	id := strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
	if len(id) < 3 {
		id = id + "MOD"
	}
	return id
}

// validateModule validates all required fields and constraints
func validateModule(m *Module) error {
	// Validate ID
	if m.ID == "" {
		return fmt.Errorf("missing required field: id")
	}
	if !validIDPattern.MatchString(m.ID) {
		return fmt.Errorf("invalid id format: %s (must match ^[A-Z][A-Z0-9_]{2,63}$)", m.ID)
	}

	// Validate Priority (required, range [1, 1000])
	if m.Priority == 0 {
		return fmt.Errorf("missing required field: priority")
	}
	if m.Priority < 1 || m.Priority > 1000 {
		return fmt.Errorf("priority out of range: %d (must be 1-1000)", m.Priority)
	}

	// Validate Scope
	if !validScopes[m.Scope] {
		return fmt.Errorf("invalid scope: %s (allowed: task, output, style, constraint, tools)", m.Scope)
	}

	return nil
}
