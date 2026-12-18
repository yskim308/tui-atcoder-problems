package cache

import (
	"testing"

	"github.com/young/tui-atcoder-problems/internal/api"
)

func TestMergeSubmissionsDeduplicatesAndSorts(t *testing.T) {
	existing := []api.Submission{
		{ID: 2, EpochSecond: 200, ProblemID: "abc100_b", Result: "AC"},
		{ID: 1, EpochSecond: 100, ProblemID: "abc100_a", Result: "WA"},
	}
	incoming := []api.Submission{
		{ID: 2, EpochSecond: 200, ProblemID: "abc100_b", Result: "AC"}, // duplicate
		{ID: 3, EpochSecond: 200, ProblemID: "abc100_c", Result: "AC"}, // same epoch, higher ID
		{ID: 4, EpochSecond: 300, ProblemID: "abc100_d", Result: "TLE"},
	}

	merged := MergeSubmissions(existing, incoming)
	if len(merged) != 4 {
		t.Fatalf("expected 4 submissions, got %d", len(merged))
	}

	wantIDs := []int64{1, 2, 3, 4}
	for i, want := range wantIDs {
		if merged[i].ID != want {
			t.Errorf("index %d: got ID %d, want %d", i, merged[i].ID, want)
		}
	}
}

func TestSaveAndLoadSubmissions(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	subs := []api.Submission{
		{ID: 10, EpochSecond: 1700000000, ProblemID: "abc300_a", Result: "AC"},
		{ID: 11, EpochSecond: 1700000100, ProblemID: "abc300_b", Result: "WA"},
	}
	if err := store.SaveSubmissions("Chokudai", subs); err != nil {
		t.Fatalf("SaveSubmissions: %v", err)
	}

	loaded, err := store.LoadSubmissions("chokudai")
	if err != nil {
		t.Fatalf("LoadSubmissions: %v", err)
	}
	if len(loaded) != 2 || loaded[0].ID != 10 || loaded[1].ID != 11 {
		t.Fatalf("unexpected loaded submissions: %+v", loaded)
	}
}
