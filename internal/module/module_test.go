// Package module provides types and functions for parsing and validating prompt modules.
package module

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseModuleFrontmatter(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	content := `---
id: TEST_MODULE
active: true
priority: 5
scope: task
---
This is the content of the module.
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	module, err := ParseModule(testFile)
	if err != nil {
		t.Fatalf("ParseModule failed: %v", err)
	}

	if module.ID != "TEST_MODULE" {
		t.Errorf("Expected ID 'TEST_MODULE', got '%s'", module.ID)
	}
	if module.Active != true {
		t.Errorf("Expected Active=true, got %t", module.Active)
	}
	if module.Priority != 5 {
		t.Errorf("Expected Priority=5, got %d", module.Priority)
	}
	if module.Scope != "task" {
		t.Errorf("Expected Scope='task', got '%s'", module.Scope)
	}
	if module.Content != "This is the content of the module." {
		t.Errorf("Expected content 'This is the content of the module.', got '%s'", module.Content)
	}
}

func TestParseModuleCompact(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	content := `@id:COMPACT_MOD @active:true @priority:10 @scope:output
Compact format content here.
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	module, err := ParseModule(testFile)
	if err != nil {
		t.Fatalf("ParseModule failed: %v", err)
	}

	if module.ID != "COMPACT_MOD" {
		t.Errorf("Expected ID 'COMPACT_MOD', got '%s'", module.ID)
	}
	if module.Priority != 10 {
		t.Errorf("Expected Priority=10, got %d", module.Priority)
	}
	if module.Content != "Compact format content here." {
		t.Errorf("Expected content 'Compact format content here.', got '%s'", module.Content)
	}
}

func TestParseModuleInactive(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	content := `---
id: INACTIVE_MOD
active: false
priority: 3
---
Inactive module content.
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	module, err := ParseModule(testFile)
	if err != nil {
		t.Fatalf("ParseModule failed: %v", err)
	}

	if module.Active != false {
		t.Errorf("Expected Active=false, got %t", module.Active)
	}
}

func TestParseModuleInvalidID(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	content := `---
id: ab
active: true
priority: 1
---
Content with invalid ID.
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err := ParseModule(testFile)
	if err == nil {
		t.Error("Expected error for invalid ID, got nil")
	}
}

func TestParseModulePriorityOutOfRange(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	content := `---
id: PRIORITY_TEST
active: true
priority: 2000
---
Content with out-of-range priority.
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err := ParseModule(testFile)
	if err == nil {
		t.Error("Expected error for priority out of range, got nil")
	}
}

func TestParseModuleMissingPriority(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.md")
	content := `---
id: MISSING_PRIORITY
active: true
---
Content without priority.
`
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err := ParseModule(testFile)
	if err == nil {
		t.Error("Expected error for missing priority, got nil")
	}
}

func TestParseModuleNotFound(t *testing.T) {
	_, err := ParseModule("/nonexistent/path/module.md")
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}

func TestGenerateIDFromPath(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"/path/to/task_basic.md", "TASK_BASIC"},
		{"style-guide.txt", "STYLE_GUIDE"},
		{"ab.md", "ABMOD"},
	}

	for _, tt := range tests {
		result := generateIDFromPath(tt.path)
		if result != tt.expected {
			t.Errorf("generateIDFromPath(%q) = %q, want %q", tt.path, result, tt.expected)
		}
	}
}
