package konflux

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/stackrox/relacs/pkg/client"
	kflx "github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/config"
)

// FBCImage describes the latest operator index (FBC) build of one OCP version
// component for a commit of the operator-index repository.
type FBCImage struct {
	Component   string `json:"component" yaml:"component"`
	PipelineRun string `json:"pipelineRun" yaml:"pipelineRun"`
	Status      string `json:"status" yaml:"status"`
	Tag         string `json:"tag,omitempty" yaml:"tag,omitempty"`
	Digest      string `json:"digest,omitempty" yaml:"digest,omitempty"`
}

func ListFBCImages(ctx context.Context, c *client.Client, commit string) ([]FBCImage, error) {
	pipelineRuns, err := ListPipelineRuns(ctx, c, ListPipelineRunsOptions{
		Commit:            commit,
		IncludeTaggedRuns: true,
		Org:               config.GitHubOrganization,
		Repo:              config.OperatorIndexRepository,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list pipeline runs: %w", err)
	}

	filteredPLRs := []kflx.PipelineRun{}
	for _, plr := range pipelineRuns {
		if strings.HasPrefix(plr.Metadata.Name, "operator-index-ocp-") {
			filteredPLRs = append(filteredPLRs, plr)
		}
	}
	if len(filteredPLRs) == 0 {
		return nil, fmt.Errorf("no operator-index-ocp-* pipeline runs found for commit %s", commit)
	}

	// Keep the newest pipeline run per component.
	latestPerComponent := map[string]kflx.PipelineRun{}
	for _, plr := range filteredPLRs {
		component := plr.Metadata.Labels["appstudio.openshift.io/component"]
		latest, ok := latestPerComponent[component]
		if !ok || plr.Metadata.CreationTimestamp.After(*latest.Metadata.CreationTimestamp) {
			latestPerComponent[component] = plr
		}
	}

	components := make([]string, 0, len(latestPerComponent))
	for component := range latestPerComponent {
		components = append(components, component)
	}
	sort.Strings(components)

	images := make([]FBCImage, 0, len(components))
	for _, component := range components {
		plr := latestPerComponent[component]
		image := FBCImage{
			Component:   component,
			PipelineRun: plr.Metadata.Name,
			Status:      pipelineRunState(plr),
		}
		if image.Status == "succeeded" {
			tag, digest, err := imageResults(plr)
			if err != nil {
				return nil, fmt.Errorf("component %s: %w", component, err)
			}
			image.Tag = tag
			image.Digest = digest
		}
		images = append(images, image)
	}
	return images, nil
}

func pipelineRunState(plr kflx.PipelineRun) string {
	for _, condition := range plr.Status.Conditions {
		if condition.Type == "Succeeded" {
			switch condition.Status {
			case "True":
				return "succeeded"
			case "False":
				return "failed"
			}
		}
	}
	return "in-progress"
}

func imageResults(plr kflx.PipelineRun) (tag, digest string, err error) {
	for _, result := range plr.Status.Results {
		switch result.Name {
		case "IMAGE_URL":
			url, err := result.StringValue()
			if err != nil {
				return "", "", err
			}
			tag = url[strings.LastIndex(url, ":")+1:]
		case "IMAGE_DIGEST":
			digest, err = result.StringValue()
			if err != nil {
				return "", "", err
			}
		}
	}
	if tag == "" || digest == "" {
		return "", "", fmt.Errorf("IMAGE_URL or IMAGE_DIGEST result not found in pipeline run %s", plr.Metadata.Name)
	}
	return tag, digest, nil
}
