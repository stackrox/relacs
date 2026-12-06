package github

import (
	"testing"

	"github.com/h2non/gock"
	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/cmd/relacs/github"
	"github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/tests/helpers"
	"github.com/stretchr/testify/suite"
)

func TestListMergeWindowsTestSuite(t *testing.T) {
	suite.Run(t, new(ListMergeWindowsTestSuite))
}

type ListMergeWindowsTestSuite struct {
	suite.Suite
}

func (s *ListMergeWindowsTestSuite) TearDownTest() {
	helpers.TearDownGock()
}

func (s *ListMergeWindowsTestSuite) createCommand(org, repo string) *cobra.Command {
	cmd := helpers.NewMockCommand()
	s.Require().NoError(helpers.SetFlag(cmd, "org", org))
	s.Require().NoError(helpers.SetFlag(cmd, "repo", repo))
	return cmd
}

// mockApplications mocks the Konflux application list on both the live K8s
// API server and KubeArchive. Both sources return the same UIDs so that the
// merged result contains each application exactly once.
func (s *ListMergeWindowsTestSuite) mockApplications(appNames ...string) {
	items := make([]map[string]interface{}, 0, len(appNames))
	for _, name := range appNames {
		items = append(items, map[string]interface{}{
			"metadata": map[string]interface{}{
				"name": name,
				"uid":  name,
			},
		})
	}
	response := map[string]interface{}{"items": items}
	helpers.MockK8sApplications(response)
	helpers.MockKubearchiveApplications(response)
}

func (s *ListMergeWindowsTestSuite) mustParseProductStream(version string) konflux.ProductStream {
	ps, err := konflux.NewProductStream(version)
	s.Require().NoError(err)
	return ps
}

