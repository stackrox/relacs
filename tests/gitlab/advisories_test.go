package gitlab

import (
	"testing"

	"github.com/h2non/gock"
	gl "github.com/stackrox/relacs/pkg/client/gitlab"
	"github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/tests/helpers"
	"github.com/stretchr/testify/suite"
)

func TestAdvisoriesTestSuite(t *testing.T) {
	suite.Run(t, new(AdvisoriesTestSuite))
}

type AdvisoriesTestSuite struct {
	suite.Suite
}

func (s *AdvisoriesTestSuite) TearDownTest() {
	helpers.TearDownGock()
}

func (s *AdvisoriesTestSuite) testRelease() konflux.Release {
	return konflux.Release{
		Status: &konflux.ReleaseStatus{
			Artifacts: konflux.ReleaseArtifacts{
				Advisory: konflux.ReleaseAdvisory{
					InternalURL: helpers.GitLabAdvisoryWebURL,
				},
			},
		},
	}
}

func (s *AdvisoriesTestSuite) TestGetAdvisoryFromRelease() {
	advisoryYAML := `metadata:
  name: rh-acs-tenant-107740
spec:
  content:
    images:
      - component: acs-operator-bundle-107740
        containerImage: quay.io/rhacs-eng/acs-operator-bundle:107740
`
	helpers.MockGitLabAdvisoryRawFile(advisoryYAML)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	advisory, err := konflux.GetAdvisoryFromRelease(testClient.GetGitlab(), s.testRelease())

	s.NoError(err)
	s.Require().Len(advisory.Spec.Content.Images, 1)
	s.Equal("acs-operator-bundle-107740", advisory.Spec.Content.Images[0].Component)
	s.Equal("quay.io/rhacs-eng/acs-operator-bundle:107740", advisory.Spec.Content.Images[0].ContainerImage)
	// The mock matches the URL-encoded API path, the ref query parameter and
	// the Bearer authorization header, so this also verifies the web to API
	// URL conversion and the authentication.
	s.True(gock.IsDone())
}

func (s *AdvisoriesTestSuite) TestGetAdvisoryFromRelease_NotFound() {
	helpers.MockGitLabAdvisoryRawFileError(404)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	_, err = konflux.GetAdvisoryFromRelease(testClient.GetGitlab(), s.testRelease())

	s.Error(err)
	s.Contains(err.Error(), "404")
	s.True(gock.IsDone())
}

func (s *AdvisoriesTestSuite) TestGetAdvisoryFromRelease_Unauthorized() {
	helpers.MockGitLabAdvisoryRawFileError(401)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	_, err = konflux.GetAdvisoryFromRelease(testClient.GetGitlab(), s.testRelease())

	s.Error(err)
	s.Contains(err.Error(), "GITLAB_TOKEN may be invalid or expired")
	s.True(gock.IsDone())
}

func (s *AdvisoriesTestSuite) TestGetRawFile_MissingToken() {
	s.T().Setenv("GITLAB_TOKEN", "")

	client := gl.NewClient()

	_, err := client.GetRawFile(helpers.GitLabAdvisoryWebURL)

	s.Error(err)
	s.Contains(err.Error(), "GITLAB_TOKEN environment variable is required")
}

func (s *AdvisoriesTestSuite) TestGetRawFile_InvalidWebURL() {
	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	for _, url := range []string{
		"://invalid",
		"https://gitlab.cee.redhat.com/releng/advisories",
		"https://gitlab.cee.redhat.com/releng/advisories/-/raw/main",
	} {
		_, err := testClient.GetGitlab().GetRawFile(url)
		s.Error(err, "expected error for URL %s", url)
	}
}
