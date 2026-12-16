package konflux

import (
	"bytes"
	"fmt"
	"os/exec"
	"runtime"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/pkg/client"
	jiraclient "github.com/stackrox/relacs/pkg/client/jira"
	"github.com/stackrox/relacs/pkg/utils"
)

const summaryMaxLen = 100

type PreviewReleaseIssuesOutput struct {
	Tag       string         `json:"tag" yaml:"tag"`
	Query     string         `json:"query,omitempty" yaml:"query,omitempty"`
	SearchURL string         `json:"searchUrl,omitempty" yaml:"searchUrl,omitempty"`
	Issues    []PreviewIssue `json:"issues" yaml:"issues"`
}

type PreviewIssue struct {
	Key     string `json:"key" yaml:"key"`
	Summary string `json:"summary" yaml:"summary"`
	URL     string `json:"url" yaml:"url"`
}

func (p PreviewReleaseIssuesOutput) String() string {
	output := fmt.Sprintf("Tag: %s\n", p.Tag)
	output += fmt.Sprintf("Issues (%d):\n", len(p.Issues))
	output += renderPreviewIssuesTable(p.Issues)
	return output
}

func renderPreviewIssuesTable(issues []PreviewIssue) string {
	if len(issues) == 0 {
		return "  No issues found."
	}

	var buf bytes.Buffer
	table := tablewriter.NewTable(&buf, tablewriter.WithHeader([]string{"Key", "Summary", "Link"}))

	for _, issue := range issues {
		row := []string{issue.Key, cropSummary(issue.Summary), issue.URL}
		//nolint:errcheck
		table.Append(row)
	}

	//nolint:errcheck
	table.Render()
	return buf.String()
}

// cropSummary shortens a summary to summaryMaxLen runes, marking cuts with an ellipsis.
func cropSummary(summary string) string {
	runes := []rune(summary)
	if len(runes) <= summaryMaxLen {
		return summary
	}
	return string(runes[:summaryMaxLen-3]) + "..."
}

var previewReleaseIssuesCmd = &cobra.Command{
	Use:   "preview-release-issues",
	Short: "Preview the Jira issues included in a release",
	Long: `Preview the Jira issues that the release data JQL matches for a given fix version.

Output modes:
  - text, yaml, json: list the issue keys, summaries and links
  - browser: open the Jira search URL in the browser
  - query: print the JQL query`,
	RunE: common.RunCommand(RunPreviewReleaseIssues),
}

func init() {
	previewReleaseIssuesCmd.Flags().String("tag", "", "Fix version (required)")
	previewReleaseIssuesCmd.Flags().StringP("output", "o", "text", "Output format (browser|json|query|text|yaml)")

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

	version, err := utils.NewVersion(tag)
	if err != nil {
		return nil, fmt.Errorf("invalid tag: %w", err)
	}
	// Jira's fixVersion only knows major.minor.patch, without the rc suffix.
	fixVersion := version.String()

	switch outputFormat {
	case "query":
		return common.RawOutput(jiraclient.BuildReleaseDataJQL(fixVersion)), nil
	case "browser":
		if err := openBrowser(jiraclient.ReleaseDataSearchURL(fixVersion)); err != nil {
			return nil, fmt.Errorf("failed to open browser: %w", err)
		}
		return common.NoOutput{}, nil
	case "text", "json", "yaml":
	default:
		return nil, fmt.Errorf("unsupported output format: %s", outputFormat)
	}

	issues, err := c.GetJira().FetchReleaseIssues(fixVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch release issues: %w", err)
	}

	previewIssues := make([]PreviewIssue, 0, len(issues))
	for _, issue := range issues {
		previewIssues = append(previewIssues, PreviewIssue{
			Key:     issue.Key,
			Summary: issue.Fields.Summary,
			URL:     jiraclient.IssueURL(issue.Key),
		})
	}

	output := PreviewReleaseIssuesOutput{
		Tag:    tag,
		Issues: previewIssues,
	}
	// The query and search URL are only rendered in JSON output; in YAML they
	// dominate the document as long single-line quoted strings.
	if outputFormat == "json" {
		output.Query = jiraclient.BuildReleaseDataJQL(fixVersion)
		output.SearchURL = jiraclient.ReleaseDataSearchURL(fixVersion)
	}
	return output, nil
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
