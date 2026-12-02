package konflux

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"

	"github.com/stackrox/relacs/pkg/client/konflux/kubearchive"
	"github.com/stackrox/relacs/pkg/config"
)

// applicationNamePattern matches Konflux application names like acs-4-6.
var applicationNamePattern = regexp.MustCompile(`^` + config.KonfluxApplicationPrefix + `-(\d+)-(\d+)$`)

// GetActiveProductStreams returns the product streams that currently have a
// Konflux application. Applications are the source of truth because in-flight
// product streams exist as applications before their first release.
func (c *Client) GetActiveProductStreams(ctx context.Context) ([]ProductStream, error) {
	ka, err := c.getKubearchive()
	if err != nil {
		return nil, err
	}

	applications, err := kubearchive.QueryResources[Application](ctx, ka, "appstudio.redhat.com", "v1alpha1", "applications", kubearchive.QueryOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve applications: %w", err)
	}

	productStreams := []ProductStream{}
	for _, application := range applications {
		matches := applicationNamePattern.FindStringSubmatch(application.Metadata.Name)
		if matches == nil {
			continue
		}
		major, _ := strconv.Atoi(matches[1])
		minor, _ := strconv.Atoi(matches[2])
		productStreams = append(productStreams, ProductStream{Major: major, Minor: minor})
	}

	sort.Slice(productStreams, func(i, j int) bool {
		if productStreams[i].Major != productStreams[j].Major {
			return productStreams[i].Major < productStreams[j].Major
		}
		return productStreams[i].Minor < productStreams[j].Minor
	})

	return productStreams, nil
}
