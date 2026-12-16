package konflux

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/konflux"
)

type OperatorBundleImageOutput struct {
	ApplicationPrefix   string `json:"application-prefix" yaml:"application-prefix"`
	Organization        string `json:"organization" yaml:"organization"`
	Repository          string `json:"repository" yaml:"repository"`
	Tag                 string `json:"tag,omitempty" yaml:"tag,omitempty"`
	Commit              string `json:"commit,omitempty" yaml:"commit,omitempty"`
	Snapshot            string `json:"snapshot" yaml:"snapshot"`
	OperatorBundleImage string `json:"operator-bundle-image" yaml:"operator-bundle-image"`
}

func (o OperatorBundleImageOutput) ref() string {
	if o.Tag != "" {
		return o.Tag
	}
	return o.Commit
}

func (o OperatorBundleImageOutput) String() string {
	output := fmt.Sprintf("Input: %s/%s@%s\n", o.Organization, o.Repository, o.ref())
	output += fmt.Sprintf("Application Prefix: %s\n", o.ApplicationPrefix)
	output += fmt.Sprintf("Snapshot: %s\n", o.Snapshot)
	output += fmt.Sprintf("Operator Bundle Image: %s\n", o.OperatorBundleImage)
	return output
}

var getOperatorBundleImageCmd = &cobra.Command{
	Use:   "get-operator-bundle-image",
	Short: "Get the operator bundle image for a given Git tag or commit",
	Long:  `Retrieve the operator bundle image associated with a specific Git tag or commit from the custom snapshot`,
	RunE:  common.RunCommand(runGetOperatorBundleImage),
}

func init() {
	getOperatorBundleImageCmd.Flags().String("application-prefix", config.KonfluxApplicationPrefix, "Application prefix (optional)")
	getOperatorBundleImageCmd.Flags().String("org", config.GitHubOrganization, "GitHub organization (optional)")
	getOperatorBundleImageCmd.Flags().String("repo", config.MainGitHubRepository, "GitHub repository (optional)")
	getOperatorBundleImageCmd.Flags().String("tag", "", "Git tag")
	getOperatorBundleImageCmd.Flags().String("commit", "", "Full-length commit SHA")

	getOperatorBundleImageCmd.MarkFlagsOneRequired("commit", "tag")
	getOperatorBundleImageCmd.MarkFlagsMutuallyExclusive("commit", "tag")
}

func runGetOperatorBundleImage(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
	ctx := cmd.Context()
	// Get flag values
	org, _ := cmd.Flags().GetString("org")
	repo, _ := cmd.Flags().GetString("repo")
	tag, _ := cmd.Flags().GetString("tag")
	commit, _ := cmd.Flags().GetString("commit")
	applicationPrefix, _ := cmd.Flags().GetString("application-prefix")

	// Get the custom snapshot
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

	snapshotName := snapshot.Metadata.Name
	operatorBundleImage, err := snapshot.GetOperatorBundleImage()
	if err != nil {
		return nil, fmt.Errorf("failed to get operator bundle image: %w", err)
	}

	return OperatorBundleImageOutput{
		ApplicationPrefix:   applicationPrefix,
		Organization:        org,
		Repository:          repo,
		Tag:                 tag,
		Commit:              commit,
		Snapshot:            snapshotName,
		OperatorBundleImage: operatorBundleImage,
	}, nil
}
