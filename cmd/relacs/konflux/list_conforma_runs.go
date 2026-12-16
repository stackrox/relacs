package konflux

import (
	"bytes"
	"fmt"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/konflux"
)

type ConformaRunsOutput struct {
	Organization string                     `json:"organization" yaml:"organization"`
	Repository   string                     `json:"repository" yaml:"repository"`
	Tag          string                     `json:"tag,omitempty" yaml:"tag,omitempty"`
	Commit       string                     `json:"commit,omitempty" yaml:"commit,omitempty"`
	ConformaRuns []konflux.ConformaRunEntry `json:"conformaRuns" yaml:"conformaRuns"`
}

func (o ConformaRunsOutput) ref() string {
	if o.Tag != "" {
		return o.Tag
	}
	return o.Commit
}

func (o ConformaRunsOutput) String() string {
	output := fmt.Sprintf("Conforma runs for %s/%s@%s\n", o.Organization, o.Repository, o.ref())
	output += renderConformaRunsTable(o.ConformaRuns)
	return output
}

func renderConformaRunsTable(runs []konflux.ConformaRunEntry) string {
	if len(runs) == 0 {
		return "  No conforma runs found."
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithHeader(getConformaRunColumnHeaders()))
	for _, entry := range runs {
		//nolint:errcheck
		table.Append(getConformaRunTableRow(entry))
	}
	//nolint:errcheck
	table.Render()
	return buf.String()
}

func getConformaRunColumnHeaders() []string {
	return []string{"Name", "Component", "Scenario", "Status", "URL"}
}

func getConformaRunTableRow(entry konflux.ConformaRunEntry) []string {
	return []string{
		entry.Name,
		entry.Component,
		entry.Scenario,
		entry.Status,
		entry.URL,
	}
}

var listConformaRunsCmd = &cobra.Command{
	Use:   "list-conforma-runs",
	Short: "List the Conforma pipeline runs for a given Git tag or commit, supports all Conforma scenarios",
	Long: `List the Conforma pipeline run results for a specific Git tag or commit.

By default (scenario acs-conforma-dev), only Conforma runs triggered
directly on the commit (via pipelines-as-code) are considered: with a
tag only the runs for that tag, with a commit only runs that didn't
run for a tag (--include-tagged-runs includes them again).
With --scenario acs-conforma-prod-like (only supported for the
stackrox repository), the Conforma runs attached to the custom
snapshot are listed instead.`,
	RunE: common.RunCommand(runListConformaRuns),
}

func init() {
	listConformaRunsCmd.Flags().String("org", config.GitHubOrganization, "GitHub organization (optional)")
	listConformaRunsCmd.Flags().String("repo", config.MainGitHubRepository, "GitHub repository (optional)")
	listConformaRunsCmd.Flags().String("tag", "", "Git tag")
	listConformaRunsCmd.Flags().String("commit", "", "Full-length commit SHA")
	listConformaRunsCmd.Flags().String("scenario", konflux.ConformaScenarioDev, "Conforma scenario: "+konflux.ConformaScenarioDev+" or "+konflux.ConformaScenarioProdLike+" (the latter is only supported for the stackrox repository)")
	listConformaRunsCmd.Flags().Bool("include-tagged-runs", false, "Include pipeline runs that ran for a tag (only usable with --commit)")

	listConformaRunsCmd.MarkFlagsOneRequired("commit", "tag")
	listConformaRunsCmd.MarkFlagsMutuallyExclusive("commit", "tag")
}

func runListConformaRuns(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
	ctx := cmd.Context()
	org, _ := cmd.Flags().GetString("org")
	repo, _ := cmd.Flags().GetString("repo")
	tag, _ := cmd.Flags().GetString("tag")
	commit, _ := cmd.Flags().GetString("commit")
	scenario, _ := cmd.Flags().GetString("scenario")
	includeTaggedRuns, _ := cmd.Flags().GetBool("include-tagged-runs")

	if includeTaggedRuns && commit == "" {
		return nil, fmt.Errorf("--include-tagged-runs can only be used together with --commit")
	}

	entries, err := konflux.ListConformaRuns(ctx, c, konflux.ConformaRunsOptions{
		Org:               org,
		Repo:              repo,
		Tag:               tag,
		Commit:            commit,
		Scenario:          scenario,
		IncludeTaggedRuns: includeTaggedRuns,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list conforma runs: %w", err)
	}

	return ConformaRunsOutput{
		Organization: org,
		Repository:   repo,
		Tag:          tag,
		Commit:       commit,
		ConformaRuns: entries,
	}, nil
}
