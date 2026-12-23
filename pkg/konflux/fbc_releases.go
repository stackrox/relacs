package konflux

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	versionPkg "github.com/stackrox/relacs/cmd/relacs/version"
	"github.com/stackrox/relacs/pkg/client"
	kflx "github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/github"
)

const (
	// FbcComponentPrefix is the name prefix of the operator-index OCP-version
	// components in Konflux.
	FbcComponentPrefix = "operator-index-ocp-"
	// OriginalSnapshotAnnotation marks snapshot copies created by the retired
	// generate-releases.sh script. They still carry the same commit label as
	// the original snapshots and must be excluded.
	OriginalSnapshotAnnotation = "acs.redhat.com/original-snapshot-name"

	commitLabel = "pac.test.appstudio.openshift.io/sha"
)

type FbcRelease struct {
	Kind       string         `json:"kind" yaml:"kind"`
	APIVersion string         `json:"apiVersion" yaml:"apiVersion"`
	Metadata   kflx.Metadata  `json:"metadata" yaml:"metadata"`
	Spec       FbcReleaseSpec `json:"spec" yaml:"spec"`
}

func (r FbcRelease) String() string {
	return fmt.Sprintf("Name: %s\nNamespace: %s\nRelease Plan: %s\nSnapshot: %s", r.Metadata.Name, r.Metadata.Namespace, r.Spec.ReleasePlan, r.Spec.Snapshot)
}

type FbcReleaseSpec struct {
	ReleasePlan string `json:"releasePlan" yaml:"releasePlan"`
	Snapshot    string `json:"snapshot" yaml:"snapshot"`
}

type GenerateFbcReleasesOptions struct {
	Environment string
	Commit      string
	Org         string
	Repo        string
}

func GenerateFbcReleases(ctx context.Context, c *client.Client, opts GenerateFbcReleasesOptions) ([]FbcRelease, error) {
	if opts.Environment != "stage" && opts.Environment != "prod" {
		return nil, fmt.Errorf("invalid environment %q, must be one of: stage, prod", opts.Environment)
	}

	commitInfo, err := github.GetCommitBySHA(ctx, c, opts.Org, opts.Repo, opts.Commit)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve commit: %w", err)
	}
	commit := commitInfo.SHA

	if opts.Environment == "prod" {
		onDefaultBranch, err := github.IsCommitOnBranch(ctx, c, opts.Org, opts.Repo, config.OperatorIndexDefaultBranch, commit)
		if err != nil {
			return nil, fmt.Errorf("failed to check whether commit is on the %s branch: %w", config.OperatorIndexDefaultBranch, err)
		}
		if !onDefaultBranch {
			return nil, fmt.Errorf("commit %s is not on the %s branch of %s/%s, but prod releases must target a %s commit", commit, config.OperatorIndexDefaultBranch, opts.Org, opts.Repo, config.OperatorIndexDefaultBranch)
		}
	}

	components, err := c.GetKonflux().GetComponents(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list components: %w", err)
	}
	fbcComponents := make([]string, 0, len(components))
	for _, component := range components {
		if strings.HasPrefix(component.Metadata.Name, FbcComponentPrefix) {
			fbcComponents = append(fbcComponents, component.Metadata.Name)
		}
	}
	if len(fbcComponents) == 0 {
		return nil, fmt.Errorf("no components with prefix %s found in namespace %s", FbcComponentPrefix, config.KonfluxTenant)
	}

	pipelineRuns, err := listPipelineRunsForCommit(ctx, c, commit, opts.Org, opts.Repo, false)
	if err != nil {
		return nil, fmt.Errorf("failed to list pipeline runs: %w", err)
	}
	if err := validateFbcPipelineRuns(fbcComponents, LatestPipelineRunsPerComponent(operatorIndexPipelineRuns(pipelineRuns))); err != nil {
		return nil, err
	}

	snapshots, err := c.GetKonflux().GetSnapshots(ctx, []string{fmt.Sprintf("%s=%s", commitLabel, commit)})
	if err != nil {
		return nil, fmt.Errorf("failed to list snapshots: %w", err)
	}
	selected, err := selectFbcSnapshots(snapshots)
	if err != nil {
		return nil, fmt.Errorf("failed to select snapshots for commit %s: %w", commit, err)
	}
	if err := validateFbcSnapshots(fbcComponents, selected); err != nil {
		return nil, err
	}

	author, err := c.GetKonflux().GetCurrentUsername(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get current username: %w", err)
	}

	now := time.Now()
	releases := make([]FbcRelease, 0, len(selected))
	for _, component := range fbcComponents {
		snapshot := selected[component]
		release, err := RenderFbcRelease(snapshot, component, opts.Environment, commit, author, now)
		if err != nil {
			return nil, fmt.Errorf("failed to render release for component %s: %w", component, err)
		}
		releases = append(releases, release)
	}
	return releases, nil
}

