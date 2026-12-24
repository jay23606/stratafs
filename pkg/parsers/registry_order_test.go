package parsers

import (
	"sort"
	"testing"
)

func TestGetSupportedExtensionsSorted(t *testing.T) {
	registry := NewParserRegistry()
	// A sample of extensions that must be registered by default. Checked as a
	// subset so adding or removing other parsers does not break this test.
	required := []string{".csv", ".go", ".md", ".py", ".txt"}

	// Map iteration order is randomized per call, so check several calls.
	for i := 0; i < 20; i++ {
		got := registry.GetSupportedExtensions()
		if !sort.StringsAreSorted(got) {
			t.Fatalf("GetSupportedExtensions() = %v, want sorted order", got)
		}
		present := make(map[string]bool, len(got))
		for _, ext := range got {
			present[ext] = true
		}
		for _, ext := range required {
			if !present[ext] {
				t.Fatalf("GetSupportedExtensions() is missing %q: %v", ext, got)
			}
		}
	}
}
