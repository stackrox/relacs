package konflux

import (
	"context"
	"testing"

	"github.com/h2non/gock"
	kflx "github.com/stackrox/relacs/pkg/client/konflux"
	relacskonflux "github.com/stackrox/relacs/pkg/konflux"
	"github.com/stackrox/relacs/tests/helpers"
	"github.com/stretchr/testify/suite"
)

const (
	listPLRTestOrg  = "testorg"
	listPLRTestRepo = "testrepo"
	listPLRTestSHA  = "0123456789abcdef0123456789abcdef01234567"
)

func TestListPipelineRunsTestSuite(t *testing.T) {
	suite.Run(t, new(ListPipelineRunsTestSuite))
}

type ListPipelineRunsTestSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *ListPipelineRunsTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *ListPipelineRunsTestSuite) TearDownTest() {
	helpers.TearDownGock()
}

func (s *ListPipelineRunsTestSuite) listPipelineRuns(opts relacskonflux.ListPipelineRunsOptions) ([]kflx.PipelineRun, error) {
	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	return relacskonflux.ListPipelineRuns(s.ctx, testClient, opts)
}

func (s *ListPipelineRunsTestSuite) TestListPipelineRuns_TagFiltersToTagBranch() {
	tag := "4.10.0"
	helpers.MockLightweightTag(listPLRTestOrg, listPLRTestRepo, tag, listPLRTestSHA)
	s.mockPipelineRuns([]map[string]interface{}{
		pipelineRunFixture("run-on-branch", "uid-1", "refs/heads/main", "2026-12-01T10:00:00Z"),
		pipelineRunFixture("run-on-tag", "uid-2", "refs/tags/"+tag, "2026-12-01T11:00:00Z"),
	})

	runs, err := s.listPipelineRuns(relacskonflux.ListPipelineRunsOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Tag: tag,
	})

	s.NoError(err)
	s.Len(runs, 1)
	s.Equal("run-on-tag", runs[0].Metadata.Name)
	s.True(gock.IsDone())
}

func (s *ListPipelineRunsTestSuite) TestListPipelineRuns_CommitExcludesTaggedRuns() {
	helpers.MockGitCommitBySHA(listPLRTestOrg, listPLRTestRepo, listPLRTestSHA, listPLRTestSHA)
	s.mockPipelineRuns([]map[string]interface{}{
		pipelineRunFixture("run-on-tag", "uid-1", "refs/tags/4.10.0", "2026-12-01T11:00:00Z"),
		pipelineRunFixture("run-on-branch", "uid-2", "refs/heads/main", "2026-12-01T10:00:00Z"),
	})

	runs, err := s.listPipelineRuns(relacskonflux.ListPipelineRunsOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Commit: listPLRTestSHA,
	})

	s.NoError(err)
	s.Len(runs, 1)
	s.Equal("run-on-branch", runs[0].Metadata.Name)
	s.True(gock.IsDone())
}

func (s *ListPipelineRunsTestSuite) TestListPipelineRuns_CommitIncludeTaggedRuns() {
	helpers.MockGitCommitBySHA(listPLRTestOrg, listPLRTestRepo, listPLRTestSHA, listPLRTestSHA)
	s.mockPipelineRuns([]map[string]interface{}{
		pipelineRunFixture("run-on-tag", "uid-1", "refs/tags/4.10.0", "2026-12-01T11:00:00Z"),
		pipelineRunFixture("run-on-branch", "uid-2", "refs/heads/main", "2026-12-01T10:00:00Z"),
	})

	runs, err := s.listPipelineRuns(relacskonflux.ListPipelineRunsOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Commit: listPLRTestSHA, IncludeTaggedRuns: true,
	})

	s.NoError(err)
	s.Len(runs, 2)
	// Sorted by creation timestamp, oldest first.
	s.Equal("run-on-branch", runs[0].Metadata.Name)
	s.Equal("run-on-tag", runs[1].Metadata.Name)
	s.True(gock.IsDone())
}

func (s *ListPipelineRunsTestSuite) TestListPipelineRuns_CommitNotFullLength() {
	_, err := s.listPipelineRuns(relacskonflux.ListPipelineRunsOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Commit: "abc123",
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "full-length commit SHA")
	s.True(gock.IsDone())
}

func (s *ListPipelineRunsTestSuite) TestListPipelineRuns_CommitNotFound() {
	helpers.MockGitCommitNotFound(listPLRTestOrg, listPLRTestRepo, listPLRTestSHA)

	_, err := s.listPipelineRuns(relacskonflux.ListPipelineRunsOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Commit: listPLRTestSHA,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "failed to get commit")
	s.True(gock.IsDone())
}

func (s *ListPipelineRunsTestSuite) TestListPipelineRuns_TagAndCommit() {
	_, err := s.listPipelineRuns(relacskonflux.ListPipelineRunsOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo, Tag: "4.10.0", Commit: listPLRTestSHA,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "only one of tag and commit")
	s.True(gock.IsDone())
}

func (s *ListPipelineRunsTestSuite) TestListPipelineRuns_NeitherTagNorCommit() {
	_, err := s.listPipelineRuns(relacskonflux.ListPipelineRunsOptions{
		Org: listPLRTestOrg, Repo: listPLRTestRepo,
	})

	s.Require().Error(err)
	s.Contains(err.Error(), "either a tag or a commit")
	s.True(gock.IsDone())
}

// mockPipelineRuns mocks pipeline-run queries for listPLRTestSHA on both the
// live cluster and KubeArchive.
func (s *ListPipelineRunsTestSuite) mockPipelineRuns(items []map[string]interface{}) {
	labels := "pipelinesascode.tekton.dev/sha=" + listPLRTestSHA +
		",pipelinesascode.tekton.dev/url-org=" + listPLRTestOrg +
		",pipelinesascode.tekton.dev/url-repository=" + listPLRTestRepo
	helpers.MockK8sPipelineRuns(labels, map[string]interface{}{"items": items})
	helpers.MockKubearchivePipelineRuns(labels, map[string]interface{}{"items": []map[string]interface{}{}})
}

func pipelineRunFixture(name, uid, branch, creationTimestamp string) map[string]interface{} {
	return map[string]interface{}{
		"metadata": map[string]interface{}{
			"name":              name,
			"uid":               uid,
			"creationTimestamp": creationTimestamp,
			"annotations": map[string]interface{}{
				"pipelinesascode.tekton.dev/branch": branch,
			},
		},
		"status": map[string]interface{}{
			"conditions": []map[string]interface{}{
				{"type": "Succeeded", "status": "True", "reason": "Completed"},
			},
		},
	}
}
