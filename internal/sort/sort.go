// Package sort provides functions for sorting and filtering modules.
package sort

import (
	"liteprompt-config/internal/module"
	"sort"
)

// FilterAndSort filters inactive modules and sorts by priority and ID.
// Returns only active modules sorted by priority (ascending), then by ID (lexicographically).
func FilterAndSort(modules []module.Module) []module.Module {
	// Filter out inactive modules
	var active []module.Module
	for _, m := range modules {
		if m.Active {
			active = append(active, m)
		}
	}

	// Sort by priority (ascending), then by ID (lexicographically)
	sort.Slice(active, func(i, j int) bool {
		if active[i].Priority != active[j].Priority {
			return active[i].Priority < active[j].Priority
		}
		return active[i].ID < active[j].ID
	})

	return active
}

// CheckDuplicateIDs checks for duplicate module IDs and returns a list of duplicates.
func CheckDuplicateIDs(modules []module.Module) []string {
	seen := make(map[string]bool)
	var duplicates []string

	for _, m := range modules {
		if seen[m.ID] {
			duplicates = append(duplicates, m.ID)
		}
		seen[m.ID] = true
	}

	return duplicates
}
