// Package sort provides functions for sorting and filtering modules.
package sort

import (
	"liteprompt-config/internal/module"
	"testing"
)

func TestFilterAndSort(t *testing.T) {
	modules := []module.Module{
		{ID: "CHARLIE", Active: true, Priority: 3},
		{ID: "ALPHA", Active: true, Priority: 1},
		{ID: "BRAVO", Active: false, Priority: 2}, // inactive
		{ID: "DELTA", Active: true, Priority: 1},   // same priority as ALPHA
	}

	result := FilterAndSort(modules)

	if len(result) != 3 {
		t.Errorf("Expected 3 active modules, got %d", len(result))
	}

	// Check order: ALPHA (1), DELTA (1), CHARLIE (3)
	expectedOrder := []string{"ALPHA", "DELTA", "CHARLIE"}
	for i, expected := range expectedOrder {
		if result[i].ID != expected {
			t.Errorf("Position %d: expected %s, got %s", i, expected, result[i].ID)
		}
	}
}

func TestFilterAndSortEmpty(t *testing.T) {
	modules := []module.Module{}
	result := FilterAndSort(modules)
	if len(result) != 0 {
		t.Errorf("Expected empty result, got %d modules", len(result))
	}
}

func TestFilterAndSortAllInactive(t *testing.T) {
	modules := []module.Module{
		{ID: "INACTIVE1", Active: false, Priority: 1},
		{ID: "INACTIVE2", Active: false, Priority: 2},
	}
	result := FilterAndSort(modules)
	if len(result) != 0 {
		t.Errorf("Expected empty result for all inactive, got %d modules", len(result))
	}
}

func TestCheckDuplicateIDs(t *testing.T) {
	modules := []module.Module{
		{ID: "UNIQUE1", Active: true, Priority: 1},
		{ID: "DUPLICATE", Active: true, Priority: 2},
		{ID: "UNIQUE2", Active: true, Priority: 3},
		{ID: "DUPLICATE", Active: true, Priority: 4},
	}

	duplicates := CheckDuplicateIDs(modules)

	if len(duplicates) != 1 {
		t.Errorf("Expected 1 duplicate, got %d", len(duplicates))
	}
	if duplicates[0] != "DUPLICATE" {
		t.Errorf("Expected duplicate 'DUPLICATE', got '%s'", duplicates[0])
	}
}

func TestCheckDuplicateIDsNoDuplicates(t *testing.T) {
	modules := []module.Module{
		{ID: "UNIQUE1", Active: true, Priority: 1},
		{ID: "UNIQUE2", Active: true, Priority: 2},
		{ID: "UNIQUE3", Active: true, Priority: 3},
	}

	duplicates := CheckDuplicateIDs(modules)
	if len(duplicates) != 0 {
		t.Errorf("Expected no duplicates, got %d", len(duplicates))
	}
}
