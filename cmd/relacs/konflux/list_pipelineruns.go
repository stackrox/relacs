package konflux

import (
	"bytes"
	"fmt"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	kflx "github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/konflux"
	"github.com/stackrox/relacs/pkg/utils"
)

type PipelineRunsOutput struct {
	Organization string              `json:"organization" yaml:"organization"`
	Repository   string              `json:"repository" yaml:"repository"`
	Commit       string              `json:"commit,omitempty" yaml:"commit,omitempty"`
	Tag          string              `json:"tag,omitempty" yaml:"tag,omitempty"`
	PipelineRuns []PipelineRunOutput `json:"pipelineRuns" yaml:"pipelineRuns"`
}

func (p PipelineRunsOutput) String() string {
	ref := p.Tag
	if ref == "" {
		ref = p.Commit
	}
	output := fmt.Sprintf("Input: %s/%s@%s\n", p.Organization, p.Repository, ref)
	output += fmt.Sprintln("Pipeline runs:")
	output += renderPipelineRunsTable(p.PipelineRuns)
	return output
}

type PipelineRunOutput struct {
	Name              string    `json:"name" yaml:"name"`
	CreationTimestamp time.Time `json:"creationTimestamp" yaml:"creationTimestamp"`
	EventType         string    `json:"eventType" yaml:"eventType"`
	Succeeded         bool      `json:"succeeded" yaml:"succeeded"`
	Reason            string    `json:"reason" yaml:"reason"`
	URL               string    `json:"url" yaml:"url"`
}

func convertPipelineRunsToOutput(pipelineRuns []kflx.PipelineRun) ([]PipelineRunOutput, error) {
	output := []PipelineRunOutput{}
	for _, pipelineRun := range pipelineRuns {
		converted, err := convertPipelineRunToOutput(pipelineRun)
		if err != nil {
			return nil, fmt.Errorf("failed to convert pipeline run to output: %w", err)
		}
		output = append(output, converted)
	}
	return output, nil
}

func convertPipelineRunToOutput(pipelineRun kflx.PipelineRun) (PipelineRunOutput, error) {
	var condition kflx.PipelineRunCondition
	for _, c := range pipelineRun.Status.Conditions {
		if c.Type == "Succeeded" {
			condition = c
			break
		}
	}
	if condition.Type == "" {
		return PipelineRunOutput{}, fmt.Errorf("no Succeeded condition found for pipeline run %s", pipelineRun.Metadata.Name)
	}
	return PipelineRunOutput{
		Name:              pipelineRun.Metadata.Name,
		CreationTimestamp: *pipelineRun.Metadata.CreationTimestamp,
		EventType:         pipelineRun.Metadata.Labels["pipelinesascode.tekton.dev/event-type"],
		Succeeded:         condition.Status == "True",
		Reason:            condition.Reason,
		URL:               utils.Application{Name: pipelineRun.Metadata.Labels["appstudio.openshift.io/application"]}.GetPipelineRunURL(pipelineRun.Metadata.Name),
	}, nil
}

var listPipelineRunsCmd = &cobra.Command{
	Use:   "list-pipelineruns",
	Short: "List the pipeline runs for a given Git tag or commit",
	Long:  `Retrieve the pipeline runs associated with a specific Git tag or commit`,
	RunE:  common.RunCommand(runListPipelineRuns),
}

func init() {
	listPipelineRunsCmd.Flags().String("org", config.GitHubOrganization, "GitHub organization (optional)")
	listPipelineRunsCmd.Flags().String("repo", config.MainGitHubRepository, "GitHub repository (optional)")
	listPipelineRunsCmd.Flags().String("commit", "", "Full-length commit SHA")
	listPipelineRunsCmd.Flags().String("tag", "", "Git tag")
	listPipelineRunsCmd.Flags().String("sort", "starttime", "Sort by starttime (creation timestamp) or name, ascending by default")
	listPipelineRunsCmd.Flags().Bool("desc", false, "Sort in descending order")
	listPipelineRunsCmd.Flags().Bool("include-tagged-runs", false, "Also include pipeline runs triggered by tags (only with --commit)")

	listPipelineRunsCmd.MarkFlagsOneRequired("commit", "tag")
	listPipelineRunsCmd.MarkFlagsMutuallyExclusive("commit", "tag")
}

func runListPipelineRuns(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
	ctx := cmd.Context()
	// Get flag values
	org, _ := cmd.Flags().GetString("org")
	repo, _ := cmd.Flags().GetString("repo")
	commit, _ := cmd.Flags().GetString("commit")
	tag, _ := cmd.Flags().GetString("tag")
	sortBy, _ := cmd.Flags().GetString("sort")
	descending, _ := cmd.Flags().GetBool("desc")
	includeTaggedRuns, _ := cmd.Flags().GetBool("include-tagged-runs")

	if includeTaggedRuns && commit == "" {
		return nil, fmt.Errorf("--include-tagged-runs can only be used together with --commit")
	}

	pipelineRuns, err := konflux.ListPipelineRuns(ctx, c, konflux.ListPipelineRunsOptions{
		Commit:            commit,
		Tag:               tag,
		IncludeTaggedRuns: includeTaggedRuns,
		Org:               org,
		Repo:              repo,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list pipeline runs: %w", err)
	}

	convertedPipelineRuns, err := convertPipelineRunsToOutput(pipelineRuns)
	if err != nil {
		return nil, fmt.Errorf("failed to convert pipeline runs to output: %w", err)
	}

	if err := common.SortRows(convertedPipelineRuns, sortBy, descending, map[string]func(PipelineRunOutput, PipelineRunOutput) bool{
		"starttime": func(a, b PipelineRunOutput) bool {
			return a.CreationTimestamp.Before(b.CreationTimestamp)
		},
		"name": func(a, b PipelineRunOutput) bool {
			return a.Name < b.Name
		},
	}); err != nil {
		return nil, err
	}

	return PipelineRunsOutput{
		Organization: org,
		Repository:   repo,
		Commit:       commit,
		Tag:          tag,
		PipelineRuns: convertedPipelineRuns,
	}, nil
}

func renderPipelineRunsTable(pipelineRuns []PipelineRunOutput) string {
	if len(pipelineRuns) == 0 {
		return "  No pipeline runs found."
	}

	var buf bytes.Buffer
	columnHeaders := getColumnHeaders()
	table := tablewriter.NewTable(&buf, tablewriter.WithHeader(columnHeaders))

	for _, pipelineRun := range pipelineRuns {
		row := getTableRow(pipelineRun)
		//nolint:errcheck
		table.Append(row)
	}

	//nolint:errcheck
	table.Render()
	return buf.String()
}

func getColumnHeaders() []string {
	return []string{"Name", "Creation Timestamp", "Event Type", "Succeeded?", "Reason", "URL"}
}

func getTableRow(pipelineRun PipelineRunOutput) []string {
	return []string{
		pipelineRun.Name,
		pipelineRun.CreationTimestamp.Format(time.RFC3339),
		pipelineRun.EventType,
		fmt.Sprintf("%t", pipelineRun.Succeeded),
		pipelineRun.Reason,
		pipelineRun.URL,
	}
}
