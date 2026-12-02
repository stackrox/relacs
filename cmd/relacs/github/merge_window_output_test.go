package github

import (
	"encoding/json"
	"testing"

	"github.com/stackrox/relacs/pkg/client/konflux"
	"gopkg.in/yaml.v3"
)

// The merge window output types must serialize product streams as their
// canonical string (e.g. "4.6"), including as map keys, in both JSON and YAML.
func TestGetMergeWindowOutputSerialization(t *testing.T) {
	output := GetMergeWindowOutput{
		ProductStream: konflux.ProductStream{Major: 4, Minor: 6},
		Status:        "OPEN",
	}

	jsonOutput, err := json.Marshal(output)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON := `{"product-stream":"4.6","status":"OPEN"}`
	if string(jsonOutput) != wantJSON {
		t.Errorf("json: got %s, want %s", jsonOutput, wantJSON)
	}

	var yamlDecoded map[string]any
	if err := yaml.Unmarshal(mustYAML(t, output), &yamlDecoded); err != nil {
		t.Fatal(err)
	}
	if yamlDecoded["product-stream"] != "4.6" {
		t.Errorf("yaml: product-stream should be the string 4.6, got %v", yamlDecoded["product-stream"])
	}
	if yamlDecoded["status"] != "OPEN" {
		t.Errorf("yaml: status should be OPEN, got %v", yamlDecoded["status"])
	}
}

func TestListMergeWindowsOutputSerialization(t *testing.T) {
	productStream := konflux.ProductStream{Major: 4, Minor: 6}
	output := ListMergeWindowsOutput{
		SupportedProductStreams: []konflux.ProductStream{productStream},
		MergeWindowStatuses: map[konflux.ProductStream]string{
			productStream: "OPEN",
		},
	}

	jsonOutput, err := json.Marshal(output)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON := `{"supported-product-streams":["4.6"],"merge-window-statuses":{"4.6":"OPEN"}}`
	if string(jsonOutput) != wantJSON {
		t.Errorf("json: got %s, want %s", jsonOutput, wantJSON)
	}

	var yamlDecoded map[string]any
	if err := yaml.Unmarshal(mustYAML(t, output), &yamlDecoded); err != nil {
		t.Fatal(err)
	}
	streams, ok := yamlDecoded["supported-product-streams"].([]any)
	if !ok || len(streams) != 1 || streams[0] != "4.6" {
		t.Errorf("yaml: supported-product-streams should be [4.6], got %v", yamlDecoded["supported-product-streams"])
	}
	statuses, ok := yamlDecoded["merge-window-statuses"].(map[string]any)
	if !ok || statuses["4.6"] != "OPEN" {
		t.Errorf("yaml: merge-window-statuses should map the string key 4.6 to OPEN, got %v", yamlDecoded["merge-window-statuses"])
	}
}

func mustYAML(t *testing.T, output any) []byte {
	t.Helper()
	yamlOutput, err := yaml.Marshal(output)
	if err != nil {
		t.Fatal(err)
	}
	return yamlOutput
}
