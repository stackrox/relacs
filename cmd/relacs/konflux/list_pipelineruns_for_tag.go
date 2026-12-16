package konflux

import (
	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/config"
)

var listPipelineRunsForTagCmd = &cobra.Command{
	Use:        "list-pipelineruns-for-tag",
	Short:      "List the pipeline runs for a given Git tag",
	Long:       `Retrieve the pipeline runs associated with a specific Git tag`,
	Deprecated: "use list-pipelineruns instead",
	RunE:       common.RunCommand(runListPipelineRuns),
}

func init() {
	listPipelineRunsForTagCmd.Flags().String("org", config.GitHubOrganization, "GitHub organization (optional)")
	listPipelineRunsForTagCmd.Flags().String("repo", config.MainGitHubRepository, "GitHub repository (optional)")
	listPipelineRunsForTagCmd.Flags().String("tag", "", "Git tag (required)")
	listPipelineRunsForTagCmd.Flags().String("sort", "starttime", "Sort by starttime (creation timestamp) or name, ascending by default")
	listPipelineRunsForTagCmd.Flags().Bool("desc", false, "Sort in descending order")

	//nolint:errcheck
	listPipelineRunsForTagCmd.MarkFlagRequired("tag")
}
