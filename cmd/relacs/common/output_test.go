package common

import (
	"slices"
	"testing"
	"time"
)

func TestSortRows(t *testing.T) {
	type row struct {
		id        int
		name      string
		starttime time.Time
	}
	rows := []row{
		{id: 1, name: "beta", starttime: time.Unix(20, 0)},
		{id: 2, name: "alpha", starttime: time.Unix(30, 0)},
		{id: 3, name: "beta", starttime: time.Unix(10, 0)},
		{id: 4, name: "gamma", starttime: time.Unix(20, 0)},
	}
	comparators := map[string]func(row, row) bool{
		"name":      func(a, b row) bool { return a.name < b.name },
		"starttime": func(a, b row) bool { return a.starttime.Before(b.starttime) },
	}

	tests := []struct {
		name       string
		key        string
		descending bool
		wantIDs    []int
	}{
		{name: "name ascending", key: "name", wantIDs: []int{2, 1, 3, 4}},
		{name: "name descending", key: "name", descending: true, wantIDs: []int{4, 1, 3, 2}},
		{name: "starttime ascending", key: "starttime", wantIDs: []int{3, 1, 4, 2}},
		{name: "starttime descending", key: "starttime", descending: true, wantIDs: []int{2, 1, 4, 3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := slices.Clone(rows)
			if err := SortRows(got, test.key, test.descending, comparators); err != nil {
				t.Fatal(err)
			}
			for i, wantID := range test.wantIDs {
				if got[i].id != wantID {
					t.Errorf("row %d: got ID %d, want %d", i, got[i].id, wantID)
				}
			}
		})
	}

	t.Run("invalid key", func(t *testing.T) {
		err := SortRows(rows, "time", false, comparators)
		const want = `invalid --sort value "time": must be one of name, starttime`
		if err == nil || err.Error() != want {
			t.Errorf("got error %v, want %q", err, want)
		}
	})
}
