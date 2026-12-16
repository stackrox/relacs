package konflux

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	"github.com/stackrox/relacs/pkg/config"
	relacskonflux "github.com/stackrox/relacs/pkg/konflux"
	"github.com/stackrox/relacs/tests/helpers"
	"github.com/stretchr/testify/suite"
)

const (
	generateFbcTestSHA         = "0123456789abcdef0123456789abcdef01234567"
	generateFbcTestOrg         = "stackrox"
	generateFbcTestRepo        = "operator-index"
	generateFbcTestAuthor      = "test-user"
	generateFbcTestSnapshotSHA = "pac.test.appstudio.openshift.io/sha=" + generateFbcTestSHA
)

func TestGenerateFbcReleasesTestSuite(t *testing.T) {
	suite.Run(t, new(GenerateFbcReleasesTestSuite))
}

type GenerateFbcReleasesTestSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *GenerateFbcReleasesTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *GenerateFbcReleasesTestSuite) TearDownTest() {
	helpers.TearDownGock()
}

func fbcSnapshotJSON(name, component string) map[string]interface{} {
	return map[string]interface{}{
		"metadata": map[string]interface{}{
			"name":              name,
			"uid":               "uid-" + name,
			"creationTimestamp": "2026-12-15T10:00:00Z",
			"labels": map[string]interface{}{
				"appstudio.openshift.io/application": "acs-" + component,
			},
		},
		"spec": map[string]interface{}{
			"components": []map[string]interface{}{
				{
					"name":           component,
					"containerImage": "quay.io/example/" + component,
				},
			},
		},
	}
}

func fbcComponentJSON(name string) map[string]interface{} {
	return map[string]interface{}{
		"metadata": map[string]interface{}{
			"name": name,
			"uid":  "uid-" + name,
		},
	}
}

func (s *GenerateFbcReleasesTestSuite) mockComponents(names []string) {
	items := make([]map[string]interface{}, 0, len(names))
	for _, name := range names {
		items = append(items, fbcComponentJSON(name))
	}
	response := map[string]interface{}{"items": items}

	helpers.MockQueryResources(helpers.TestK8sAPIServerURL, "appstudio.redhat.com", "v1alpha1", "components", config.KonfluxTenant, "", response)
}

func (s *GenerateFbcReleasesTestSuite) mockSnapshots(labels string, snapshots ...map[string]interface{}) {
	response := map[string]interface{}{"items": snapshots}
	helpers.MockK8sSnapshots(labels, response)
	helpers.MockKubearchiveSnapshots(labels, response)
}

