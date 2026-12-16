package common

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/pkg/client"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	done := make(chan string)
	go func() {
		out, _ := io.ReadAll(r)
		done <- string(out)
	}()

	fn()

	//nolint:errcheck
	w.Close()
	os.Stdout = orig
	return <-done
}

func newTestCommand(run RunCommandFunc) *cobra.Command {
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().StringP("output", "o", "yaml", "Output format (text|json|yaml)")
	cmd.RunE = RunCommand(run)
	return cmd
}

func TestRunCommandFileOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "releases.yaml")
	cmd := newTestCommand(func(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
		return FileOutput{
			Path: path,
			Docs: MultiDocYAML{
				map[string]string{"name": "release-1"},
				map[string]string{"name": "release-2"},
			},
		}, nil
	})

	var execErr error
	stdout := captureStdout(t, func() {
		execErr = cmd.Execute()
	})

	if execErr != nil {
		t.Fatalf("expected no error, got %v", execErr)
	}
	if stdout != "" {
		t.Errorf("expected no output on stdout, got %q", stdout)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}
	want := "name: release-1\n---\nname: release-2\n"
	if string(content) != want {
		t.Errorf("got file content:\n%s\nwant:\n%s", string(content), want)
	}
}

func TestRunCommandFileOutputWriteError(t *testing.T) {
	cmd := newTestCommand(func(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
		return FileOutput{
			Path: filepath.Join(t.TempDir(), "nonexistent-dir", "releases.yaml"),
			Docs: MultiDocYAML{map[string]string{"name": "release-1"}},
		}, nil
	})

	var execErr error
	stdout := captureStdout(t, func() {
		execErr = cmd.Execute()
	})

	if execErr == nil {
		t.Error("expected an error when the output file cannot be written")
	}
	if stdout != "" {
		t.Errorf("expected no output on stdout, got %q", stdout)
	}
}

func TestRunCommandPrintsToStdoutWithoutFileOutput(t *testing.T) {
	cmd := newTestCommand(func(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
		return MultiDocYAML{map[string]string{"name": "release-1"}}, nil
	})

	var execErr error
	stdout := captureStdout(t, func() {
		execErr = cmd.Execute()
	})

	if execErr != nil {
		t.Fatalf("expected no error, got %v", execErr)
	}
	if stdout != "name: release-1\n" {
		t.Errorf("unexpected stdout output: %q", stdout)
	}
}
