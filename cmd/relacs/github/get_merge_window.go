package github

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/github"
)

type GetMergeWindowOutput struct {
	ProductStream konflux.ProductStream `json:"product-stream" yaml:"product-stream"`
	Status        string                `json:"status" yaml:"status"`
}

func (o GetMergeWindowOutput) String() string {
	return fmt.Sprintf("%s: %s", o.ProductStream.String(), o.Status)
}

var getMergeWindowCmd = &cobra.Command{
	Use:   "get-merge-window",
	Short: "Get the merge window status for a given product stream",
	Long:  `Get the merge window status for a given product stream`,
	RunE:  common.RunCommand(RunGetMergeWindow),
}

func init() {
	getMergeWindowCmd.Flags().String("org", config.GitHubOrganization, "GitHub organization (optional)")
	getMergeWindowCmd.Flags().String("repo", config.MainGitHubRepository, "GitHub repository (optional)")
	getMergeWindowCmd.Flags().String("product-stream", "", "Product stream (required)")

	//nolint:errcheck
	getMergeWindowCmd.MarkFlagRequired("product-stream")
}

// RunGetMergeWindow is the main function of this command and exported for testing purposes.
func RunGetMergeWindow(cmd *cobra.Command, _ []string, c *client.Client) (any, error) {
	ctx := cmd.Context()
	org, _ := cmd.Flags().GetString("org")
	repo, _ := cmd.Flags().GetString("repo")
	productStreamInput, _ := cmd.Flags().GetString("product-stream")

	productStream, err := konflux.NewProductStream(productStreamInput)
	if err != nil {
		return nil, err
	}

	mergeWindowStatus, err := github.GetMergeWindowStatus(ctx, c, org, repo, productStream)
	if err != nil {
		return nil, err
	}

	return GetMergeWindowOutput{
		ProductStream: productStream,
		Status:        mergeWindowStatus,
	}, nil
}