// selectFbcSnapshots returns the newest original snapshot per operator-index
// component. Snapshot copies are identified via the OriginalSnapshotAnnotation.
func selectFbcSnapshots(snapshots []kflx.Snapshot) (map[string]kflx.Snapshot, error) {
	selected := make(map[string]kflx.Snapshot)
	for _, snapshot := range snapshots {
		if _, isCopy := snapshot.Metadata.Annotations[OriginalSnapshotAnnotation]; isCopy {
			continue
		}
		component, err := getFbcComponent(snapshot)
		if err != nil {
			return nil, err
		}
		existing, ok := selected[component]
		if !ok || snapshot.Metadata.CreationTimestamp.After(*existing.Metadata.CreationTimestamp) {
			selected[component] = snapshot
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("no snapshots with a %s* component found", FbcComponentPrefix)
	}
	return selected, nil
}

func getFbcComponent(snapshot kflx.Snapshot) (string, error) {
	var component string
	for _, c := range snapshot.Spec.Components {
		if strings.HasPrefix(c.Name, FbcComponentPrefix) {
			if component != "" {
				return "", fmt.Errorf("snapshot %s contains multiple components with prefix %s", snapshot.Metadata.Name, FbcComponentPrefix)
			}
			component = c.Name
		}
	}
	if component == "" {
		return "", fmt.Errorf("snapshot %s contains no component with prefix %s", snapshot.Metadata.Name, FbcComponentPrefix)
	}
	return component, nil
}

// validateFbcPipelineRuns ensures every operator-index component has exactly
// one newest pipeline run for the commit, and that it succeeded.
func validateFbcPipelineRuns(components []string, latestPerComponent map[string][]kflx.PipelineRun) error {
	var missing []string
	var ambiguous []string
	var notSucceeded []string
	for _, component := range components {
		runs, ok := latestPerComponent[component]
		if !ok {
			missing = append(missing, component)
			continue
		}
		if len(runs) > 1 {
			ambiguous = append(ambiguous, component)
			continue
		}
		if state := pipelineRunState(runs[0]); state != "succeeded" {
			notSucceeded = append(notSucceeded, fmt.Sprintf("%s (%s)", component, state))
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no pipeline run found for component(s) %s", strings.Join(sortedStrings(missing), ", "))
	}
	if len(ambiguous) > 0 {
		return fmt.Errorf("multiple pipeline runs tied for the newest for component(s) %s", strings.Join(sortedStrings(ambiguous), ", "))
	}
	if len(notSucceeded) > 0 {
		return fmt.Errorf("the newest pipeline run did not succeed for component(s) %s", strings.Join(sortedStrings(notSucceeded), ", "))
	}

	var unexpected []string
	for component := range latestPerComponent {
		if !slices.Contains(components, component) {
			unexpected = append(unexpected, component)
		}
	}
	if len(unexpected) > 0 {
		return fmt.Errorf("pipeline runs found for component(s) %s without a matching component in the cluster", strings.Join(sortedStrings(unexpected), ", "))
	}
	return nil
}

func sortedStrings(names []string) []string {
	sort.Strings(names)
	return names
}

// validateFbcSnapshots ensures the selected snapshots form a complete,
// one-to-one match with the operator-index components in the cluster.
func validateFbcSnapshots(components []string, selected map[string]kflx.Snapshot) error {
	var missing []string
	for _, component := range components {
		if _, ok := selected[component]; !ok {
			missing = append(missing, component)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no snapshot found for component(s) %s: the pipelines for commit may not have finished running", strings.Join(sortedStrings(missing), ", "))
	}

	var unexpected []string
	for component := range selected {
		if !slices.Contains(components, component) {
			unexpected = append(unexpected, component)
		}
	}
	if len(unexpected) > 0 {
		return fmt.Errorf("snapshots found for component(s) %s without a matching component in the cluster", strings.Join(sortedStrings(unexpected), ", "))
	}
	return nil
}

func RenderFbcRelease(snapshot kflx.Snapshot, component, environment, commit, author string, now time.Time) (FbcRelease, error) {
	ocpVersion, err := ocpVersionFromComponent(component)
	if err != nil {
		return FbcRelease{}, err
	}

	return FbcRelease{
		Kind:       "Release",
		APIVersion: "appstudio.redhat.com/v1alpha1",
		Metadata: kflx.Metadata{
			Name:      fmt.Sprintf("acs-fbc-%s-%s-%s", environment, ocpVersion, shortSHA(commit)),
			Namespace: config.KonfluxTenant,
			Labels: map[string]string{
				KonfluxAuthorLabel:         author,
				ACSReleaseCommitLabel:      commit,
				ACSReleaseTypeLabel:        "fbc",
				ACSReleaseEnvironmentLabel: environment,
			},
			Annotations: map[string]string{
				AuthorAnnotation:             author,
				GeneratedTimestampAnnotation: now.Format(time.RFC3339),
				VersionAnnotation:            versionPkg.GetVersion(),
			},
		},
		Spec: FbcReleaseSpec{
			ReleasePlan: fmt.Sprintf("acs-operator-index-%s-ocp-%s", environment, ocpVersion),
			Snapshot:    snapshot.Metadata.Name,
		},
	}, nil
}

func ocpVersionFromComponent(component string) (string, error) {
	version, ok := strings.CutPrefix(component, FbcComponentPrefix)
	if !ok || version == "" {
		return "", fmt.Errorf("component name %q is missing the OCP version after prefix %s", component, FbcComponentPrefix)
	}
	return version, nil
}

func shortSHA(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}