func (s *GenerateFbcReleasesTestSuite) generateFbcReleases(opts relacskonflux.GenerateFbcReleasesOptions) ([]relacskonflux.FbcRelease, error) {
	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	return relacskonflux.GenerateFbcReleases(s.ctx, testClient, opts)
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_Stage() {
	helpers.MockGitCommitBySHA(generateFbcTestOrg, generateFbcTestRepo, generateFbcTestSHA, generateFbcTestSHA)
	s.mockComponents([]string{"operator-index-ocp-v4-14", "operator-index-ocp-v4-15", "some-other-component"})
	s.mockSnapshots(generateFbcTestSnapshotSHA,
		fbcSnapshotJSON("operator-index-ocp-v4-14-snapshot-abcde", "operator-index-ocp-v4-14"),
		fbcSnapshotJSON("operator-index-ocp-v4-15-snapshot-fghij", "operator-index-ocp-v4-15"),
	)
	helpers.MockSelfSubjectReview(helpers.TestK8sAPIServerURL, generateFbcTestAuthor)

	releases, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "stage",
		Commit:      generateFbcTestSHA,
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.NoError(err)
	s.Len(releases, 2)
	s.True(gock.IsDone())

	byPlan := map[string]relacskonflux.FbcRelease{}
	for _, release := range releases {
		byPlan[release.Spec.ReleasePlan] = release
	}
	s.Contains(byPlan, "acs-operator-index-stage-ocp-v4-14")
	s.Contains(byPlan, "acs-operator-index-stage-ocp-v4-15")
	s.Equal("operator-index-ocp-v4-14-snapshot-abcde", byPlan["acs-operator-index-stage-ocp-v4-14"].Spec.Snapshot)
	s.Equal("operator-index-ocp-v4-15-snapshot-fghij", byPlan["acs-operator-index-stage-ocp-v4-15"].Spec.Snapshot)
	s.Equal("acs-fbc-stage-v4-14-0123456", byPlan["acs-operator-index-stage-ocp-v4-14"].Metadata.Name)
	s.Equal("acs-fbc-stage-v4-15-0123456", byPlan["acs-operator-index-stage-ocp-v4-15"].Metadata.Name)
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_ProdOnMaster() {
	helpers.MockGitCommitBySHA(generateFbcTestOrg, generateFbcTestRepo, generateFbcTestSHA, generateFbcTestSHA)
	helpers.MockCompareCommits(generateFbcTestOrg, generateFbcTestRepo, "master", generateFbcTestSHA, "behind")
	s.mockComponents([]string{"operator-index-ocp-v4-14"})
	s.mockSnapshots(generateFbcTestSnapshotSHA,
		fbcSnapshotJSON("operator-index-ocp-v4-14-snapshot-abcde", "operator-index-ocp-v4-14"),
	)
	helpers.MockSelfSubjectReview(helpers.TestK8sAPIServerURL, generateFbcTestAuthor)

	releases, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "prod",
		Commit:      generateFbcTestSHA,
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.NoError(err)
	s.Len(releases, 1)
	s.True(gock.IsDone())
	s.Equal("acs-operator-index-prod-ocp-v4-14", releases[0].Spec.ReleasePlan)
	s.Equal("acs-fbc-prod-v4-14-0123456", releases[0].Metadata.Name)
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_ProdNotOnMaster() {
	helpers.MockGitCommitBySHA(generateFbcTestOrg, generateFbcTestRepo, generateFbcTestSHA, generateFbcTestSHA)
	helpers.MockCompareCommits(generateFbcTestOrg, generateFbcTestRepo, "master", generateFbcTestSHA, "ahead")

	_, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "prod",
		Commit:      generateFbcTestSHA,
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "not on the master branch")
	s.True(gock.IsDone())
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_MissingSnapshot() {
	helpers.MockGitCommitBySHA(generateFbcTestOrg, generateFbcTestRepo, generateFbcTestSHA, generateFbcTestSHA)
	s.mockComponents([]string{"operator-index-ocp-v4-14", "operator-index-ocp-v4-15"})
	s.mockSnapshots(generateFbcTestSnapshotSHA,
		fbcSnapshotJSON("operator-index-ocp-v4-14-snapshot-abcde", "operator-index-ocp-v4-14"),
	)

	_, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "stage",
		Commit:      generateFbcTestSHA,
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "operator-index-ocp-v4-15")
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_ExcludesSnapshotCopies() {
	helpers.MockGitCommitBySHA(generateFbcTestOrg, generateFbcTestRepo, generateFbcTestSHA, generateFbcTestSHA)
	s.mockComponents([]string{"operator-index-ocp-v4-14"})
	original := fbcSnapshotJSON("operator-index-ocp-v4-14-snapshot-original", "operator-index-ocp-v4-14")
	copySnapshot := fbcSnapshotJSON("operator-index-ocp-v4-14-snapshot-copy", "operator-index-ocp-v4-14")
	copySnapshot["metadata"].(map[string]interface{})["annotations"] = map[string]interface{}{
		"acs.redhat.com/original-snapshot-name": "operator-index-ocp-v4-14-snapshot-original",
	}
	s.mockSnapshots(generateFbcTestSnapshotSHA, original, copySnapshot)
	helpers.MockSelfSubjectReview(helpers.TestK8sAPIServerURL, generateFbcTestAuthor)

	releases, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "stage",
		Commit:      generateFbcTestSHA,
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.NoError(err)
	s.Len(releases, 1)
	s.True(gock.IsDone())
	s.Equal("operator-index-ocp-v4-14-snapshot-original", releases[0].Spec.Snapshot)
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_InvalidEnvironment() {
	_, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "dev",
		Commit:      generateFbcTestSHA,
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "invalid environment")
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_CommitNotFullLength() {
	_, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "stage",
		Commit:      "abc123",
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "full-length commit SHA")
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_IgnoresArchivedComponents() {
	helpers.MockGitCommitBySHA(generateFbcTestOrg, generateFbcTestRepo, generateFbcTestSHA, generateFbcTestSHA)
	s.mockComponents([]string{"operator-index-ocp-v4-14"})
	helpers.MockQueryResources(config.KubearchiveAPIURL, "appstudio.redhat.com", "v1alpha1", "components", config.KonfluxTenant, "", map[string]interface{}{
		"items": []map[string]interface{}{fbcComponentJSON("operator-index-ocp-v4-99")},
	})
	s.mockSnapshots(generateFbcTestSnapshotSHA,
		fbcSnapshotJSON("operator-index-ocp-v4-14-snapshot-abcde", "operator-index-ocp-v4-14"),
	)
	helpers.MockSelfSubjectReview(helpers.TestK8sAPIServerURL, generateFbcTestAuthor)

	releases, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "stage",
		Commit:      generateFbcTestSHA,
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.NoError(err)
	s.Len(releases, 1)
	s.Equal("operator-index-ocp-v4-14-snapshot-abcde", releases[0].Spec.Snapshot)
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_ComponentsQueryFailure() {
	helpers.MockGitCommitBySHA(generateFbcTestOrg, generateFbcTestRepo, generateFbcTestSHA, generateFbcTestSHA)
	helpers.MockQueryResourcesAuthFailure(helpers.TestK8sAPIServerURL, "appstudio.redhat.com", "v1alpha1", "components", config.KonfluxTenant)

	_, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "stage",
		Commit:      generateFbcTestSHA,
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "failed to list components")
}

func (s *GenerateFbcReleasesTestSuite) TestGenerateFbcReleases_UnexpectedSnapshot() {
	helpers.MockGitCommitBySHA(generateFbcTestOrg, generateFbcTestRepo, generateFbcTestSHA, generateFbcTestSHA)
	s.mockComponents([]string{"operator-index-ocp-v4-14"})
	s.mockSnapshots(generateFbcTestSnapshotSHA,
		fbcSnapshotJSON("operator-index-ocp-v4-14-snapshot-abcde", "operator-index-ocp-v4-14"),
		fbcSnapshotJSON("operator-index-ocp-v4-99-snapshot-xyz", "operator-index-ocp-v4-99"),
	)

	_, err := s.generateFbcReleases(relacskonflux.GenerateFbcReleasesOptions{
		Environment: "stage",
		Commit:      generateFbcTestSHA,
		Org:         generateFbcTestOrg,
		Repo:        generateFbcTestRepo,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "operator-index-ocp-v4-99")
}
