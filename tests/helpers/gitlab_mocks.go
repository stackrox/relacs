package helpers

import (
	"net/http"
	"net/url"

	"github.com/h2non/gock"
)

const (
	// GitLabAdvisoryWebURL is the advisory raw file URL in web form, as it
	// appears in the release status artifacts.
	GitLabAdvisoryWebURL = "https://gitlab.cee.redhat.com/releng/advisories/-/raw/main/data/advisories/rh-acs-tenant/2026/107740/advisory.yaml"

	// GitLabAdvisoryAPIPath is the repository files API path that
	// GitLabAdvisoryWebURL converts to, with URL-encoded project and file path.
	GitLabAdvisoryAPIPath = "/api/v4/projects/releng%2Fadvisories/repository/files/data%2Fadvisories%2Frh-acs-tenant%2F2026%2F107740%2Fadvisory.yaml/raw"
)

// MockGitLabAdvisoryRawFile mocks a successful authenticated download of the
// raw advisory file from the GitLab API.
func MockGitLabAdvisoryRawFile(content string) {
	mockGitLabAdvisoryAPI().Reply(200).BodyString(content)
}

// MockGitLabAdvisoryRawFileError mocks an error response from the GitLab API.
func MockGitLabAdvisoryRawFileError(status int) {
	mockGitLabAdvisoryAPI().Reply(status).BodyString(`{"message":"error"}`)
}

func mockGitLabAdvisoryAPI() *gock.Request {
	// gock compares the decoded request path, so the mock path must be
	// decoded; the escaped path is verified separately to assert that the
	// client URL-encodes the project and file path.
	decodedPath, err := url.PathUnescape(GitLabAdvisoryAPIPath)
	if err != nil {
		panic(err)
	}
	return gock.New("https://gitlab.cee.redhat.com").
		Get(decodedPath).
		MatchParam("ref", "main").
		MatchHeader("Authorization", "Bearer test-token").
		AddMatcher(func(req *http.Request, ereq *gock.Request) (bool, error) {
			return req.URL.EscapedPath() == GitLabAdvisoryAPIPath, nil
		})
}
