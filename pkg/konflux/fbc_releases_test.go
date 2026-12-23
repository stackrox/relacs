package konflux

import (
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	kflx "github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/config"
)

const fbcTestCommit = "0123456789abcdef0123456789abcdef01234567"

func fbcSnapshot(name, component string, created time.Time, annotations map[string]string) kflx.Snapshot {
	return kflx.Snapshot{
		Metadata: kflx.Metadata{
			Name:              name,
			Namespace:         config.KonfluxTenant,
			CreationTimestamp: &created,
			Annotations:       annotations,
		},
		Spec: kflx.SnapshotSpec{
			Components: []kflx.SnapshotComponent{
				{Name: component, ContainerImage: "quay.io/example/" + component},
			},
		},
	}
}

func TestOcpVersionFromComponent(t *testing.T) {
	got, err := ocpVersionFromComponent("operator-index-ocp-v4-16")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got != "v4-16" {
		t.Errorf("expected %q, got %q", "v4-16", got)
	}

	for _, component := range []string{"operator-index-ocp-", "main", "operator-index"} {
		if _, err := ocpVersionFromComponent(component); err == nil {
			t.Errorf("expected an error for component %q", component)
		}
	}
}

func TestRenderFbcRelease(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	snapshot := fbcSnapshot("operator-index-ocp-v4-14-snapshot-abcde", "operator-index-ocp-v4-14", created, nil)
	now := time.Date(2026, 12, 16, 9, 30, 0, 0, time.UTC)

	release, err := RenderFbcRelease(snapshot, "operator-index-ocp-v4-14", "stage", fbcTestCommit, "tmartens", now)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedName := "acs-fbc-stage-v4-14-0123456"
	if release.Metadata.Name != expectedName {
		t.Errorf("expected release name %q, got %q", expectedName, release.Metadata.Name)
	}
	if release.Metadata.Namespace != config.KonfluxTenant {
		t.Errorf("expected namespace %q, got %q", config.KonfluxTenant, release.Metadata.Namespace)
	}
	expectedPlan := "acs-operator-index-stage-ocp-v4-14"
	if release.Spec.ReleasePlan != expectedPlan {
		t.Errorf("expected release plan %q, got %q", expectedPlan, release.Spec.ReleasePlan)
	}
	if release.Spec.Snapshot != snapshot.Metadata.Name {
		t.Errorf("expected snapshot %q, got %q", snapshot.Metadata.Name, release.Spec.Snapshot)
	}
	if release.Metadata.Labels[KonfluxAuthorLabel] != "tmartens" {
		t.Errorf("expected author label %q, got %q", "tmartens", release.Metadata.Labels[KonfluxAuthorLabel])
	}
	if got := release.Metadata.Labels[ACSReleaseCommitLabel]; got != fbcTestCommit {
		t.Errorf("expected commit label %q, got %q", fbcTestCommit, got)
	}
	if got := release.Metadata.Labels[ACSReleaseTypeLabel]; got != "fbc" {
		t.Errorf("expected release type label %q, got %q", "fbc", got)
	}
	if got := release.Metadata.Labels[ACSReleaseEnvironmentLabel]; got != "stage" {
		t.Errorf("expected environment label %q, got %q", "stage", got)
	}
	if release.Metadata.Annotations[AuthorAnnotation] != "tmartens" {
		t.Errorf("expected author annotation %q, got %q", "tmartens", release.Metadata.Annotations[AuthorAnnotation])
	}
	if got := release.Metadata.Annotations[GeneratedTimestampAnnotation]; got != now.Format(time.RFC3339) {
		t.Errorf("expected generated timestamp %q, got %q", now.Format(time.RFC3339), got)
	}
	if got := release.Metadata.Annotations[VersionAnnotation]; got == "" {
		t.Error("expected non-empty relacs version annotation")
	}
}

func TestRenderFbcReleaseProd(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	snapshot := fbcSnapshot("operator-index-ocp-v4-16-snapshot-abcde", "operator-index-ocp-v4-16", created, nil)
	now := time.Date(2026, 12, 16, 9, 30, 0, 0, time.UTC)

	release, err := RenderFbcRelease(snapshot, "operator-index-ocp-v4-16", "prod", fbcTestCommit, "tmartens", now)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if expected := "acs-fbc-prod-v4-16-0123456"; release.Metadata.Name != expected {
		t.Errorf("expected release name %q, got %q", expected, release.Metadata.Name)
	}
	if expected := "acs-operator-index-prod-ocp-v4-16"; release.Spec.ReleasePlan != expected {
		t.Errorf("expected release plan %q, got %q", expected, release.Spec.ReleasePlan)
	}
	if got := release.Metadata.Labels[ACSReleaseEnvironmentLabel]; got != "prod" {
		t.Errorf("expected environment label %q, got %q", "prod", got)
	}
}

