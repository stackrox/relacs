package konflux

import (
	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/konflux"
)

var generateFbcReleasesCmd = &cobra.Command{
	Use:   "generate-fbc-releases",
	Short: "Generate Release CRs for publishing the FBC images of an operator-index commit",
	Long: `Generate one Release CR per operator-index component for a given commit in the
operator-index repository, referencing the original snapshot of each component.
For prod, the commit must be on the master branch of the repository. The
generated Release CRs are printed to stdout, or written to a file via
--output-file instead.`,
	RunE: common.RunCommand(runGenerateFbcReleases),
}

func init() {
	generateFbcReleasesCmd.Flags().String("environment", "", "Target environment (required, one of: stage|prod)")
	generateFbcReleasesCmd.Flags().String("commit", "", "Full-length commit SHA in the operator-index repository (required)")
	generateFbcReleasesCmd.Flags().String("org", config.GitHubOrganization, "GitHub organization (optional)")
	generateFbcReleasesCmd.Flags().String("repo", config.OperatorIndexRepository, "GitHub repository (optional)")
	generateFbcReleasesCmd.Flags().String("output-file", "", "Write the generated Release CRs to this file instead of printing them (optional)")
	generateFbcReleasesCmd.Flags().StringP("output", "o", "yaml", "Output format (text|json|yaml)")

	//nolint:errcheck
	generateFbcReleasesCmd.MarkFlagRequired("environment")
	//nolint:errcheck
	generateFbcReleasesCmd.MarkFlagRequired("commit")
}

func runGenerateFbcReleases(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
	ctx := cmd.Context()
	environment, _ := cmd.Flags().GetString("environment")
	commit, _ := cmd.Flags().GetString("commit")
	org, _ := cmd.Flags().GetString("org")
	repo, _ := cmd.Flags().GetString("repo")
	outputFile, _ := cmd.Flags().GetString("output-file")

	releases, err := konflux.GenerateFbcReleases(ctx, c, konflux.GenerateFbcReleasesOptions{
		Environment: environment,
		Commit:      commit,
		Org:         org,
		Repo:        repo,
	})
	if err != nil {
		return nil, err
	}

	docs := make(common.MultiDocYAML, 0, len(releases))
	for _, release := range releases {
		docs = append(docs, release)
	}

	if outputFile != "" {
		return common.FileOutput{Path: outputFile, Docs: docs}, nil
	}
	return docs, nil
}
