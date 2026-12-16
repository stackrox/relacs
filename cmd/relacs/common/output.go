package common

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// GetOutputFormat retrieves the output format flag from the command
func GetOutputFormat(cmd *cobra.Command) (string, error) {
	format, err := cmd.Flags().GetString("output")
	if err != nil {
		return "", fmt.Errorf("failed to get output format: %w", err)
	}
	return format, nil
}

// SortRows sorts rows in place using the comparator for the given key, preserving equal rows' order.
// Comparators define ascending order; descending reverses the comparison.
func SortRows[T any](rows []T, key string, descending bool, comparators map[string]func(T, T) bool) error {
	less, ok := comparators[key]
	if !ok {
		keys := make([]string, 0, len(comparators))
		for k := range comparators {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return fmt.Errorf("invalid --sort value %q: must be one of %s", key, strings.Join(keys, ", "))
	}

	sort.SliceStable(rows, func(i, j int) bool {
		if descending {
			return less(rows[j], rows[i])
		}
		return less(rows[i], rows[j])
	})
	return nil
}

// MultiDocYAML is a slice of values rendered as separate YAML documents separated by ---.
type MultiDocYAML []any

// encodeMultiDocYAML writes the given documents to w as multi-doc YAML with
// documents separated by ---.
func encodeMultiDocYAML(w io.Writer, docs MultiDocYAML) error {
	encoder := yaml.NewEncoder(w)
	encoder.SetIndent(2)
	for _, doc := range docs {
		if err := encoder.Encode(doc); err != nil {
			//nolint:errcheck
			encoder.Close()
			return err
		}
	}
	return encoder.Close()
}

// WriteMultiDocYAML writes the given documents as multi-doc YAML to the file
// at the given path.
func WriteMultiDocYAML(path string, docs MultiDocYAML) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", path, err)
	}
	if err := encodeMultiDocYAML(f, docs); err != nil {
		//nolint:errcheck
		f.Close()
		return fmt.Errorf("failed to write multi-doc YAML to %s: %w", path, err)
	}
	return f.Close()
}

// RawOutput is printed verbatim, regardless of the requested output format.
// Commands return it for output modes they render themselves, e.g. -o query
// printing the raw JQL string.
type RawOutput string

// NoOutput suppresses rendering entirely. Commands return it for output modes
// that already performed their side effect, e.g. -o browser.
type NoOutput struct{}

// FormatOutput formats the output based on the specified format
func FormatOutput(format string, output any) error {
	switch out := output.(type) {
	case RawOutput:
		fmt.Println(strings.TrimRight(string(out), "\r\n"))
		return nil
	case NoOutput:
		return nil
	}
	switch format {
	case "json":
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(output)
	case "yaml":
		if docs, ok := output.(MultiDocYAML); ok {
			return encodeMultiDocYAML(os.Stdout, docs)
		}
		encoder := yaml.NewEncoder(os.Stdout)
		encoder.SetIndent(2)
		return encoder.Encode(output)
	case "text":
		s := fmt.Sprint(output)
		fmt.Println(strings.TrimRight(s, "\r\n"))
		return nil
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}
