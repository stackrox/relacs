package konflux

import (
	"bytes"
	"fmt"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/konflux"
)

type FBCImagesOutput struct {
	Commit string             `json:"commit" yaml:"commit"`
	Images []konflux.FBCImage `json:"images" yaml:"images"`
}

func (o FBCImagesOutput) String() string {
	output := fmt.Sprintf("Commit: %s\n", o.Commit)
	output += fmt.Sprintln("FBC images:")
	output += renderFBCImagesTable(o.Images)
	return output
}

func renderFBCImagesTable(images []konflux.FBCImage) string {
	if len(images) == 0 {
		return "  No FBC images found."
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithHeader([]string{"Component", "Status", "Image"}))

	for _, image := range images {
		imageRef := ""
		if image.ImageURL != "" {
			imageRef = image.ImageURL + "@" + image.Digest
		}
		row := []string{image.Component, image.Status, imageRef}
		//nolint:errcheck
		table.Append(row)
	}

	//nolint:errcheck
	table.Render()
	return buf.String()
}

var listFBCImagesCmd = &cobra.Command{
	Use:   "list-fbc-images",
	Short: "List the FBC images built for an operator-index commit",
	Long: `Retrieve the operator index (FBC) images built for a commit of the
operator-index repository, showing the latest pipeline run per OCP version
component with its status, image tag and digest`,
	RunE: common.RunCommand(RunListFBCImages),
}

func init() {
	listFBCImagesCmd.Flags().String("commit", "", "Full-length commit SHA (required)")

	//nolint:errcheck
	listFBCImagesCmd.MarkFlagRequired("commit")
}

// RunListFBCImages is the main function of this command and exported for testing purposes.
func RunListFBCImages(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
	commit, _ := cmd.Flags().GetString("commit")

	images, err := konflux.ListFBCImages(cmd.Context(), c, commit)
	if err != nil {
		return nil, fmt.Errorf("failed to list FBC images: %w", err)
	}

	return FBCImagesOutput{
		Commit: commit,
		Images: images,
	}, nil
}