func TestRenderFbcReleaseYAML(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	snapshot := fbcSnapshot("operator-index-ocp-v4-14-snapshot-abcde", "operator-index-ocp-v4-14", created, nil)
	now := time.Date(2026, 12, 16, 9, 30, 0, 0, time.UTC)

	release, err := RenderFbcRelease(snapshot, "operator-index-ocp-v4-14", "stage", fbcTestCommit, "tmartens", now)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	out, err := yaml.Marshal(release)
	if err != nil {
		t.Fatalf("failed to marshal release: %v", err)
	}
	want := []string{
		"kind: Release",
		"apiVersion: appstudio.redhat.com/v1alpha1",
		"  name: acs-fbc-stage-v4-14-0123456",
		"  namespace: " + config.KonfluxTenant,
		"    release.appstudio.openshift.io/author: tmartens",
		"    " + ACSReleaseCommitLabel + ": " + fbcTestCommit,
		"    " + AuthorAnnotation + ": tmartens",
		"    " + GeneratedTimestampAnnotation + ": \"2026-12-16T09:30:00Z\"",
		"    " + VersionAnnotation + ":",
		"  releasePlan: acs-operator-index-stage-ocp-v4-14",
		"  snapshot: operator-index-ocp-v4-14-snapshot-abcde",
	}
	rendered := string(out)
	for _, line := range want {
		if !strings.Contains(rendered, line) {
			t.Errorf("expected rendered YAML to contain %q, got:\n%s", line, rendered)
		}
	}
}

func TestSelectFbcSnapshots(t *testing.T) {
	older := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	original := fbcSnapshot("operator-index-ocp-v4-14-snapshot-original", "operator-index-ocp-v4-14", older, nil)
	secondRun := fbcSnapshot("operator-index-ocp-v4-14-snapshot-second", "operator-index-ocp-v4-14", newer, nil)
	other := fbcSnapshot("operator-index-ocp-v4-15-snapshot-xyz", "operator-index-ocp-v4-15", older, nil)
	copySnapshot := fbcSnapshot("operator-index-ocp-v4-14-snapshot-copy", "operator-index-ocp-v4-14", newer, map[string]string{
		OriginalSnapshotAnnotation: "operator-index-ocp-v4-14-snapshot-original",
	})

	selected, err := selectFbcSnapshots([]kflx.Snapshot{original, secondRun, other, copySnapshot})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(selected) != 2 {
		t.Fatalf("expected 2 selected snapshots, got %d", len(selected))
	}
	if selected["operator-index-ocp-v4-14"].Metadata.Name != secondRun.Metadata.Name {
		t.Errorf("expected newest snapshot %q, got %q", secondRun.Metadata.Name, selected["operator-index-ocp-v4-14"].Metadata.Name)
	}
	if selected["operator-index-ocp-v4-15"].Metadata.Name != other.Metadata.Name {
		t.Errorf("expected snapshot %q, got %q", other.Metadata.Name, selected["operator-index-ocp-v4-15"].Metadata.Name)
	}
}

func TestSelectFbcSnapshotsNoFbcComponent(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	unrelated := kflx.Snapshot{
		Metadata: kflx.Metadata{
			Name:              "acs-4-11-snapshot",
			CreationTimestamp: &created,
		},
		Spec: kflx.SnapshotSpec{
			Components: []kflx.SnapshotComponent{
				{Name: "main", ContainerImage: "quay.io/example/main"},
			},
		},
	}

	if _, err := selectFbcSnapshots([]kflx.Snapshot{unrelated}); err == nil {
		t.Error("expected an error for a snapshot without an operator-index component")
	}
}

func TestSelectFbcSnapshotsEmpty(t *testing.T) {
	if _, err := selectFbcSnapshots(nil); err == nil {
		t.Error("expected an error when no snapshots are given")
	}
}

