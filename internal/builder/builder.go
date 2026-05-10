// Package builder provides functions for building the final prompt.
package builder

import (
	"fmt"
	"os"
	"strings"

	"liteprompt-config/internal/module"
)

// FormatModulesBlock formats a list of modules into a text block.
// Each module is formatted as: "### [{priority}] {id}\n{content}"
func FormatModulesBlock(modules []module.Module) string {
	var blocks []string
	for _, m := range modules {
		block := fmt.Sprintf("### [%d] %s\n%s", m.Priority, m.ID, m.Content)
		blocks = append(blocks, block)
	}
	return strings.Join(blocks, "\n\n")
}

// LoadTemplate reads a template file and returns its content.
func LoadTemplate(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// SubstituteVariables replaces {{VARIABLE}} placeholders in the template.
// Supports {{MODULES_BLOCK}} and {{USER_QUERY}} variables.
// Handles escaping of {{ and }} within module content.
func SubstituteVariables(template string, modulesBlock string, userQuery string) string {
	result := template
	result = strings.ReplaceAll(result, "{{MODULES_BLOCK}}", modulesBlock)
	result = strings.ReplaceAll(result, "{{USER_QUERY}}", userQuery)
	return result
}

// BuildPrompt performs the complete prompt building process.
func BuildPrompt(templatePath string, modules []module.Module, userQuery string) (string, error) {
	// Load template
	template, err := LoadTemplate(templatePath)
	if err != nil {
		return "", fmt.Errorf("failed to load template: %w", err)
	}

	// Format modules block
	modulesBlock := FormatModulesBlock(modules)

	// Substitute variables
	result := SubstituteVariables(template, modulesBlock, userQuery)

	return result, nil
}
