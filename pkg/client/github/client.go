package github

import (
	"fmt"
	"net/http"
	"os"
	"sync"

	gh "github.com/google/go-github/v79/github"
)

type Client struct {
	gh      *gh.Client
	once    sync.Once
	initErr error
}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) init() error {
	c.once.Do(func() {
		token := os.Getenv("GH_TOKEN")
		if token == "" {
			c.initErr = fmt.Errorf("GH_TOKEN environment variable is required")
			return
		}
		c.gh = gh.NewClient(nil).WithAuthToken(token)
	})
	return c.initErr
}

// GetClient returns the underlying GitHub client, initializing it on first
// use. It requires the GH_TOKEN environment variable to be set.
func (c *Client) GetClient() (*gh.Client, error) {
	if c.gh != nil {
		return c.gh, nil
	}
	if err := c.init(); err != nil {
		return nil, err
	}
	return c.gh, nil
}

func NewTestClient(httpClient *http.Client) *Client {
	return &Client{gh: gh.NewClient(httpClient).WithAuthToken("test-token")}
}
