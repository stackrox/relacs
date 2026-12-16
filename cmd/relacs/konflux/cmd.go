package konflux

import (
	"github.com/spf13/cobra"
)

// KonfluxCmd represents the konflux command group
var KonfluxCmd = &cobra.Command{
	Use:   "konflux",
	Short: "Konflux-related utilities",
	Long:  `Commands for interacting with Konflux build system`,
}

func init() {
	KonfluxCmd.AddCommand(generateFbcReleasesCmd)
	KonfluxCmd.AddCommand(getCustomSnapshotCmd)
	KonfluxCmd.AddCommand(getOperatorBundleImageCmd)
	KonfluxCmd.AddCommand(getOperatorIndexImageCmd)
	KonfluxCmd.AddCommand(getReleaseCmd)
	KonfluxCmd.AddCommand(getReleasedOperatorBundleImageCmd)
	KonfluxCmd.AddCommand(listConformaRunsCmd)
	KonfluxCmd.AddCommand(listConformaViolationsCmd)
	KonfluxCmd.AddCommand(listFBCImagesCmd)
	KonfluxCmd.AddCommand(listPipelineRunsCmd)
	KonfluxCmd.AddCommand(listPipelineRunsForTagCmd)
	KonfluxCmd.AddCommand(listReleasesCmd)
	// TODO ROX-37182: consider merging the prepare-stage-release and prepare-stage-cdn-release commands
	KonfluxCmd.AddCommand(prepareStageCdnReleaseCmd)
	KonfluxCmd.AddCommand(prepareStageReleaseCmd)
	KonfluxCmd.AddCommand(previewReleaseIssuesCmd)
	KonfluxCmd.AddCommand(promoteCdnReleaseToProdCmd)
	KonfluxCmd.AddCommand(promoteReleaseToProdCmd)
}
