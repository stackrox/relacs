package versioncheck

import (
	"context"
	"encoding/base64"
	"net/http"
	"testing"

	"github.com/google/go-github/v79/github"
	"github.com/h2non/gock"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/tests/helpers"
	"github.com/stretchr/testify/suite"
)

const testVersion = "v0.0.9"

// newTestGitHubClient returns an unauthenticated GitHub client with a
// gock-intercepted HTTP client, matching the version check's fallback
// when GH_TOKEN is unset.
func newTestGitHubClient() *github.Client {
	httpClient := &http.Client{Transport: &http.Transport{}}
	gock.InterceptClient(httpClient)
	return github.NewClient(httpClient)
}

func TestFetchMinimumRequiredVersionTestSuite(t *testing.T) {
	suite.Run(t, new(FetchMinimumRequiredVersionTestSuite))
}

type FetchMinimumRequiredVersionTestSuite struct {
	suite.Suite
}

func (s *FetchMinimumRequiredVersionTestSuite) TearDownTest() {
	helpers.TearDownGock()
}

func (s *FetchMinimumRequiredVersionTestSuite) TestFetchMinimumRequiredVersion_Success() {
	// Base64 encode the version content (GitHub API returns base64 encoded content)
	encodedContent := base64.StdEncoding.EncodeToString([]byte(testVersion))

	helpers.MockGetFileContents(config.GitHubOrganization, config.RelacsRepository, config.RelacsMinimumVersionFile, config.RelacsBranch, encodedContent)
	ghClient := newTestGitHubClient()

	fetchedVersion, err := fetchMinimumRequiredVersion(context.Background(), ghClient)

	s.NoError(err)
	s.Equal(testVersion, fetchedVersion)
	s.True(gock.IsDone())
}

func (s *FetchMinimumRequiredVersionTestSuite) TestFetchMinimumRequiredVersion_WithWhitespace() {
	versionWithWhitespace := "  " + testVersion + "\n  "

	// Base64 encode the version content with whitespace
	encodedContent := base64.StdEncoding.EncodeToString([]byte(versionWithWhitespace))

	helpers.MockGetFileContents(config.GitHubOrganization, config.RelacsRepository, config.RelacsMinimumVersionFile, config.RelacsBranch, encodedContent)
	ghClient := newTestGitHubClient()

	fetchedVersion, err := fetchMinimumRequiredVersion(context.Background(), ghClient)

	s.NoError(err)
	s.Equal(testVersion, fetchedVersion) // Should be trimmed
	s.True(gock.IsDone())
}

func (s *FetchMinimumRequiredVersionTestSuite) TestFetchMinimumRequiredVersion_FileNotFound() {
	helpers.MockFileNotFound(config.GitHubOrganization, config.RelacsRepository, config.RelacsMinimumVersionFile, config.RelacsBranch)
	ghClient := newTestGitHubClient()

	fetchedVersion, err := fetchMinimumRequiredVersion(context.Background(), ghClient)

	s.Error(err)
	s.Contains(err.Error(), "failed to fetch")
	s.Empty(fetchedVersion)
	s.True(gock.IsDone())
}

func (s *FetchMinimumRequiredVersionTestSuite) TestFetchMinimumRequiredVersion_EmptyFile() {
	// Base64 encode empty content
	encodedContent := base64.StdEncoding.EncodeToString([]byte(""))

	helpers.MockGetFileContents(config.GitHubOrganization, config.RelacsRepository, config.RelacsMinimumVersionFile, config.RelacsBranch, encodedContent)
	ghClient := newTestGitHubClient()

	fetchedVersion, err := fetchMinimumRequiredVersion(context.Background(), ghClient)

	s.Error(err)
	s.Contains(err.Error(), "file is empty")
	s.Empty(fetchedVersion)
	s.True(gock.IsDone())
}
