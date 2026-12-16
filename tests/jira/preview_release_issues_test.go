package jira

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/h2non/gock"
	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/common"
	"github.com/stackrox/relacs/cmd/relacs/konflux"
	jiraclient "github.com/stackrox/relacs/pkg/client/jira"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/tests/helpers"
	"github.com/stretchr/testify/suite"
)

const previewTestTag = "4.11.0"

func TestPreviewReleaseIssuesTestSuite(t *testing.T) {
	suite.Run(t, new(PreviewReleaseIssuesTestSuite))
}

type PreviewReleaseIssuesTestSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *PreviewReleaseIssuesTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *PreviewReleaseIssuesTestSuite) TearDownTest() {
	helpers.TearDownGock()
}

func (s *PreviewReleaseIssuesTestSuite) TestBuildReleaseDataJQL() {
	jql := jiraclient.BuildReleaseDataJQL(previewTestTag)

	s.Contains(jql, "project = 'Red Hat Advanced Cluster Security'")
	s.Contains(jql, "fixVersion = "+previewTestTag)
}

func (s *PreviewReleaseIssuesTestSuite) TestReleaseDataSearchURL() {
	searchURL := jiraclient.ReleaseDataSearchURL(previewTestTag)

	s.True(strings.HasPrefix(searchURL, "https://redhat.atlassian.net/issues?jql="))
	encoded := strings.TrimPrefix(searchURL, "https://redhat.atlassian.net/issues?jql=")
	decoded, err := url.QueryUnescape(encoded)
	s.Require().NoError(err)
	s.Equal(jiraclient.BuildReleaseDataJQL(previewTestTag), decoded)
}

func (s *PreviewReleaseIssuesTestSuite) TestRunPreviewReleaseIssues_Text() {
	helpers.MockJiraTokenValid()
	helpers.MockJiraSearchIssues(jiraclient.BuildReleaseDataJQL(previewTestTag), []string{"ROX-123", "ROX-456"})

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand("text")

	output, err := konflux.RunPreviewReleaseIssues(cmd, []string{}, testClient)

	s.NoError(err)
	preview, ok := output.(konflux.PreviewReleaseIssuesOutput)
	s.Require().True(ok)
	s.Equal(previewTestTag, preview.Tag)
	s.Empty(preview.Query)
	s.Empty(preview.SearchURL)
	s.Require().Len(preview.Issues, 2)
	s.Equal("ROX-123", preview.Issues[0].Key)
	s.Equal("Summary of ROX-123", preview.Issues[0].Summary)
	s.Equal("https://redhat.atlassian.net/browse/ROX-123", preview.Issues[0].URL)
	s.Equal("ROX-456", preview.Issues[1].Key)
	s.True(gock.IsDone())
}

func (s *PreviewReleaseIssuesTestSuite) TestPreviewReleaseIssuesOutput_StringCropsSummary() {
	preview := konflux.PreviewReleaseIssuesOutput{
		Tag: previewTestTag,
		Issues: []konflux.PreviewIssue{
			{Key: "ROX-1", Summary: strings.Repeat("ä", 150), URL: "https://redhat.atlassian.net/browse/ROX-1"},
			{Key: "ROX-2", Summary: "short summary", URL: "https://redhat.atlassian.net/browse/ROX-2"},
		},
	}

	rendered := preview.String()

	s.Contains(rendered, strings.Repeat("ä", 97)+"...")
	s.NotContains(rendered, strings.Repeat("ä", 98))
	s.Contains(rendered, "short summary")
	s.Contains(rendered, "https://redhat.atlassian.net/browse/ROX-2")
}

func (s *PreviewReleaseIssuesTestSuite) TestRunPreviewReleaseIssues_Query() {
	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand("query")

	output, err := konflux.RunPreviewReleaseIssues(cmd, []string{}, testClient)

	s.NoError(err)
	s.Equal(common.RawOutput(jiraclient.BuildReleaseDataJQL(previewTestTag)), output)
	// The query mode must not query Jira at all.
	s.True(gock.IsDone())
}

func (s *PreviewReleaseIssuesTestSuite) TestRunPreviewReleaseIssues_RCTagQueriesPlainVersion() {
	helpers.MockJiraTokenValid()
	// The mock only matches the JQL built from "4.11.0", so a matching request
	// proves the rc suffix was stripped from the fixVersion.
	helpers.MockJiraSearchIssues(jiraclient.BuildReleaseDataJQL(previewTestTag), []string{"ROX-123"})

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := helpers.NewMockCommand()
	s.Require().NoError(helpers.SetFlag(cmd, "tag", previewTestTag+"-rc.2"))
	s.Require().NoError(helpers.SetFlag(cmd, "output", "text"))

	output, err := konflux.RunPreviewReleaseIssues(cmd, []string{}, testClient)

	s.NoError(err)
	preview, ok := output.(konflux.PreviewReleaseIssuesOutput)
	s.Require().True(ok)
	s.Equal(previewTestTag+"-rc.2", preview.Tag)
	s.Require().Len(preview.Issues, 1)
	s.True(gock.IsDone())
}

