package client

import (
	"net/http"

	gh "github.com/google/go-github/v79/github"
	"github.com/stackrox/relacs/pkg/client/github"
	"github.com/stackrox/relacs/pkg/client/gitlab"
	"github.com/stackrox/relacs/pkg/client/jira"
	"github.com/stackrox/relacs/pkg/client/konflux"
)

// Client is a base client providing access to GitHub, Konflux, Jira and GitLab.
// All sub-clients are initialized lazily, so commands only need the
// credentials for the services they actually use.
type Client struct {
	gh     *github.Client
	kflx   *konflux.Client
	jira   *jira.Client
	gitlab *gitlab.Client
}

func NewClient() *Client {
	return &Client{
		gh:     github.NewClient(),
		kflx:   konflux.NewClient(),
		jira:   jira.NewClient(),
		gitlab: gitlab.NewClient(),
	}
}

// GetGitHub returns the GitHub client, initializing it on first use.
// It requires the GH_TOKEN environment variable to be set.
func (c *Client) GetGitHub() (*gh.Client, error) {
	return c.gh.GetClient()
}

func (c *Client) GetKonflux() *konflux.Client {
	return c.kflx
}

func (c *Client) GetJira() *jira.Client {
	return c.jira
}

func (c *Client) GetGitlab() *gitlab.Client {
	return c.gitlab
}

// NewTestClient creates a client with a custom HTTP client for testing.
// The HTTP client can be intercepted by gock for mocking API responses.
func NewTestClient(httpClient *http.Client) (*Client, error) {
	if httpClient == nil {
		httpClient = &http.Client{}
	}

	return &Client{
		gh:     github.NewTestClient(httpClient),
		kflx:   konflux.NewTestClient(httpClient),
		jira:   jira.NewTestClient(httpClient),
		gitlab: gitlab.NewTestClient(httpClient),
	}, nil
}
