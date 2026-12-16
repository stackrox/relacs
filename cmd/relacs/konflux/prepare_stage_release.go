package konflux

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/konflux"
)

var prepareStageReleaseCmd = &cobra.Command{
	Use:   "prepare-stage-release",
	Short: "Prepare a given Konflux stage release",
	Long:  `Prepare a custom resource YAML for a given Konflux stage release from a snapshot`,
	RunE:  common.RunCommand(runPrepareStageRelease),
}

func init() {
	prepareStageReleaseCmd.Flags().String("application-prefix", config.KonfluxApplicationPrefix, "Application prefix (optional)")
	prepareStageReleaseCmd.Flags().String("org", config.GitHubOrganization, "GitHub organization (optional)")
	prepareStageReleaseCmd.Flags().String("repo", config.MainGitHubRepository, "GitHub repository (optional)")
	prepareStageReleaseCmd.Flags().String("tag", "", "Git tag (required)")
	prepareStageReleaseCmd.Flags().Int("attempt", 1, "Attempt number (optional)")

	// Default to YAML output for this command since it generates a Kubernetes CR
	prepareStageReleaseCmd.Flags().StringP("output", "o", "yaml", "Output format (text|json|yaml)")
	prepareStageReleaseCmd.Flags().String("output-file", "", "Write the generated Release CR to this file instead of printing it (optional)")

	//nolint:errcheck
	prepareStageReleaseCmd.MarkFlagRequired("tag")
}

func runPrepareStageRelease(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
	ctx := cmd.Context()
	applicationPrefix, _ := cmd.Flags().GetString("application-prefix")
	org, _ := cmd.Flags().GetString("org")
	repo, _ := cmd.Flags().GetString("repo")
	tag, _ := cmd.Flags().GetString("tag")
	attempt, _ := cmd.Flags().GetInt("attempt")
	outputFile, _ := cmd.Flags().GetString("output-file")

	snapshot, err := konflux.GetCustomSnapshot(ctx, c, konflux.GetCustomSnapshotOptions{
		ApplicationPrefix: applicationPrefix,
		Org:               org,
		Repo:              repo,
		Tag:               tag,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get custom snapshot: %w", err)
	}

	releaseData, err := c.GetJira().FetchReleaseData(snapshot)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch release data from Jira: %w", err)
	}

	// Get the current username
	author, err := c.GetKonflux().GetCurrentUsername(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get current username: %w", err)
	}

	release, err := konflux.RenderStageRelease(snapshot, releaseData.Issues, releaseData.CVEs, attempt, author)
	if err != nil {
		return nil, fmt.Errorf("failed to render release: %w", err)
	}

	if outputFile != "" {
		return common.FileOutput{Path: outputFile, Docs: common.MultiDocYAML{release}}, nil
	}
	return release, nil
}
