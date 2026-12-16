package konflux

import (
	"context"
	"fmt"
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
	// FbcApplicationPrefix is the name prefix of the operator-index
	// applications in Konflux.
	FbcApplicationPrefix = "acs-operator-index"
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
		onMaster, err := github.IsCommitOnBranch(ctx, c, opts.Org, opts.Repo, "master", commit)
		if err != nil {
			return nil, fmt.Errorf("failed to check whether commit is on the master branch: %w", err)
		}
		if !onMaster {
			return nil, fmt.Errorf("commit %s is not on the master branch of %s/%s, but prod releases must target a master commit", commit, opts.Org, opts.Repo)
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
		release, err := RenderFbcRelease(snapshot, opts.Environment, commit, author, now)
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
		return nil, fmt.Errorf("no %s* snapshots found", FbcApplicationPrefix)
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

// validateFbcSnapshots ensures the selected snapshots form a complete,
// one-to-one match with the operator-index components in the cluster.
func validateFbcSnapshots(components []string, selected map[string]kflx.Snapshot) error {
	sorted := func(names []string) []string {
		sort.Strings(names)
		return names
	}

	var missing []string
	for _, component := range components {
		if _, ok := selected[component]; !ok {
			missing = append(missing, component)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no snapshot found for component(s) %s: the pipelines for commit may not have finished running", strings.Join(sorted(missing), ", "))
	}

	var unexpected []string
	for component := range selected {
		found := false
		for _, c := range components {
			if c == component {
				found = true
				break
			}
		}
		if !found {
			unexpected = append(unexpected, component)
		}
	}
	if len(unexpected) > 0 {
		return fmt.Errorf("snapshots found for component(s) %s without a matching component in the cluster", strings.Join(sorted(unexpected), ", "))
	}
	return nil
}

func RenderFbcRelease(snapshot kflx.Snapshot, environment, commit, author string, now time.Time) (FbcRelease, error) {
	application := snapshot.Spec.Application
	releasePlan, err := renderFbcReleasePlanName(application, environment)
	if err != nil {
		return FbcRelease{}, err
	}

	// Crop the release name to 51 characters to leave room for the suffix
	// Konflux appends on re-runs (Kubernetes limit: 63 characters).
	suffix := fmt.Sprintf("%s-%s-%s", now.UTC().Format("20060102"), environment, shortSHA(commit))
	name := crop(fmt.Sprintf("%s-%s", application, suffix), 51)

	return FbcRelease{
		Kind:       "Release",
		APIVersion: "appstudio.redhat.com/v1alpha1",
		Metadata: kflx.Metadata{
			Name:      name,
			Namespace: config.KonfluxTenant,
			Labels: map[string]string{
				KonfluxAuthorLabel: author,
			},
			Annotations: map[string]string{
				AuthorAnnotation:             author,
				GeneratedTimestampAnnotation: now.Format(time.RFC3339),
				VersionAnnotation:            versionPkg.GetVersion(),
			},
		},
		Spec: FbcReleaseSpec{
			ReleasePlan: releasePlan,
			Snapshot:    snapshot.Metadata.Name,
		},
	}, nil
}

func renderFbcReleasePlanName(application, environment string) (string, error) {
	if !strings.HasPrefix(application, FbcApplicationPrefix) {
		return "", fmt.Errorf("unexpected application name %q: expected prefix %q", application, FbcApplicationPrefix)
	}
	return FbcApplicationPrefix + "-" + environment + strings.TrimPrefix(application, FbcApplicationPrefix), nil
}

func shortSHA(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

func crop(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen]
	}
	return s
}
