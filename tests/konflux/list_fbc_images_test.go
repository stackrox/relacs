package konflux

import (
	"io"
	"os"
	"testing"

	"github.com/h2non/gock"
	"github.com/stackrox/relacs/cmd/relacs/konflux"
	"github.com/stackrox/relacs/pkg/config"
	relacskonflux "github.com/stackrox/relacs/pkg/konflux"
	"github.com/stackrox/relacs/tests/helpers"
	"github.com/stretchr/testify/suite"
)

const fbcTestSHA = "0123456789abcdef0123456789abcdef01234567"

func TestListFBCImagesTestSuite(t *testing.T) {
	suite.Run(t, new(ListFBCImagesTestSuite))
}

type ListFBCImagesTestSuite struct {
	suite.Suite
}

func (s *ListFBCImagesTestSuite) TearDownTest() {
	helpers.TearDownGock()
}

func (s *ListFBCImagesTestSuite) TestListFBCImages() {
	s.mockFBCPipelineRuns()

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	images, err := relacskonflux.ListFBCImages(s.T().Context(), testClient, fbcTestSHA)

	s.NoError(err)
	s.Require().Len(images, 3)

	s.Equal("operator-index-ocp-v4-16", images[0].Component)
	s.Equal("operator-index-ocp-v4-16-on-push-newer", images[0].PipelineRun)
	s.Equal("succeeded", images[0].Status)
	s.Equal("quay.io/rhacs-eng/stackrox-operator-index:v4.16.4-fast", images[0].ImageURL)
	s.Equal("sha256:newest", images[0].Digest)

	s.Equal("operator-index-ocp-v4-18", images[1].Component)
	s.Equal("failed", images[1].Status)
	s.Empty(images[1].ImageURL)
	s.Empty(images[1].Digest)

	s.Equal("operator-index-ocp-v4-19", images[2].Component)
	s.Equal("in-progress", images[2].Status)
	s.Empty(images[2].ImageURL)
	s.True(gock.IsDone())
}

func (s *ListFBCImagesTestSuite) TestListFBCImages_NoOCPRuns() {
	helpers.MockGitCommitBySHA(config.GitHubOrganization, config.OperatorIndexRepository, fbcTestSHA, fbcTestSHA)
	labels := "pipelinesascode.tekton.dev/sha=" + fbcTestSHA +
		",pipelinesascode.tekton.dev/url-org=" + config.GitHubOrganization +
		",pipelinesascode.tekton.dev/url-repository=" + config.OperatorIndexRepository
	helpers.MockK8sPipelineRuns(labels, map[string]interface{}{
		"items": []map[string]interface{}{
			fbcPipelineRunFixture("operator-index-on-push-older", "uid-older", "operator-index", "2026-12-01T10:00:00Z", "True", "Completed"),
		},
	})
	helpers.MockKubearchivePipelineRuns(labels, map[string]interface{}{"items": []map[string]interface{}{}})

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	_, err = relacskonflux.ListFBCImages(s.T().Context(), testClient, fbcTestSHA)

	s.Require().Error(err)
	s.Contains(err.Error(), "no operator-index-ocp-* pipeline runs found")
	s.True(gock.IsDone())
}

func (s *ListFBCImagesTestSuite) TestRunListFBCImages() {
	s.mockFBCPipelineRuns()

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)
	cmd := helpers.NewMockCommand()
	s.Require().NoError(helpers.SetFlag(cmd, "commit", fbcTestSHA))

	output, err := konflux.RunListFBCImages(cmd, []string{}, testClient)

	s.NoError(err)
	fbcOutput, ok := output.(konflux.FBCImagesOutput)
	s.Require().True(ok)
	s.Equal(fbcTestSHA, fbcOutput.Commit)
	s.Require().Len(fbcOutput.Images, 3)
	s.Contains(fbcOutput.String(), "operator-index-ocp-v4-16")
	s.Contains(fbcOutput.String(), "quay.io/rhacs-eng/stackrox-operator-index:v4.16.4-fast@sha256:newest")
	s.True(gock.IsDone())
}

