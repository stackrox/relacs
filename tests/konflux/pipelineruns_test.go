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

func TestPipelineRunsTestSuite(t *testing.T) {
	suite.Run(t, new(PipelineRunsTestSuite))
}

type PipelineRunsTestSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *PipelineRunsTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *PipelineRunsTestSuite) TearDownTest() {
	helpers.TearDownGock()
}

func (s *PipelineRunsTestSuite) TestGetPipelineRuns_FromBothSources() {
	labels := "pac.test.appstudio.openshift.io/sha=abc123"

	helpers.MockK8sPipelineRuns(labels, map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"metadata": map[string]interface{}{
					"name": "run-live",
					"uid":  "uid-live",
				},
				"status": map[string]interface{}{
					"conditions": []map[string]interface{}{
						{"type": "Succeeded", "status": "True", "reason": "Completed"},
					},
				},
			},
		},
	})

	helpers.MockKubearchivePipelineRuns(labels, map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"metadata": map[string]interface{}{
					"name": "run-archived",
					"uid":  "uid-archived",
				},
				"status": map[string]interface{}{
					"conditions": []map[string]interface{}{
						{"type": "Succeeded", "status": "True", "reason": "Completed"},
					},
				},
			},
		},
	})

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	runs, err := testClient.GetKonflux().GetPipelineRuns(s.ctx, []string{labels})

	s.NoError(err)
	s.Len(runs, 2)
	s.Equal("run-live", runs[0].Metadata.Name)
	s.Equal("run-archived", runs[1].Metadata.Name)
	s.True(gock.IsDone())
}

func (s *PipelineRunsTestSuite) TestGetPipelineRuns_DeduplicatesByUID() {
	labels := "app=test"

	helpers.MockK8sPipelineRuns(labels, map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"metadata": map[string]interface{}{
					"name": "run-1",
					"uid":  "same-uid",
				},
				"status": map[string]interface{}{
					"conditions": []map[string]interface{}{},
				},
			},
		},
	})

	helpers.MockKubearchivePipelineRuns(labels, map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"metadata": map[string]interface{}{
					"name": "run-1",
					"uid":  "same-uid",
				},
				"status": map[string]interface{}{
					"conditions": []map[string]interface{}{},
				},
			},
		},
	})

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	runs, err := testClient.GetKonflux().GetPipelineRuns(s.ctx, []string{labels})

	s.NoError(err)
	s.Len(runs, 1)
	s.True(gock.IsDone())
}

func (s *PipelineRunsTestSuite) TestGetPipelineRun_ExactlyOne() {
	labels := "app=test"

	helpers.MockK8sPipelineRuns(labels, map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"metadata": map[string]interface{}{
					"name": "single-run",
					"uid":  "uid-1",
				},
				"status": map[string]interface{}{
					"conditions": []map[string]interface{}{
						{"type": "Succeeded", "status": "True", "reason": "Completed"},
					},
				},
			},
		},
	})

	helpers.MockQueryResourcesEmpty(config.KubearchiveAPIURL, "tekton.dev", "v1", "pipelineruns", config.KonfluxTenant)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	run, err := testClient.GetKonflux().GetPipelineRun(s.ctx, []string{labels})

	s.NoError(err)
	s.Equal("single-run", run.Metadata.Name)
	s.True(gock.IsDone())
}

func (s *PipelineRunsTestSuite) TestGetPipelineRun_MoreThanOne_Fails() {
	labels := "app=test"

	helpers.MockK8sPipelineRuns(labels, map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"metadata": map[string]interface{}{
					"name": "run-1",
					"uid":  "uid-1",
				},
				"status": map[string]interface{}{
					"conditions": []map[string]interface{}{},
				},
			},
			{
				"metadata": map[string]interface{}{
					"name": "run-2",
					"uid":  "uid-2",
				},
				"status": map[string]interface{}{
					"conditions": []map[string]interface{}{},
				},
			},
		},
	})

	helpers.MockQueryResourcesEmpty(config.KubearchiveAPIURL, "tekton.dev", "v1", "pipelineruns", config.KonfluxTenant)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	_, err = testClient.GetKonflux().GetPipelineRun(s.ctx, []string{labels})

	s.Error(err)
	s.Contains(err.Error(), "more than 1 pipeline runs")
	s.True(gock.IsDone())
}

