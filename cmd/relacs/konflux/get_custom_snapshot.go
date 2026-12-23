package konflux

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/konflux"
)

type SnapshotOutput struct {
	ApplicationPrefix string `json:"application-prefix" yaml:"application-prefix"`
	Organization      string `json:"organization" yaml:"organization"`
	Repository        string `json:"repository" yaml:"repository"`
	Tag               string `json:"tag,omitempty" yaml:"tag,omitempty"`
	Commit            string `json:"commit,omitempty" yaml:"commit,omitempty"`
	Snapshot          string `json:"snapshot" yaml:"snapshot"`
	URL               string `json:"url" yaml:"url"`
}

func (s SnapshotOutput) ref() string {
	if s.Tag != "" {
		return s.Tag
	}
	return s.Commit
}

func (s SnapshotOutput) String() string {
	output := fmt.Sprintf("Input: %s/%s@%s\n", s.Organization, s.Repository, s.ref())
	output += fmt.Sprintf("Application Prefix: %s\n", s.ApplicationPrefix)
	output += fmt.Sprintf("Snapshot: %s\n", s.Snapshot)
	output += fmt.Sprintf("URL: %s\n", s.URL)
	return output
}

var getCustomSnapshotCmd = &cobra.Command{
	Use:   "get-custom-snapshot",
	Short: "Get the custom snapshot for a given Git tag or commit",
	Long:  `Retrieve the custom snapshot associated with a specific Git tag or commit`,
	RunE:  common.RunCommand(runGetCustomSnapshot),
}

func init() {
	getCustomSnapshotCmd.Flags().String("application-prefix", config.KonfluxApplicationPrefix, "Application prefix (optional)")
	getCustomSnapshotCmd.Flags().String("org", config.GitHubOrganization, "GitHub organization (optional)")
	getCustomSnapshotCmd.Flags().String("repo", config.MainGitHubRepository, "GitHub repository (optional)")
	getCustomSnapshotCmd.Flags().String("tag", "", "Git tag")
	getCustomSnapshotCmd.Flags().String("commit", "", "Full-length commit SHA")

	getCustomSnapshotCmd.MarkFlagsOneRequired("commit", "tag")
	getCustomSnapshotCmd.MarkFlagsMutuallyExclusive("commit", "tag")
}

func runGetCustomSnapshot(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
	ctx := cmd.Context()
	// Get flag values
	org, _ := cmd.Flags().GetString("org")
	repo, _ := cmd.Flags().GetString("repo")
	tag, _ := cmd.Flags().GetString("tag")
	commit, _ := cmd.Flags().GetString("commit")
	applicationPrefix, _ := cmd.Flags().GetString("application-prefix")

	snapshot, err := konflux.GetCustomSnapshot(ctx, c, konflux.GetCustomSnapshotOptions{
		ApplicationPrefix: applicationPrefix,
		Org:               org,
		Repo:              repo,
		Tag:               tag,
		Commit:            commit,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get custom snapshot: %w", err)
	}

	url, err := snapshot.GetURL()
	if err != nil {
		return nil, fmt.Errorf("failed to get snapshot URL: %w", err)
	}
	return SnapshotOutput{
		ApplicationPrefix: applicationPrefix,
		Organization:      org,
		Repository:        repo,
		Tag:               tag,
		Commit:            commit,
		Snapshot:          snapshot.Metadata.Name,
		URL:               url,
	}, nil
}
