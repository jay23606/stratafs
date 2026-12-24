package chunking

import (
	"reflect"
	"sort"
	"testing"
)

func TestAvailableStrategiesSorted(t *testing.T) {
	factory := NewChunkerFactory()
	want := []string{"sentence", "separator", "simple", "token"}

	// Map iteration order is randomized per call, so check several calls.
	for i := 0; i < 20; i++ {
		got := factory.AvailableStrategies()
		if !sort.StringsAreSorted(got) {
			t.Fatalf("AvailableStrategies() = %v, want sorted order", got)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("AvailableStrategies() = %v, want %v", got, want)
		}
	}
}