func (s *PipelineRunsTestSuite) TestGetPipelineRuns_NoResults() {
	labels := "app=nonexistent"

	helpers.MockQueryResourcesEmpty(helpers.TestK8sAPIServerURL, "tekton.dev", "v1", "pipelineruns", config.KonfluxTenant)
	helpers.MockQueryResourcesEmpty(config.KubearchiveAPIURL, "tekton.dev", "v1", "pipelineruns", config.KonfluxTenant)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	_, err = testClient.GetKonflux().GetPipelineRuns(s.ctx, []string{labels})

	s.Error(err)
	s.Contains(err.Error(), "no pipeline runs found")
	s.True(gock.IsDone())
}

const operatorIndexTestSHA = "0123456789abcdef0123456789abcdef01234567"

func operatorIndexRun(name, branch string) map[string]interface{} {
	return map[string]interface{}{
		"metadata": map[string]interface{}{
			"name":              name,
			"uid":               "uid-" + name,
			"creationTimestamp": "2025-01-01T00:00:00Z",
			"annotations": map[string]interface{}{
				"pipelinesascode.tekton.dev/branch": branch,
			},
		},
		"status": map[string]interface{}{
			"conditions": []map[string]interface{}{
				{"type": "Succeeded", "status": "True", "reason": "Completed"},
			},
			"results": []map[string]interface{}{
				{"name": "IMAGE_URL", "value": "quay.io/rhacs-eng/stackrox-operator-index:" + name},
				{"name": "IMAGE_DIGEST", "value": "sha256:" + name},
			},
		},
	}
}

func (s *PipelineRunsTestSuite) mockOperatorIndexRuns(runs ...map[string]interface{}) {
	labels := "pipelinesascode.tekton.dev/sha=" + operatorIndexTestSHA +
		",pipelinesascode.tekton.dev/url-org=" + config.GitHubOrganization +
		",pipelinesascode.tekton.dev/url-repository=" + config.OperatorIndexRepository +
		",tekton.dev/pipeline=operator-index-on-push"
	helpers.MockK8sPipelineRuns(labels, map[string]interface{}{"items": runs})
	helpers.MockQueryResourcesEmpty(config.KubearchiveAPIURL, "tekton.dev", "v1", "pipelineruns", config.KonfluxTenant)
}

func (s *PipelineRunsTestSuite) TestGetOperatorIndexImage_Commit() {
	tagged := operatorIndexRun("operator-index-on-push-tagged", "refs/tags/4.10.0")
	untagged := operatorIndexRun("operator-index-on-push-untagged", "master")
	s.mockOperatorIndexRuns(tagged, untagged)
	helpers.MockGitCommitBySHA(config.GitHubOrganization, config.OperatorIndexRepository, operatorIndexTestSHA, operatorIndexTestSHA)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	image, err := relacskonflux.GetOperatorIndexImage(s.ctx, testClient, relacskonflux.GetOperatorIndexImageOptions{
		Org:    config.GitHubOrganization,
		Repo:   config.OperatorIndexRepository,
		Commit: operatorIndexTestSHA,
	})

	s.NoError(err)
	s.Equal("quay.io/rhacs-eng/stackrox-operator-index:operator-index-on-push-untagged", image.ImageURL)
	s.Equal("sha256:operator-index-on-push-untagged", image.ImageDigest)
	s.True(gock.IsDone())
}

func (s *PipelineRunsTestSuite) TestGetOperatorIndexImage_Tag() {
	tagged := operatorIndexRun("operator-index-on-push-tagged", "refs/tags/4.10.0")
	untagged := operatorIndexRun("operator-index-on-push-untagged", "master")
	s.mockOperatorIndexRuns(tagged, untagged)
	helpers.MockLightweightTag(config.GitHubOrganization, config.OperatorIndexRepository, "4.10.0", operatorIndexTestSHA)

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	image, err := relacskonflux.GetOperatorIndexImage(s.ctx, testClient, relacskonflux.GetOperatorIndexImageOptions{
		Org:  config.GitHubOrganization,
		Repo: config.OperatorIndexRepository,
		Tag:  "4.10.0",
	})

	s.NoError(err)
	s.Equal("quay.io/rhacs-eng/stackrox-operator-index:operator-index-on-push-tagged", image.ImageURL)
	s.Equal("sha256:operator-index-on-push-tagged", image.ImageDigest)
	s.True(gock.IsDone())
}
