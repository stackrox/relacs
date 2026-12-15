package common

import (
	"encoding/json"
	"fmt"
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

// FormatOutput formats the output based on the specified format
func FormatOutput(format string, output any) error {
	switch format {
	case "json":
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(output)
	case "yaml":
		encoder := yaml.NewEncoder(os.Stdout)
		encoder.SetIndent(2)
		if docs, ok := output.(MultiDocYAML); ok {
			for _, doc := range docs {
				if err := encoder.Encode(doc); err != nil {
					return err
				}
			}
			return encoder.Close()
		}
		return encoder.Encode(output)
	case "text":
		s := fmt.Sprint(output)
		fmt.Println(strings.TrimRight(s, "\r\n"))
		return nil
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}
