package konflux

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	relacskonflux "github.com/stackrox/relacs/pkg/konflux"
	"github.com/stackrox/relacs/tests/helpers"
	"github.com/stretchr/testify/suite"
)

const listReleasesTestSHA = "0123456789abcdef0123456789abcdef01234567"

func TestListReleasesTestSuite(t *testing.T) {
	suite.Run(t, new(ListReleasesTestSuite))
}

type ListReleasesTestSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *ListReleasesTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *ListReleasesTestSuite) TearDownTest() {
	helpers.TearDownGock()
}

func (s *ListReleasesTestSuite) listReleases(opts relacskonflux.ListReleasesOptions) ([]relacskonflux.ReleaseResult, error) {
	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	return relacskonflux.ListReleases(s.ctx, testClient, opts)
}

func (s *ListReleasesTestSuite) TestListReleases_Tag() {
	tag := "4.10.0"
	helpers.MockLightweightTag(listPLRTestOrg, listPLRTestRepo, tag, listReleasesTestSHA)
	s.mockReleases("pac.test.appstudio.openshift.io/sha="+listReleasesTestSHA)

	results, err := s.listReleases(relacskonflux.ListReleasesOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Tag: tag,
	})

	s.NoError(err)
	s.Len(results, 1)
	s.Equal("acs-4-10--4-10-0--stage-1", results[0].Name)
	s.True(gock.IsDone())
}

func (s *ListReleasesTestSuite) TestListReleases_Commit() {
	helpers.MockGitCommitBySHA(listPLRTestOrg, listPLRTestRepo, listReleasesTestSHA, listReleasesTestSHA)
	s.mockReleases("pac.test.appstudio.openshift.io/sha=" + listReleasesTestSHA)

	results, err := s.listReleases(relacskonflux.ListReleasesOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Commit: listReleasesTestSHA,
	})

	s.NoError(err)
	s.Len(results, 1)
	s.Equal("acs-4-10--4-10-0--stage-1", results[0].Name)
	s.True(gock.IsDone())
}

func (s *ListReleasesTestSuite) TestListReleases_CommitNotFullLength() {
	_, err := s.listReleases(relacskonflux.ListReleasesOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Commit: "abc123",
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "full-length commit SHA")
	s.True(gock.IsDone())
}

func (s *ListReleasesTestSuite) TestListReleases_CommitNotFound() {
	helpers.MockGitCommitNotFound(listPLRTestOrg, listPLRTestRepo, listReleasesTestSHA)

	_, err := s.listReleases(relacskonflux.ListReleasesOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Commit: listReleasesTestSHA,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "failed to get commit")
	s.True(gock.IsDone())
}

// mockReleases mocks release queries for the given label selector on both the
// live cluster and KubeArchive.
func (s *ListReleasesTestSuite) mockReleases(labels string) {
	items := []map[string]interface{}{releaseFixture("acs-4-10--4-10-0--stage-1", "uid-1")}
	helpers.MockK8sReleases(labels, map[string]interface{}{"items": items})
	helpers.MockKubearchiveReleases(labels, map[string]interface{}{"items": []map[string]interface{}{}})
}

func releaseFixture(name, uid string) map[string]interface{} {
	return map[string]interface{}{
		"metadata": map[string]interface{}{
			"name":              name,
			"uid":               uid,
			"creationTimestamp": "2026-12-01T10:00:00Z",
			"labels": map[string]interface{}{
				"appstudio.openshift.io/application": "acs-4-10",
			},
		},
		"spec": map[string]interface{}{
			"releasePlan": "acs-stage-rp",
			"snapshot":    "snap-1",
		},
		"status": map[string]interface{}{
			"conditions": []map[string]interface{}{
				{"type": "Released", "status": "True", "reason": "Succeeded"},
			},
		},
	}
}
