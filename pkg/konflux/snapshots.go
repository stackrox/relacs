package konflux

import (
	"context"
	"fmt"
	"os"
	"sort"

	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/github"
	"github.com/stackrox/relacs/pkg/utils"

	kflx "github.com/stackrox/relacs/pkg/client/konflux"
)

type GetCustomSnapshotOptions struct {
	ApplicationPrefix string
	Org               string
	Repo              string
	Tag               string
	Commit            string
}

func GetCustomSnapshot(ctx context.Context, c *client.Client, opts GetCustomSnapshotOptions) (kflx.Snapshot, error) {
	commitInfo, err := github.GetCommitForTagOrCommit(ctx, c, opts.Org, opts.Repo, opts.Tag, opts.Commit)
	if err != nil {
		return kflx.Snapshot{}, fmt.Errorf("failed to resolve commit: %w", err)
	}

	labels := getCustomSnapshotLabels(opts.ApplicationPrefix, opts.Org, opts.Repo, commitInfo.SHA, opts.Tag)
	snapshots, err := c.GetKonflux().GetSnapshots(ctx, labels)
	if err != nil {
		return kflx.Snapshot{}, fmt.Errorf("failed to retrieve custom snapshot: %w", err)
	}

	ref := opts.Tag
	if ref == "" {
		ref = commitInfo.SHA
	}

	if len(snapshots) == 0 {
		return kflx.Snapshot{}, fmt.Errorf("no custom snapshots found for %s. Has create-custom-snapshot pipeline succeeded?", ref)
	} else if len(snapshots) > 1 {
		// If there are multiple matching snapshots, return the most recent one with a warning.
		sort.Slice(snapshots, func(i, j int) bool {
			return snapshots[i].Metadata.CreationTimestamp.After(*snapshots[j].Metadata.CreationTimestamp)
		})
		fmt.Fprintf(os.Stderr, "WARNING: Multiple custom snapshots found for %s. Check the PipelineRuns, there may be re-runs. Returning the latest snapshot.\n", ref)
	}

	return snapshots[0], nil
}

func getCustomSnapshotLabels(applicationPrefix, organization, repository, commit, tag string) []string {
	labels := []string{
		"pac.test.appstudio.openshift.io/url-org=" + organization,
		"pac.test.appstudio.openshift.io/url-repository=" + repository,
		"pac.test.appstudio.openshift.io/sha=" + commit,
		"acs-style-snapshot=true",
	}
	if tag == "" {
		return labels
	}
	application := utils.Application{Name: applicationPrefix}.WithVersion(tag)
	productVersion := utils.GetProductVersionFromTag(tag)
	return append(labels,
		"acs-product-version="+productVersion,
		"appstudio.openshift.io/application="+application,
	)
}

