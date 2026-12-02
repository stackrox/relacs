package github

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/github"
)

type ListMergeWindowsOutput struct {
	SupportedProductStreams []konflux.ProductStream          `json:"supported-product-streams" yaml:"supported-product-streams"`
	MergeWindowStatuses     map[konflux.ProductStream]string `json:"merge-window-statuses" yaml:"merge-window-statuses"`
}

func (o ListMergeWindowsOutput) String() string {
	var buf strings.Builder
	fmt.Fprintf(&buf, "# Merge Window Statuses\n\n%s", renderMergeWindowStatusesTable(o))
	return buf.String()
}

func renderMergeWindowStatusesTable(output ListMergeWindowsOutput) string {
	if len(output.SupportedProductStreams) == 0 {
		return "  No supported product streams found.\n"
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf,
		tablewriter.WithHeader([]string{"Product Stream", "Status"}),
		tablewriter.WithRenderer(renderer.NewMarkdown()),
	)

	for _, productStream := range output.SupportedProductStreams {
		//nolint:errcheck
		table.Append([]string{productStream.String(), output.MergeWindowStatuses[productStream]})
	}

	//nolint:errcheck
	table.Render()
	return buf.String()
}

var listMergeWindowsCmd = &cobra.Command{
	Use:   "list-merge-windows",
	Short: "List merge window statuses for all supported product streams",
	Long:  `List merge window statuses for all supported product streams in different formats`,
	RunE:  common.RunCommand(RunListMergeWindows),
}

func init() {
	listMergeWindowsCmd.Flags().String("org", config.GitHubOrganization, "GitHub organization (optional)")
	listMergeWindowsCmd.Flags().String("repo", config.MainGitHubRepository, "GitHub repository (optional)")
}

// RunListMergeWindows is the main function of this command and exported for testing purposes.
func RunListMergeWindows(cmd *cobra.Command, _ []string, c *client.Client) (any, error) {
	ctx := cmd.Context()
	org, _ := cmd.Flags().GetString("org")
	repo, _ := cmd.Flags().GetString("repo")

	supportedProductStreams, err := c.GetKonflux().GetActiveProductStreams(ctx)
	if err != nil {
		return nil, err
	}

	mergeWindowStatuses := map[konflux.ProductStream]string{}
	for _, productStream := range supportedProductStreams {
		mergeWindowStatus, err := github.GetMergeWindowStatus(ctx, c, org, repo, productStream)
		if err != nil {
			return nil, err
		}
		mergeWindowStatuses[productStream] = mergeWindowStatus
	}

	return ListMergeWindowsOutput{
		SupportedProductStreams: supportedProductStreams,
		MergeWindowStatuses:     mergeWindowStatuses,
	}, nil
}
