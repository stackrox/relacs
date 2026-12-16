package konflux

import (
	"context"
	"fmt"
	"strings"

	"github.com/stackrox/relacs/pkg/client/konflux/kubearchive"
)

func (c *Client) GetComponents(ctx context.Context, labels []string) ([]Component, error) {
	ka, err := c.getKubearchive()
	if err != nil {
		return nil, err
	}
	opts := kubearchive.QueryOptions{
		LabelSelector: strings.Join(labels, ","),
	}
	components, err := kubearchive.QueryLiveResources[Component](ctx, ka, "appstudio.redhat.com", "v1alpha1", "components", opts)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve matching components: %w", err)
	}
	return components, nil
}
