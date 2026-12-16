package common

import (
	"os"
	"path/filepath"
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

func TestWriteMultiDocYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "releases.yaml")
	docs := MultiDocYAML{
		map[string]string{"name": "release-1"},
		map[string]string{"name": "release-2"},
	}

	if err := WriteMultiDocYAML(path, docs); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}
	want := "name: release-1\n---\nname: release-2\n"
	if string(content) != want {
		t.Errorf("got:\n%s\nwant:\n%s", string(content), want)
	}
}

func TestWriteMultiDocYAMLCreateError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nonexistent-dir", "releases.yaml")
	if err := WriteMultiDocYAML(path, MultiDocYAML{}); err == nil {
		t.Error("expected an error when the file cannot be created")
	}
}

func TestFormatOutput_RejectsCommandSpecificFormats(t *testing.T) {
	// The query and browser output modes belong to individual commands; the
	// common renderer must reject them so they are not available elsewhere.
	for _, format := range []string{"query", "browser", "wat"} {
		if err := FormatOutput(format, "some output"); err == nil {
			t.Errorf("expected an error for format %q", format)
		}
	}
}

func TestFormatOutput_RawOutput(t *testing.T) {
	var execErr error
	stdout := captureStdout(t, func() {
		// RawOutput is printed verbatim regardless of the requested format.
		execErr = FormatOutput("json", RawOutput("project = ROX"))
	})

	if execErr != nil {
		t.Fatalf("expected no error, got %v", execErr)
	}
	if stdout != "project = ROX\n" {
		t.Errorf("unexpected stdout output: %q", stdout)
	}
}

func TestFormatOutput_NoOutput(t *testing.T) {
	var execErr error
	stdout := captureStdout(t, func() {
		execErr = FormatOutput("yaml", NoOutput{})
	})

	if execErr != nil {
		t.Fatalf("expected no error, got %v", execErr)
	}
	if stdout != "" {
		t.Errorf("expected no output on stdout, got %q", stdout)
	}
}