func (s *ListFBCImagesTestSuite) mockFBCPipelineRuns() {
	helpers.MockGitCommitBySHA(config.GitHubOrganization, config.OperatorIndexRepository, fbcTestSHA, fbcTestSHA)
	labels := "pipelinesascode.tekton.dev/sha=" + fbcTestSHA +
		",pipelinesascode.tekton.dev/url-org=" + config.GitHubOrganization +
		",pipelinesascode.tekton.dev/url-repository=" + config.OperatorIndexRepository
	helpers.MockK8sPipelineRuns(labels, map[string]interface{}{
		"items": []map[string]interface{}{
			// Two runs for the same component: the newest one wins.
			withResults(fbcPipelineRunFixture("operator-index-ocp-v4-16-on-push-older", "uid-1", "operator-index-ocp-v4-16", "2026-12-01T10:00:00Z", "True", "Completed"), "v4.16.3-fast", "sha256:older"),
			withResults(fbcPipelineRunFixture("operator-index-ocp-v4-16-on-push-newer", "uid-2", "operator-index-ocp-v4-16", "2026-12-01T11:00:00Z", "True", "Completed"), "v4.16.4-fast", "sha256:newest"),
			fbcPipelineRunFixture("operator-index-ocp-v4-18-on-push-failed", "uid-3", "operator-index-ocp-v4-18", "2026-12-01T11:30:00Z", "False", "Failed"),
			fbcPipelineRunFixture("operator-index-ocp-v4-19-on-push-running", "uid-4", "operator-index-ocp-v4-19", "2026-12-01T12:00:00Z", "", ""),
			// Different name prefix: filtered out.
			withResults(fbcPipelineRunFixture("operator-index-on-push-main", "uid-5", "operator-index", "2026-12-01T12:30:00Z", "True", "Completed"), "v4.19.0-fast", "sha256:main"),
		},
	})
	helpers.MockKubearchivePipelineRuns(labels, map[string]interface{}{"items": []map[string]interface{}{}})
}

// fbcPipelineRunFixture builds a pipeline run; pass an empty succeeded value for
// a run without a Succeeded condition (in progress).
func fbcPipelineRunFixture(name, uid, component, creationTimestamp, succeeded, reason string) map[string]interface{} {
	run := map[string]interface{}{
		"metadata": map[string]interface{}{
			"name":              name,
			"uid":               uid,
			"creationTimestamp": creationTimestamp,
			"labels": map[string]interface{}{
				"appstudio.openshift.io/component": component,
			},
		},
		"status": map[string]interface{}{},
	}
	if succeeded != "" {
		run["status"] = map[string]interface{}{
			"conditions": []map[string]interface{}{
				{"type": "Succeeded", "status": succeeded, "reason": reason},
			},
		}
	}
	return run
}

func withResults(run map[string]interface{}, tag, digest string) map[string]interface{} {
	status := run["status"].(map[string]interface{})
	status["results"] = []map[string]interface{}{
		{"name": "IMAGE_URL", "value": "quay.io/rhacs-eng/stackrox-operator-index:" + tag},
		{"name": "IMAGE_DIGEST", "value": digest},
	}
	return run
}

func (s *ListFBCImagesTestSuite) TestListFBCImages_TiedNewestRuns() {
	helpers.MockGitCommitBySHA(config.GitHubOrganization, config.OperatorIndexRepository, fbcTestSHA, fbcTestSHA)
	labels := "pipelinesascode.tekton.dev/sha=" + fbcTestSHA +
		",pipelinesascode.tekton.dev/url-org=" + config.GitHubOrganization +
		",pipelinesascode.tekton.dev/url-repository=" + config.OperatorIndexRepository
	helpers.MockK8sPipelineRuns(labels, map[string]interface{}{
		"items": []map[string]interface{}{
			// Two runs of the same component within the same second: the tie is
			// broken by keeping the lexicographically greatest run name.
			withResults(fbcPipelineRunFixture("operator-index-ocp-v4-16-on-push-aaa", "uid-1", "operator-index-ocp-v4-16", "2026-12-01T11:00:00Z", "True", "Completed"), "v4.16.3-fast", "sha256:aaa"),
			withResults(fbcPipelineRunFixture("operator-index-ocp-v4-16-on-push-zzz", "uid-2", "operator-index-ocp-v4-16", "2026-12-01T11:00:00Z", "True", "Completed"), "v4.16.4-fast", "sha256:zzz"),
		},
	})
	helpers.MockKubearchivePipelineRuns(labels, map[string]interface{}{"items": []map[string]interface{}{}})

	testClient, err := helpers.SetupTestClient()
	s.Require().NoError(err)

	var images []relacskonflux.FBCImage
	stderr := captureStderr(s.T(), func() {
		images, err = relacskonflux.ListFBCImages(s.T().Context(), testClient, fbcTestSHA)
	})

	s.NoError(err)
	s.Require().Len(images, 1)
	s.Equal("operator-index-ocp-v4-16-on-push-zzz", images[0].PipelineRun)
	s.Equal("sha256:zzz", images[0].Digest)
	s.Contains(stderr, "WARNING")
	s.Contains(stderr, "operator-index-ocp-v4-16")
	s.Contains(stderr, "operator-index-ocp-v4-16-on-push-zzz")
	s.True(gock.IsDone())
}

// captureStderr runs fn while capturing everything written to os.Stderr.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stderr = w

	done := make(chan string)
	go func() {
		out, _ := io.ReadAll(r)
		done <- string(out)
	}()

	fn()

	//nolint:errcheck
	w.Close()
	os.Stderr = orig
	return <-done
}