func TestValidateFbcSnapshots(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	selected := map[string]kflx.Snapshot{
		"operator-index-ocp-v4-14": fbcSnapshot("snapshot-4-14", "operator-index-ocp-v4-14", created, nil),
	}

	if err := validateFbcSnapshots([]string{"operator-index-ocp-v4-14"}, selected); err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	err := validateFbcSnapshots([]string{"operator-index-ocp-v4-14", "operator-index-ocp-v4-15"}, selected)
	if err == nil || !strings.Contains(err.Error(), "operator-index-ocp-v4-15") {
		t.Errorf("expected an error naming the missing component, got %v", err)
	}

	extra := map[string]kflx.Snapshot{
		"operator-index-ocp-v4-14": fbcSnapshot("snapshot-4-14", "operator-index-ocp-v4-14", created, nil),
		"operator-index-ocp-v4-99": fbcSnapshot("snapshot-4-99", "operator-index-ocp-v4-99", created, nil),
	}
	err = validateFbcSnapshots([]string{"operator-index-ocp-v4-14"}, extra)
	if err == nil || !strings.Contains(err.Error(), "operator-index-ocp-v4-99") {
		t.Errorf("expected an error naming the unexpected component, got %v", err)
	}
}

func fbcPipelineRun(name, component string, created time.Time, state string) kflx.PipelineRun {
	var conditionStatus string
	switch state {
	case "succeeded":
		conditionStatus = "True"
	case "failed":
		conditionStatus = "False"
	default:
		conditionStatus = "Unknown"
	}
	return kflx.PipelineRun{
		Metadata: kflx.Metadata{
			Name:              name,
			CreationTimestamp: &created,
			Labels: map[string]string{
				"appstudio.openshift.io/component": component,
			},
		},
		Status: kflx.PipelineRunStatus{
			Conditions: []kflx.PipelineRunCondition{{Type: "Succeeded", Status: conditionStatus}},
		},
	}
}

func TestLatestPipelineRunsPerComponent(t *testing.T) {
	older := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	first := fbcPipelineRun("operator-index-ocp-v4-14-on-push-first", "operator-index-ocp-v4-14", older, "succeeded")
	second := fbcPipelineRun("operator-index-ocp-v4-14-on-push-second", "operator-index-ocp-v4-14", newer, "failed")
	other := fbcPipelineRun("operator-index-ocp-v4-15-on-push-first", "operator-index-ocp-v4-15", older, "succeeded")

	latest := LatestPipelineRunsPerComponent([]kflx.PipelineRun{first, second, other})

	if len(latest) != 2 {
		t.Fatalf("expected 2 components, got %d", len(latest))
	}
	if len(latest["operator-index-ocp-v4-14"]) != 1 || latest["operator-index-ocp-v4-14"][0].Metadata.Name != second.Metadata.Name {
		t.Errorf("expected newest pipeline run %q, got %v", second.Metadata.Name, latest["operator-index-ocp-v4-14"])
	}
	if len(latest["operator-index-ocp-v4-15"]) != 1 || latest["operator-index-ocp-v4-15"][0].Metadata.Name != other.Metadata.Name {
		t.Errorf("expected pipeline run %q, got %v", other.Metadata.Name, latest["operator-index-ocp-v4-15"])
	}
}

func TestLatestPipelineRunsPerComponentKeepsTies(t *testing.T) {
	older := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	tied := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	first := fbcPipelineRun("operator-index-ocp-v4-14-on-push-first", "operator-index-ocp-v4-14", older, "succeeded")
	tiedA := fbcPipelineRun("operator-index-ocp-v4-14-on-push-a", "operator-index-ocp-v4-14", tied, "succeeded")
	tiedB := fbcPipelineRun("operator-index-ocp-v4-14-on-push-b", "operator-index-ocp-v4-14", tied, "failed")

	// The tied runs arrive in arbitrary order: the newest one replaces the
	// older run, and the second tied run must be kept alongside the first.
	latest := LatestPipelineRunsPerComponent([]kflx.PipelineRun{first, tiedA, tiedB})

	if got := latest["operator-index-ocp-v4-14"]; len(got) != 2 {
		t.Fatalf("expected 2 tied newest pipeline runs, got %v", got)
	}

	latest = LatestPipelineRunsPerComponent([]kflx.PipelineRun{tiedB, first, tiedA})
	if got := latest["operator-index-ocp-v4-14"]; len(got) != 2 {
		t.Fatalf("expected 2 tied newest pipeline runs regardless of order, got %v", got)
	}
}

