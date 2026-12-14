package konflux

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	jiraclient "github.com/stackrox/relacs/pkg/client/jira"
	"github.com/stackrox/relacs/pkg/utils"
)

type PreviewReleaseIssuesOutput struct {
	Tag       string         `json:"tag" yaml:"tag"`
	Query     string         `json:"query" yaml:"query"`
	SearchURL string         `json:"searchUrl" yaml:"searchUrl"`
	Issues    []PreviewIssue `json:"issues" yaml:"issues"`
}

type PreviewIssue struct {
	Key string `json:"key" yaml:"key"`
	URL string `json:"url" yaml:"url"`
}

func (p PreviewReleaseIssuesOutput) String() string {
	output := fmt.Sprintf("Tag: %s\n", p.Tag)
	output += fmt.Sprintf("Issues (%d):\n", len(p.Issues))
	for _, issue := range p.Issues {
		output += fmt.Sprintf("  %s %s\n", issue.Key, issue.URL)
	}
	return output
}

var previewReleaseIssuesCmd = &cobra.Command{
	Use:   "preview-release-issues",
	Short: "Preview the Jira issues included in a release",
	Long: `Preview the Jira issues that the release data JQL matches for a given fix version.

Output modes:
  - text, yaml, json: list the issue keys and links
  - browser: open the Jira search URL in the browser
  - query: print the JQL query`,
	RunE: common.RunCommand(RunPreviewReleaseIssues),
}

func init() {
	previewReleaseIssuesCmd.Flags().String("tag", "", "Fix version (required)")

	//nolint:errcheck
	previewReleaseIssuesCmd.MarkFlagRequired("tag")
}

// RunPreviewReleaseIssues is the main function of this command and exported for testing purposes.
func RunPreviewReleaseIssues(cmd *cobra.Command, args []string, c *client.Client) (any, error) {
	tag, _ := cmd.Flags().GetString("tag")
	outputFormat, err := common.GetOutputFormat(cmd)
	if err != nil {
		return nil, err
	}

	if _, err := utils.NewVersion(tag); err != nil {
		return nil, fmt.Errorf("invalid tag: %w", err)
	}

	switch outputFormat {
	case "query":
		return jiraclient.BuildReleaseDataJQL(tag), nil
	case "browser":
		if err := openBrowser(jiraclient.ReleaseDataSearchURL(tag)); err != nil {
			return nil, fmt.Errorf("failed to open browser: %w", err)
		}
		return nil, nil
	case "text", "json", "yaml":
	default:
		return nil, fmt.Errorf("unsupported output format: %s", outputFormat)
	}

	issues, err := c.GetJira().FetchReleaseIssues(tag)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch release issues: %w", err)
	}

	previewIssues := make([]PreviewIssue, 0, len(issues))
	for _, issue := range issues {
		previewIssues = append(previewIssues, PreviewIssue{
			Key: issue.Key,
			URL: jiraclient.IssueURL(issue.Key),
		})
	}

	return PreviewReleaseIssuesOutput{
		Tag:       tag,
		Query:     jiraclient.BuildReleaseDataJQL(tag),
		SearchURL: jiraclient.ReleaseDataSearchURL(tag),
		Issues:    previewIssues,
	}, nil
}

func openBrowser(url string) error {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", url)
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		command = exec.Command("xdg-open", url)
	}
	return command.Start()
}
