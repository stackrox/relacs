package gitlab

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
)

// Client represents a GitLab client. The token is read from GITLAB_TOKEN on
// first use.
type Client struct {
	httpClient *http.Client
	token      string

	once    sync.Once
	initErr error
}

func NewClient() *Client {
	return &Client{httpClient: &http.Client{}}
}

// init reads the GitLab token, skipping clients created pre-configured
// (e.g. the test client).
func (c *Client) init() error {
	c.once.Do(func() {
		if c.token != "" {
			return
		}
		c.token = os.Getenv("GITLAB_TOKEN")
		if c.token == "" {
			c.initErr = fmt.Errorf("GITLAB_TOKEN environment variable is required")
		}
	})
	return c.initErr
}

// NewTestClient creates a GitLab client with a custom HTTP client for testing.
// The HTTP client can be intercepted by gock for mocking API responses.
func NewTestClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &Client{httpClient: httpClient, token: "test-token"}
}

// GetRawFile downloads the raw content of a file referenced by a GitLab web URL
// like
// https://gitlab.cee.redhat.com/releng/advisories/-/raw/main/data/advisories/rh-acs-tenant/2026/107740/advisory.yaml.
// The web URL is converted to the repository files API endpoint, which requires
// the file path to be URL-encoded (slashes become %2F). The request is
// authenticated with the token as a Bearer token.
func (c *Client) GetRawFile(webURL string) ([]byte, error) {
	if err := c.init(); err != nil {
		return nil, err
	}

	apiURL, err := rawWebURLToAPIURL(webURL)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for %s: %w", apiURL, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download file content: %w", err)
	}
	//nolint:errcheck
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			return nil, fmt.Errorf("received status 401 from GitLab for %s: GITLAB_TOKEN may be invalid or expired", apiURL)
		case http.StatusNotFound:
			return nil, fmt.Errorf("received status 404 from GitLab for %s: file or project not found or not accessible with the current GITLAB_TOKEN", apiURL)
		default:
			return nil, fmt.Errorf("received unexpected status %d from GitLab for %s", resp.StatusCode, apiURL)
		}
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read file content: %w", err)
	}
	return content, nil
}

// rawWebURLToAPIURL converts a GitLab raw web URL to the repository files API
// URL with URL-encoded project and file path. For example
// https://gitlab.cee.redhat.com/releng/advisories/-/raw/main/data/advisories/rh-acs-tenant/2026/107740/advisory.yaml
// becomes
// https://gitlab.cee.redhat.com/api/v4/projects/releng%2Fadvisories/repository/files/data%2Fadvisories%2Frh-acs-tenant%2F2026%2F107740%2Fadvisory.yaml/raw?ref=main
// Note: refs containing slashes are not supported.
func rawWebURLToAPIURL(webURL string) (string, error) {
	parsed, err := url.Parse(webURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse URL %s: %w", webURL, err)
	}

	marker := "/-/raw/"
	markerIdx := strings.Index(parsed.Path, marker)
	if markerIdx < 0 {
		return "", fmt.Errorf("URL %s is not a GitLab raw file URL (missing %s marker)", webURL, marker)
	}

	project := strings.TrimPrefix(parsed.Path[:markerIdx], "/")
	remainder := parsed.Path[markerIdx+len(marker):]
	ref, filePath, found := strings.Cut(remainder, "/")
	if project == "" || !found || ref == "" || filePath == "" {
		return "", fmt.Errorf("URL %s does not contain a project, ref and file path", webURL)
	}

	return fmt.Sprintf("%s://%s/api/v4/projects/%s/repository/files/%s/raw?ref=%s",
		parsed.Scheme, parsed.Host,
		url.PathEscape(project), url.PathEscape(filePath), url.QueryEscape(ref)), nil
}