func TestValidateFbcPipelineRuns(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	succeeded := fbcPipelineRun("operator-index-ocp-v4-14-on-push-abcde", "operator-index-ocp-v4-14", created, "succeeded")

	err := validateFbcPipelineRuns([]string{"operator-index-ocp-v4-14"}, map[string][]kflx.PipelineRun{
		"operator-index-ocp-v4-14": {succeeded},
	})
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	err = validateFbcPipelineRuns([]string{"operator-index-ocp-v4-14", "operator-index-ocp-v4-15"}, map[string][]kflx.PipelineRun{
		"operator-index-ocp-v4-14": {succeeded},
	})
	if err == nil || !strings.Contains(err.Error(), "operator-index-ocp-v4-15") {
		t.Errorf("expected an error naming the missing component, got %v", err)
	}

	failed := fbcPipelineRun("operator-index-ocp-v4-15-on-push-abcde", "operator-index-ocp-v4-15", created, "failed")
	err = validateFbcPipelineRuns([]string{"operator-index-ocp-v4-14", "operator-index-ocp-v4-15"}, map[string][]kflx.PipelineRun{
		"operator-index-ocp-v4-14": {succeeded},
		"operator-index-ocp-v4-15": {failed},
	})
	if err == nil || !strings.Contains(err.Error(), "operator-index-ocp-v4-15 (failed)") {
		t.Errorf("expected an error naming the failed component with its state, got %v", err)
	}

	inProgress := fbcPipelineRun("operator-index-ocp-v4-15-on-push-abcde", "operator-index-ocp-v4-15", created, "in-progress")
	err = validateFbcPipelineRuns([]string{"operator-index-ocp-v4-15"}, map[string][]kflx.PipelineRun{
		"operator-index-ocp-v4-15": {inProgress},
	})
	if err == nil || !strings.Contains(err.Error(), "operator-index-ocp-v4-15 (in-progress)") {
		t.Errorf("expected an error naming the in-progress component with its state, got %v", err)
	}

	tiedFailed := fbcPipelineRun("operator-index-ocp-v4-15-on-push-a", "operator-index-ocp-v4-15", created, "failed")
	tiedSucceeded := fbcPipelineRun("operator-index-ocp-v4-15-on-push-b", "operator-index-ocp-v4-15", created, "succeeded")
	err = validateFbcPipelineRuns([]string{"operator-index-ocp-v4-15"}, map[string][]kflx.PipelineRun{
		"operator-index-ocp-v4-15": {tiedFailed, tiedSucceeded},
	})
	if err == nil || !strings.Contains(err.Error(), "multiple pipeline runs tied for the newest") {
		t.Errorf("expected an error for tied newest pipeline runs, got %v", err)
	}

	unexpected := fbcPipelineRun("operator-index-ocp-v4-99-on-push-abcde", "operator-index-ocp-v4-99", created, "succeeded")
	err = validateFbcPipelineRuns([]string{"operator-index-ocp-v4-14"}, map[string][]kflx.PipelineRun{
		"operator-index-ocp-v4-14": {succeeded},
		"operator-index-ocp-v4-99": {unexpected},
	})
	if err == nil || !strings.Contains(err.Error(), "operator-index-ocp-v4-99") {
		t.Errorf("expected an error naming the unexpected component, got %v", err)
	}
}

func TestNewestPipelineRunBreaksTiesByName(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	runA := fbcPipelineRun("operator-index-ocp-v4-14-on-push-aaa", "operator-index-ocp-v4-14", created, "succeeded")
	runB := fbcPipelineRun("operator-index-ocp-v4-14-on-push-zzz", "operator-index-ocp-v4-14", created, "failed")

	if got := newestPipelineRun([]kflx.PipelineRun{runA, runB}); got.Metadata.Name != runB.Metadata.Name {
		t.Errorf("expected tie broken towards %q, got %q", runB.Metadata.Name, got.Metadata.Name)
	}
	if got := newestPipelineRun([]kflx.PipelineRun{runB, runA}); got.Metadata.Name != runB.Metadata.Name {
		t.Errorf("expected tie broken towards %q regardless of order, got %q", runB.Metadata.Name, got.Metadata.Name)
	}
}

func TestShortSHA(t *testing.T) {
	if got := shortSHA(fbcTestCommit); got != "0123456" {
		t.Errorf("expected %q, got %q", "0123456", got)
	}
	if got := shortSHA("abc"); got != "abc" {
		t.Errorf("expected %q, got %q", "abc", got)
	}
}