func (s *ListMergeWindowsTestSuite) verifyListMergeWindowsOutput(
	output any,
	expectedStreams []konflux.ProductStream,
	expectedStatuses map[konflux.ProductStream]string,
) {
	listOutput, ok := output.(github.ListMergeWindowsOutput)
	s.True(ok, "Output should be of type ListMergeWindowsOutput")
	s.Equal(expectedStreams, listOutput.SupportedProductStreams)
	s.Equal(expectedStatuses, listOutput.MergeWindowStatuses)
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_MultipleSupportedVersions() {
	org := "stackrox"
	repo := "stackrox"

	s.mockApplications("acs-4-4", "acs-4-5", "acs-4-6", "acs-4-7", "other-app")

	helpers.MockMergeWindowFile(org, repo, "4.4", "CLOSED")
	helpers.MockMergeWindowFile(org, repo, "4.5", "OPEN")
	helpers.MockMergeWindowFile(org, repo, "4.6", "CLOSED")
	helpers.MockMergeWindowFile(org, repo, "4.7", "OPEN")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{
			s.mustParseProductStream("4.4"),
			s.mustParseProductStream("4.5"),
			s.mustParseProductStream("4.6"),
			s.mustParseProductStream("4.7"),
		},
		map[konflux.ProductStream]string{
			s.mustParseProductStream("4.4"): "CLOSED",
			s.mustParseProductStream("4.5"): "OPEN",
			s.mustParseProductStream("4.6"): "CLOSED",
			s.mustParseProductStream("4.7"): "OPEN",
		})
	s.True(gock.IsDone())
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_SingleVersion() {
	org := "stackrox"
	repo := "stackrox"

	s.mockApplications("acs-4-6")
	helpers.MockMergeWindowFile(org, repo, "4.6", "OPEN")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{s.mustParseProductStream("4.6")},
		map[konflux.ProductStream]string{
			s.mustParseProductStream("4.6"): "OPEN",
		})
	s.True(gock.IsDone())
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_NoApplications() {
	org := "stackrox"
	repo := "stackrox"

	s.mockApplications("other-app", "another-app")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{},
		map[konflux.ProductStream]string{})
	s.True(gock.IsDone())
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_MergeWindowFileNotFound_ReturnsUnknown() {
	org := "stackrox"
	repo := "stackrox"

	s.mockApplications("acs-4-6")
	helpers.MockMergeWindowFileNotFound(org, repo, "4.6")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{s.mustParseProductStream("4.6")},
		map[konflux.ProductStream]string{
			s.mustParseProductStream("4.6"): "UNKNOWN",
		})
	s.True(gock.IsDone())
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_MixedStatuses() {
	org := "stackrox"
	repo := "stackrox"

	s.mockApplications("acs-4-5", "acs-4-6", "acs-4-7")
	helpers.MockMergeWindowFile(org, repo, "4.5", "CLOSED")
	helpers.MockMergeWindowFile(org, repo, "4.6", "OPEN")
	helpers.MockMergeWindowFile(org, repo, "4.7", "CLOSED")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{
			s.mustParseProductStream("4.5"),
			s.mustParseProductStream("4.6"),
			s.mustParseProductStream("4.7"),
		},
		map[konflux.ProductStream]string{
			s.mustParseProductStream("4.5"): "CLOSED",
			s.mustParseProductStream("4.6"): "OPEN",
			s.mustParseProductStream("4.7"): "CLOSED",
		})
	s.True(gock.IsDone())
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_FiltersByApplicationPattern() {
	org := "stackrox"
	repo := "stackrox"

	s.mockApplications(
		"acs-4-6",
		"acs-4-5",
		"acs-5-0",
		"acs",
		"acs-scanner",
		"other-4-6",
		"acs-4-6-test",
	)
	helpers.MockMergeWindowFile(org, repo, "4.5", "CLOSED")
	helpers.MockMergeWindowFile(org, repo, "4.6", "OPEN")
	helpers.MockMergeWindowFile(org, repo, "5.0", "OPEN")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{
			s.mustParseProductStream("4.5"),
			s.mustParseProductStream("4.6"),
			s.mustParseProductStream("5.0"),
		},
		map[konflux.ProductStream]string{
			s.mustParseProductStream("4.5"): "CLOSED",
			s.mustParseProductStream("4.6"): "OPEN",
			s.mustParseProductStream("5.0"): "OPEN",
		})
	s.True(gock.IsDone())
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_VersionSorting() {
	org := "stackrox"
	repo := "stackrox"

	s.mockApplications("acs-4-10", "acs-5-0", "acs-4-5", "acs-4-9", "acs-3-74")
	helpers.MockMergeWindowFile(org, repo, "3.74", "CLOSED")
	helpers.MockMergeWindowFile(org, repo, "4.5", "OPEN")
	helpers.MockMergeWindowFile(org, repo, "4.9", "OPEN")
	helpers.MockMergeWindowFile(org, repo, "4.10", "OPEN")
	helpers.MockMergeWindowFile(org, repo, "5.0", "OPEN")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{
			s.mustParseProductStream("3.74"),
			s.mustParseProductStream("4.5"),
			s.mustParseProductStream("4.9"),
			s.mustParseProductStream("4.10"),
			s.mustParseProductStream("5.0"),
		},
		map[konflux.ProductStream]string{
			s.mustParseProductStream("3.74"): "CLOSED",
			s.mustParseProductStream("4.5"):  "OPEN",
			s.mustParseProductStream("4.9"):  "OPEN",
			s.mustParseProductStream("4.10"): "OPEN",
			s.mustParseProductStream("5.0"):  "OPEN",
		})
	s.True(gock.IsDone())
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_SomeMissingFiles() {
	org := "stackrox"
	repo := "stackrox"

	s.mockApplications("acs-4-5", "acs-4-6", "acs-5-0")
	helpers.MockMergeWindowFile(org, repo, "4.5", "CLOSED")
	helpers.MockMergeWindowFileNotFound(org, repo, "4.6")
	helpers.MockMergeWindowFile(org, repo, "5.0", "OPEN")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{
			s.mustParseProductStream("4.5"),
			s.mustParseProductStream("4.6"),
			s.mustParseProductStream("5.0"),
		},
		map[konflux.ProductStream]string{
			s.mustParseProductStream("4.5"): "CLOSED",
			s.mustParseProductStream("4.6"): "UNKNOWN",
			s.mustParseProductStream("5.0"): "OPEN",
		})
	s.True(gock.IsDone())
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_CustomOrgRepo() {
	org := "custom-org"
	repo := "custom-repo"

	s.mockApplications("acs-1-0")
	helpers.MockMergeWindowFile(org, repo, "1.0", "OPEN")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{s.mustParseProductStream("1.0")},
		map[konflux.ProductStream]string{
			s.mustParseProductStream("1.0"): "OPEN",
		})
	s.True(gock.IsDone())
}

func (s *ListMergeWindowsTestSuite) TestListMergeWindows_AllUnknown() {
	org := "stackrox"
	repo := "stackrox"

	s.mockApplications("acs-4-5", "acs-4-6")
	helpers.MockMergeWindowFileNotFound(org, repo, "4.5")
	helpers.MockMergeWindowFileNotFound(org, repo, "4.6")

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := s.createCommand(org, repo)

	output, err := github.RunListMergeWindows(cmd, []string{}, testClient)

	s.NoError(err)
	s.NotNil(output)
	s.verifyListMergeWindowsOutput(output,
		[]konflux.ProductStream{
			s.mustParseProductStream("4.5"),
			s.mustParseProductStream("4.6"),
		},
		map[konflux.ProductStream]string{
			s.mustParseProductStream("4.5"): "UNKNOWN",
			s.mustParseProductStream("4.6"): "UNKNOWN",
		})
	s.True(gock.IsDone())
}
