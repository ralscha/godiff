package godiff

import (
	"slices"
	"testing"
)

func TestChangedPathsAndSummary(t *testing.T) {
	r := &DiffResult{Diffs: []any{Diff{Path: "x"}, &MapDiff{Path: "y", ChangeType: ChangeTypeAdded}, &SliceDiff{Path: "x", ChangeType: ChangeTypeRemoved}}}
	if got := r.ChangedPaths(); !slices.Equal(got, []string{"x", "y"}) {
		t.Fatal(got)
	}
	if got := r.ChangeSummary(); got != "ADDED 1, REMOVED 1, UPDATED 1" {
		t.Fatal(got)
	}
}