func (s *PreviewReleaseIssuesTestSuite) TestRunPreviewReleaseIssues_QueryStripsRCSuffix() {
	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := helpers.NewMockCommand()
	s.Require().NoError(helpers.SetFlag(cmd, "tag", previewTestTag+"-rc.2"))
	s.Require().NoError(helpers.SetFlag(cmd, "output", "query"))

	output, err := konflux.RunPreviewReleaseIssues(cmd, []string{}, testClient)

	s.NoError(err)
	s.Equal(common.RawOutput(jiraclient.BuildReleaseDataJQL(previewTestTag)), output)
	s.True(gock.IsDone())
}

func (s *PreviewReleaseIssuesTestSuite) TestRunPreviewReleaseIssues_InvalidTag() {
	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := helpers.NewMockCommand()
	s.Require().NoError(helpers.SetFlag(cmd, "tag", "not-a-version"))
	s.Require().NoError(helpers.SetFlag(cmd, "output", "text"))

	_, err = konflux.RunPreviewReleaseIssues(cmd, []string{}, testClient)

	s.Require().Error(err)
	s.Contains(err.Error(), "invalid tag")
	s.True(gock.IsDone())
}

func (s *PreviewReleaseIssuesTestSuite) TestFetchReleaseIssues_MultiplePages() {
	helpers.MockJiraTokenValid()
	helpers.MockJiraSearchIssues(jiraclient.BuildReleaseDataJQL(previewTestTag),
		[]string{"ROX-123", "ROX-456"},
		[]string{"ROX-789"},
	)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	issues, err := testClient.GetJira().FetchReleaseIssues(previewTestTag)

	s.NoError(err)
	s.Require().Len(issues, 3)
	s.Equal("ROX-123", issues[0].Key)
	s.Equal("ROX-456", issues[1].Key)
	s.Equal("ROX-789", issues[2].Key)
	s.True(gock.IsDone())
}

func (s *PreviewReleaseIssuesTestSuite) TestFetchReleaseIssues_EmptyPageContinues() {
	helpers.MockJiraTokenValid()
	// An empty page with a next token must not end the search.
	helpers.MockJiraSearchIssues(jiraclient.BuildReleaseDataJQL(previewTestTag),
		[]string{"ROX-123"},
		[]string{},
		[]string{"ROX-456"},
	)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	issues, err := testClient.GetJira().FetchReleaseIssues(previewTestTag)

	s.NoError(err)
	s.Require().Len(issues, 2)
	s.Equal("ROX-123", issues[0].Key)
	s.Equal("ROX-456", issues[1].Key)
	s.True(gock.IsDone())
}

func (s *PreviewReleaseIssuesTestSuite) TestFetchReleaseIssues_RepeatedPageToken() {
	helpers.MockJiraTokenValid()
	jql := jiraclient.BuildReleaseDataJQL(previewTestTag)

	// The second page returns the same token again; the loop must error
	// instead of fetching the same page forever.
	gock.New(config.JiraBaseURL).
		Get("/rest/api/3/search/jql").
		MatchParam("jql", regexp.QuoteMeta(jql)).
		MatchParam("nextPageToken", "stuck-token").
		Reply(200).
		JSON(map[string]interface{}{
			"issues":        []map[string]interface{}{{"key": "ROX-456"}},
			"isLast":        false,
			"nextPageToken": "stuck-token",
		})
	gock.New(config.JiraBaseURL).
		Get("/rest/api/3/search/jql").
		MatchParam("jql", regexp.QuoteMeta(jql)).
		Reply(200).
		JSON(map[string]interface{}{
			"issues":        []map[string]interface{}{{"key": "ROX-123"}},
			"isLast":        false,
			"nextPageToken": "stuck-token",
		})

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	_, err = testClient.GetJira().FetchReleaseIssues(previewTestTag)

	s.Require().Error(err)
	s.Contains(err.Error(), "same page token")
	s.True(gock.IsDone())
}

func (s *PreviewReleaseIssuesTestSuite) TestFetchReleaseIssues() {
	helpers.MockJiraTokenValid()
	helpers.MockJiraSearchIssues(jiraclient.BuildReleaseDataJQL(previewTestTag), []string{"ROX-123"})

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	issues, err := testClient.GetJira().FetchReleaseIssues(previewTestTag)

	s.NoError(err)
	s.Require().Len(issues, 1)
	s.Equal("ROX-123", issues[0].Key)
	s.True(gock.IsDone())
}

func (s *PreviewReleaseIssuesTestSuite) createCommand(outputFormat string) *cobra.Command {
	cmd := helpers.NewMockCommand()
	s.Require().NoError(helpers.SetFlag(cmd, "tag", previewTestTag))
	s.Require().NoError(helpers.SetFlag(cmd, "output", outputFormat))
	return cmd
}
