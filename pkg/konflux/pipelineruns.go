package konflux

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/stackrox/relacs/pkg/client"
	kflx "github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/github"
)

type ListPipelineRunsOptions struct {
	Commit            string
	Tag               string
	IncludeTaggedRuns bool
	Org               string
	Repo              string
}

func ListPipelineRuns(ctx context.Context, c *client.Client, opts ListPipelineRunsOptions) ([]kflx.PipelineRun, error) {
	commitInfo, err := github.GetCommitForTagOrCommit(ctx, c, opts.Org, opts.Repo, opts.Tag, opts.Commit)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve commit: %w", err)
	}
	commit := commitInfo.SHA

	// With a tag, return only runs for that tag, including retest/test tag:<tag> comments.
	// With a commit, return only pipelineruns that didn't run for a tag,
	// unless IncludeTaggedRuns is set.
	includeTagged := opts.Tag != "" || opts.IncludeTaggedRuns
	pipelineRuns, err := listPipelineRunsForCommit(ctx, c, commit, opts.Org, opts.Repo, includeTagged)
	if err != nil {
		return nil, err
	}

	if opts.Tag != "" {
		filteredPLRs := []kflx.PipelineRun{}
		for _, plr := range pipelineRuns {
			if plr.Metadata.Annotations["pipelinesascode.tekton.dev/branch"] == "refs/tags/"+opts.Tag {
				filteredPLRs = append(filteredPLRs, plr)
			}
		}
		pipelineRuns = filteredPLRs
	}
	return pipelineRuns, nil
}

// listPipelineRunsForCommit returns the pipeline runs for a resolved commit,
// oldest first, excluding tagged runs unless includeTagged is set.
func listPipelineRunsForCommit(ctx context.Context, c *client.Client, commit, org, repo string, includeTagged bool) ([]kflx.PipelineRun, error) {
	labels := getLabelsForPipelineRuns(org, repo, commit)
	pipelineRuns, err := c.GetKonflux().GetPipelineRuns(ctx, labels)
	if err != nil {
		return nil, fmt.Errorf("failed to get pipeline runs: %w", err)
	}

	if !includeTagged {
		filteredPLRs := []kflx.PipelineRun{}
		for _, plr := range pipelineRuns {
			if !strings.HasPrefix(plr.Metadata.Annotations["pipelinesascode.tekton.dev/branch"], "refs/tags/") {
				filteredPLRs = append(filteredPLRs, plr)
			}
		}
		pipelineRuns = filteredPLRs
	}

	sort.SliceStable(pipelineRuns, func(i, j int) bool {
		return pipelineRuns[i].Metadata.CreationTimestamp.Before(*pipelineRuns[j].Metadata.CreationTimestamp)
	})
	return pipelineRuns, nil
}

// LatestPipelineRunsPerComponent returns the pipeline runs tied for the
// newest CreationTimestamp per component, keyed by the
// appstudio.openshift.io/component label. Kubernetes timestamps have
// one-second precision, so runs of one component can tie; all tied runs are
// kept so callers can resolve or reject the ambiguity.
func LatestPipelineRunsPerComponent(pipelineRuns []kflx.PipelineRun) map[string][]kflx.PipelineRun {
	latest := make(map[string][]kflx.PipelineRun)
	for _, plr := range pipelineRuns {
		component := plr.Metadata.Labels["appstudio.openshift.io/component"]
		runs, ok := latest[component]
		if !ok {
			latest[component] = []kflx.PipelineRun{plr}
			continue
		}
		switch {
		case plr.Metadata.CreationTimestamp.After(*runs[0].Metadata.CreationTimestamp):
			latest[component] = []kflx.PipelineRun{plr}
		case plr.Metadata.CreationTimestamp.Equal(*runs[0].Metadata.CreationTimestamp):
			latest[component] = append(runs, plr)
		}
	}
	return latest
}

func getLabelsForPipelineRuns(org, repo, commit string) []string {
	return []string{
		"pipelinesascode.tekton.dev/sha=" + commit,
		"pipelinesascode.tekton.dev/url-org=" + org,
		"pipelinesascode.tekton.dev/url-repository=" + repo,
	}
}

type OperatorIndexImage struct {
	ImageURL    string
	ImageDigest string
}

func GetOperatorIndexImage(ctx context.Context, c *client.Client, org, repo, tag string) (OperatorIndexImage, error) {
	commit, err := github.GetCommitForTag(ctx, c, org, repo, tag)
	if err != nil {
		return OperatorIndexImage{}, fmt.Errorf("failed to get commit for tag: %w", err)
	}

	labels := append(getLabelsForPipelineRuns(org, repo, commit.SHA),
		"tekton.dev/pipeline=operator-index-on-push",
	)
	plrs, err := c.GetKonflux().GetPipelineRuns(ctx, labels)
	if err != nil {
		return OperatorIndexImage{}, fmt.Errorf("failed to get operator-index-on-push pipeline runs: %w", err)
	}

	// Filter to runs for this tag and pick the most recent one (or alphabetically highest if same timestamp).
	var matched []kflx.PipelineRun
	for _, plr := range plrs {
		if plr.Metadata.Annotations["pipelinesascode.tekton.dev/branch"] == "refs/tags/"+tag {
			matched = append(matched, plr)
		}
	}
	if len(matched) == 0 {
		return OperatorIndexImage{}, fmt.Errorf("no operator-index-on-push pipeline run found for tag %s", tag)
	}
	if len(matched) > 1 {
		fmt.Fprintf(os.Stderr, "WARNING: Multiple operator-index-on-push pipeline runs found for tag %s. Returning results from the latest run.\n", tag)
	}

	sort.Slice(matched, func(i, j int) bool {
		ti, tj := matched[i].Metadata.CreationTimestamp, matched[j].Metadata.CreationTimestamp
		if !ti.Equal(*tj) {
			return ti.After(*tj)
		}
		return matched[i].Metadata.Name > matched[j].Metadata.Name
	})
	found := &matched[0]

	var imageURL, imageDigest string
	for _, r := range found.Status.Results {
		switch r.Name {
		case "IMAGE_URL":
			v, err := r.StringValue()
			if err != nil {
				return OperatorIndexImage{}, fmt.Errorf("invalid IMAGE_URL in pipeline run %s: %w", found.Metadata.Name, err)
			}
			imageURL = v
		case "IMAGE_DIGEST":
			v, err := r.StringValue()
			if err != nil {
				return OperatorIndexImage{}, fmt.Errorf("invalid IMAGE_DIGEST in pipeline run %s: %w", found.Metadata.Name, err)
			}
			imageDigest = v
		}
	}
	if imageURL == "" {
		return OperatorIndexImage{}, fmt.Errorf("IMAGE_URL result not found in operator-index-on-push pipeline run %s", found.Metadata.Name)
	}
	if imageDigest == "" {
		return OperatorIndexImage{}, fmt.Errorf("IMAGE_DIGEST result not found in operator-index-on-push pipeline run %s", found.Metadata.Name)
	}

	return OperatorIndexImage{
		ImageURL:    imageURL,
		ImageDigest: imageDigest,
	}, nil
}
