package konflux

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/stackrox/relacs/pkg/client"
	kflx "github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/github"
	"github.com/stackrox/relacs/pkg/utils"
)

// Conforma scenarios selectable via the --scenario flag.
const (
	ConformaScenarioDev      = config.ConformaDevScenarioPrefix
	ConformaScenarioProdLike = config.ConformaProdLikeScenarioName
)

type ConformaRunEntry struct {
	Name      string `json:"name" yaml:"name"`
	Component string `json:"component" yaml:"component"`
	Scenario  string `json:"scenario" yaml:"scenario"`
	Status    string `json:"status" yaml:"status"`
	URL       string `json:"url" yaml:"url"`
}

type ConformaRunsOptions struct {
	Org               string
	Repo              string
	Tag               string
	Commit            string
	Scenario          string
	IncludeTaggedRuns bool
}

func ListConformaRuns(ctx context.Context, c *client.Client, opts ConformaRunsOptions) ([]ConformaRunEntry, error) {
	pipelineRuns, err := conformaPipelineRunsForScenario(ctx, c, opts)
	if err != nil {
		return nil, err
	}

	var entries []ConformaRunEntry
	for _, plr := range pipelineRuns {
		entry := convertToConformaRunEntry(plr)
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name < entries[j].Name
	})

	return entries, nil
}

// conformaPipelineRunsForScenario returns the conforma pipeline runs for the
// given tag or commit and scenario. The dev scenario discovers runs triggered
// by pipelines-as-code on the commit; the prod-like scenario returns the runs
// attached to the custom snapshot and is only supported for the main
// repository.
func conformaPipelineRunsForScenario(ctx context.Context, c *client.Client, opts ConformaRunsOptions) ([]kflx.PipelineRun, error) {
	switch opts.Scenario {
	case ConformaScenarioDev:
		return getConformaPipelineRuns(ctx, c, opts)
	case ConformaScenarioProdLike:
		if opts.Repo != config.MainGitHubRepository {
			return nil, fmt.Errorf("the %s scenario is only supported for the %s repository", ConformaScenarioProdLike, config.MainGitHubRepository)
		}
		return getProdLikeConformaRuns(ctx, c, opts)
	default:
		return nil, fmt.Errorf("unknown conforma scenario %q, must be %s or %s", opts.Scenario, ConformaScenarioDev, ConformaScenarioProdLike)
	}
}

// getProdLikeConformaRuns returns the acs-conforma-prod-like pipeline runs
// attached to the custom snapshot for the given tag or commit.
func getProdLikeConformaRuns(ctx context.Context, c *client.Client, opts ConformaRunsOptions) ([]kflx.PipelineRun, error) {
	snapshot, err := GetCustomSnapshot(ctx, c, GetCustomSnapshotOptions{
		ApplicationPrefix: config.KonfluxApplicationPrefix,
		Org:               opts.Org,
		Repo:              opts.Repo,
		Tag:               opts.Tag,
		Commit:            opts.Commit,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get custom snapshot: %w", err)
	}

	application := snapshot.Metadata.Labels["appstudio.openshift.io/application"]
	scenarioName, err := utils.Application{Name: application}.GetResourceWithVersion(config.ConformaProdLikeScenarioName)
	if err != nil {
		return nil, fmt.Errorf("failed to get conforma scenario name: %w", err)
	}

	labels := []string{
		"appstudio.openshift.io/snapshot=" + snapshot.Metadata.Name,
		"test.appstudio.openshift.io/scenario=" + scenarioName,
	}
	pipelineRuns, err := c.GetKonflux().GetPipelineRuns(ctx, labels)
	if err != nil {
		return nil, fmt.Errorf("failed to get pipeline runs: %w", err)
	}
	return pipelineRuns, nil
}

func getConformaPipelineRuns(ctx context.Context, c *client.Client, opts ConformaRunsOptions) ([]kflx.PipelineRun, error) {
	commitInfo, err := github.GetCommitForTagOrCommit(ctx, c, opts.Org, opts.Repo, opts.Tag, opts.Commit)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve commit: %w", err)
	}

	labels := []string{
		"pac.test.appstudio.openshift.io/sha=" + commitInfo.SHA,
		"pac.test.appstudio.openshift.io/url-org=" + opts.Org,
		"pac.test.appstudio.openshift.io/url-repository=" + opts.Repo,
		"pipelines.appstudio.openshift.io/type=test",
		"build.appstudio.redhat.com/pipeline=enterprise-contract",
	}
	pipelineRuns, err := c.GetKonflux().GetPipelineRuns(ctx, labels)
	if err != nil {
		return nil, fmt.Errorf("failed to get pipeline runs: %w", err)
	}

	var conformaRuns []kflx.PipelineRun
	for _, plr := range pipelineRuns {
		branch := plr.Metadata.Annotations["pac.test.appstudio.openshift.io/branch"]
		// With a tag, only keep runs triggered by the tag; with a commit, only
		// keep runs that didn't run for a tag, unless tagged runs are included.
		if opts.Tag != "" {
			if branch != "refs/tags/"+opts.Tag {
				continue
			}
		} else if !opts.IncludeTaggedRuns && strings.HasPrefix(branch, "refs/tags/") {
			continue
		}
		scenario := plr.Metadata.Labels["test.appstudio.openshift.io/scenario"]
		if !strings.Contains(scenario, "conforma") {
			continue
		}

		conformaRuns = append(conformaRuns, plr)
	}

	return conformaRuns, nil
}

func pipelineRunURL(plr kflx.PipelineRun) string {
	appName := plr.Metadata.Labels["appstudio.openshift.io/application"]
	return utils.Application{Name: appName}.GetPipelineRunURL(plr.Metadata.Name)
}

func convertToConformaRunEntry(plr kflx.PipelineRun) ConformaRunEntry {
	component := plr.Metadata.Labels["appstudio.openshift.io/component"]
	scenario := plr.Metadata.Labels["test.appstudio.openshift.io/scenario"]

	return ConformaRunEntry{
		Name:      plr.Metadata.Name,
		Component: component,
		Scenario:  scenario,
		Status:    resolveStatus(plr.Status.Conditions),
		URL:       pipelineRunURL(plr),
	}
}

func resolveStatus(conditions []kflx.PipelineRunCondition) string {
	for _, cond := range conditions {
		if cond.Type == "Succeeded" {
			if cond.Status == "True" {
				return "Succeeded"
			}
			if cond.Reason != "" {
				return cond.Reason
			}
			return "Failed"
		}
	}
	return "Running"
}
