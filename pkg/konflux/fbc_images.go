package konflux

import (
	"context"
	"fmt"
	"os"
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
	ImageURL    string `json:"imageUrl,omitempty" yaml:"imageUrl,omitempty"`
	Digest      string `json:"digest,omitempty" yaml:"digest,omitempty"`
}

// operatorIndexPipelineRuns filters the pipeline runs to the operator-index
// OCP-version components.
func operatorIndexPipelineRuns(pipelineRuns []kflx.PipelineRun) []kflx.PipelineRun {
	filtered := make([]kflx.PipelineRun, 0, len(pipelineRuns))
	for _, plr := range pipelineRuns {
		if strings.HasPrefix(plr.Metadata.Name, FbcComponentPrefix) {
			filtered = append(filtered, plr)
		}
	}
	return filtered
}

// newestPipelineRun returns the single newest run of a component, breaking
// timestamp ties by keeping the lexicographically greatest run name.
func newestPipelineRun(runs []kflx.PipelineRun) kflx.PipelineRun {
	newest := runs[0]
	for _, plr := range runs[1:] {
		if plr.Metadata.Name > newest.Metadata.Name {
			newest = plr
		}
	}
	return newest
}

func ListFBCImages(ctx context.Context, c *client.Client, commit string) ([]FBCImage, error) {
	pipelineRuns, err := ListPipelineRuns(ctx, c, ListPipelineRunsOptions{
		Commit: commit,
		Org:    config.GitHubOrganization,
		Repo:   config.OperatorIndexRepository,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list pipeline runs: %w", err)
	}

	filteredPLRs := operatorIndexPipelineRuns(pipelineRuns)
	if len(filteredPLRs) == 0 {
		return nil, fmt.Errorf("no %s* pipeline runs found for commit %s", FbcComponentPrefix, commit)
	}

	// Keep the newest pipeline run per component.
	latestPerComponent := LatestPipelineRunsPerComponent(filteredPLRs)

	components := make([]string, 0, len(latestPerComponent))
	for component := range latestPerComponent {
		components = append(components, component)
	}
	sort.Strings(components)

	images := make([]FBCImage, 0, len(components))
	for _, component := range components {
		runs := latestPerComponent[component]
		plr := newestPipelineRun(runs)
		if len(runs) > 1 {
			fmt.Fprintf(os.Stderr, "WARNING: %d pipeline runs of component %s are tied for the newest timestamp, using %s\n", len(runs), component, plr.Metadata.Name)
		}
		image := FBCImage{
			Component:   component,
			PipelineRun: plr.Metadata.Name,
			Status:      pipelineRunState(plr),
		}
		if image.Status == "succeeded" {
			imageURL, digest, err := imageResults(plr)
			if err != nil {
				return nil, fmt.Errorf("component %s: %w", component, err)
			}
			image.ImageURL = imageURL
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

func imageResults(plr kflx.PipelineRun) (imageURL, digest string, err error) {
	for _, result := range plr.Status.Results {
		switch result.Name {
		case "IMAGE_URL":
			imageURL, err = result.StringValue()
			if err != nil {
				return "", "", err
			}
		case "IMAGE_DIGEST":
			digest, err = result.StringValue()
			if err != nil {
				return "", "", err
			}
		}
	}
	if imageURL == "" || digest == "" {
		return "", "", fmt.Errorf("IMAGE_URL or IMAGE_DIGEST result not found in pipeline run %s", plr.Metadata.Name)
	}
	return imageURL, digest, nil
}
