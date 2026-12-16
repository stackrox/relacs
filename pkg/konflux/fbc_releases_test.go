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

func fbcSnapshot(name, application, component string, created time.Time, annotations map[string]string) kflx.Snapshot {
	return kflx.Snapshot{
		Metadata: kflx.Metadata{
			Name:              name,
			Namespace:         config.KonfluxTenant,
			CreationTimestamp: &created,
			Annotations:       annotations,
		},
		Spec: kflx.SnapshotSpec{
			Application: application,
			Components: []kflx.SnapshotComponent{
				{Name: component, ContainerImage: "quay.io/example/" + component},
			},
		},
	}
}

func TestRenderFbcReleasePlanName(t *testing.T) {
	tests := []struct {
		application string
		environment string
		want        string
	}{
		{application: "acs-operator-index-ocp-v4-14", environment: "stage", want: "acs-operator-index-stage-ocp-v4-14"},
		{application: "acs-operator-index-ocp-v4-14", environment: "prod", want: "acs-operator-index-prod-ocp-v4-14"},
	}

	for _, test := range tests {
		got, err := renderFbcReleasePlanName(test.application, test.environment)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if got != test.want {
			t.Errorf("application %q, environment %q: got %q, want %q", test.application, test.environment, got, test.want)
		}
	}

	if _, err := renderFbcReleasePlanName("acs-4-11", "stage"); err == nil {
		t.Error("expected an error for an application without the operator-index prefix")
	}
}

func TestRenderFbcRelease(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	snapshot := fbcSnapshot("operator-index-ocp-v4-14-snapshot-abcde", "acs-operator-index-ocp-v4-14", "operator-index-ocp-v4-14", created, nil)
	now := time.Date(2026, 12, 16, 9, 30, 0, 0, time.UTC)

	release, err := RenderFbcRelease(snapshot, "stage", fbcTestCommit, "tmartens", now)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedName := "acs-operator-index-ocp-v4-14-20261216-stage-0123456"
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

func TestRenderFbcReleaseCropsName(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	snapshot := fbcSnapshot("snapshot-xyz", "acs-operator-index-ocp-v4-100", "operator-index-ocp-v4-100", created, nil)
	now := time.Date(2026, 12, 16, 9, 30, 0, 0, time.UTC)

	release, err := RenderFbcRelease(snapshot, "stage", fbcTestCommit, "tmartens", now)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(release.Metadata.Name) > 51 {
		t.Errorf("expected release name to be cropped to 51 characters, got %d: %q", len(release.Metadata.Name), release.Metadata.Name)
	}
	want := "acs-operator-index-ocp-v4-100-20261216-stage-0123456"
	if release.Metadata.Name != want[:51] {
		t.Errorf("expected release name %q, got %q", want[:51], release.Metadata.Name)
	}
}

func TestSelectFbcSnapshots(t *testing.T) {
	older := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	original := fbcSnapshot("operator-index-ocp-v4-14-snapshot-original", "acs-operator-index-ocp-v4-14", "operator-index-ocp-v4-14", older, nil)
	secondRun := fbcSnapshot("operator-index-ocp-v4-14-snapshot-second", "acs-operator-index-ocp-v4-14", "operator-index-ocp-v4-14", newer, nil)
	other := fbcSnapshot("operator-index-ocp-v4-15-snapshot-xyz", "acs-operator-index-ocp-v4-15", "operator-index-ocp-v4-15", older, nil)
	copySnapshot := fbcSnapshot("operator-index-ocp-v4-14-snapshot-copy", "acs-operator-index-ocp-v4-14", "operator-index-ocp-v4-14", newer, map[string]string{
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
			Application: "acs-4-11",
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
		"operator-index-ocp-v4-14": fbcSnapshot("snapshot-4-14", "acs-operator-index-ocp-v4-14", "operator-index-ocp-v4-14", created, nil),
	}

	if err := validateFbcSnapshots([]string{"operator-index-ocp-v4-14"}, selected); err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	err := validateFbcSnapshots([]string{"operator-index-ocp-v4-14", "operator-index-ocp-v4-15"}, selected)
	if err == nil || !strings.Contains(err.Error(), "operator-index-ocp-v4-15") {
		t.Errorf("expected an error naming the missing component, got %v", err)
	}

	extra := map[string]kflx.Snapshot{
		"operator-index-ocp-v4-14": fbcSnapshot("snapshot-4-14", "acs-operator-index-ocp-v4-14", "operator-index-ocp-v4-14", created, nil),
		"operator-index-ocp-v4-99": fbcSnapshot("snapshot-4-99", "acs-operator-index-ocp-v4-99", "operator-index-ocp-v4-99", created, nil),
	}
	err = validateFbcSnapshots([]string{"operator-index-ocp-v4-14"}, extra)
	if err == nil || !strings.Contains(err.Error(), "operator-index-ocp-v4-99") {
		t.Errorf("expected an error naming the unexpected component, got %v", err)
	}
}

func TestRenderFbcReleaseYAML(t *testing.T) {
	created := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	snapshot := fbcSnapshot("operator-index-ocp-v4-14-snapshot-abcde", "acs-operator-index-ocp-v4-14", "operator-index-ocp-v4-14", created, nil)
	now := time.Date(2026, 12, 16, 9, 30, 0, 0, time.UTC)

	release, err := RenderFbcRelease(snapshot, "stage", fbcTestCommit, "tmartens", now)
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
		"  name: acs-operator-index-ocp-v4-14-20261216-stage-0123456",
		"  namespace: " + config.KonfluxTenant,
		"    release.appstudio.openshift.io/author: tmartens",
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

func TestShortSHA(t *testing.T) {
	if got := shortSHA(fbcTestCommit); got != "0123456" {
		t.Errorf("expected %q, got %q", "0123456", got)
	}
	if got := shortSHA("abc"); got != "abc" {
		t.Errorf("expected %q, got %q", "abc", got)
	}
}
