package konflux

import (
	"reflect"
	"testing"

	kflx "github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/utils"
)

func TestIsValidCDNArch(t *testing.T) {
	validArches := []string{"x86-64", "s390x", "ppc64le", "aarch64"}
	for _, arch := range validArches {
		if !IsValidCDNArch(arch) {
			t.Errorf("expected arch %q to be valid", arch)
		}
	}

	invalidArches := []string{"arm64", "amd64", "x86", "", "foo"}
	for _, arch := range invalidArches {
		if IsValidCDNArch(arch) {
			t.Errorf("expected arch %q to be invalid", arch)
		}
	}
}

func TestRenderCdnReleaseAarch64(t *testing.T) {
	snapshot := kflx.Snapshot{
		Metadata: kflx.Metadata{
			Name: "acs-4-11--4-11-8-rc-0--20261109t104647z",
			Labels: map[string]string{
				"appstudio.openshift.io/application": "acs-4-11",
				"acs-product-version":                "4.11.8-rc.0",
			},
		},
	}

	release, err := RenderCdnRelease(snapshot, "aarch64", "stage", 1, "rhacs-bot")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	expectedName := "acs-4-11--4-11-8--cdn-stage-aarch64-1"
	if release.Metadata.Name != expectedName {
		t.Errorf("expected release name %q, got %q", expectedName, release.Metadata.Name)
	}

	expectedPlan := "acs-cdn-aarch64-stage-4-11"
	if release.Spec.ReleasePlan != expectedPlan {
		t.Errorf("expected release plan %q, got %q", expectedPlan, release.Spec.ReleasePlan)
	}

	expectedVersion := "4.11.8"
	stagedVersion := release.Spec.Data.Mapping.Components[0].Staged.Version
	if stagedVersion != expectedVersion {
		t.Errorf("expected staged version %q, got %q", expectedVersion, stagedVersion)
	}

	if release.Spec.Data.Mapping.Components[0].Name != "main-4-11" {
		t.Errorf("expected component name %q, got %q", "main-4-11", release.Spec.Data.Mapping.Components[0].Name)
	}

	// RC suffixes must be stripped from the version label.
	if release.Metadata.Labels[ACSReleaseVersionLabel] != expectedVersion {
		t.Errorf("expected version label %q, got %q", expectedVersion, release.Metadata.Labels[ACSReleaseVersionLabel])
	}

	if release.Metadata.Labels[ACSCdnArchLabel] != "aarch64" {
		t.Errorf("expected CDN arch label %q, got %q", "aarch64", release.Metadata.Labels[ACSCdnArchLabel])
	}

	if got := release.Metadata.Labels[ACSReleaseTypeLabel]; got != "cdn" {
		t.Errorf("expected release type label %q, got %q", "cdn", got)
	}
	if got := release.Metadata.Labels[ACSReleaseEnvironmentLabel]; got != "stage" {
		t.Errorf("expected environment label %q, got %q", "stage", got)
	}

	// 4.11.8 is a patch release, so the errata type must be RHBA.
	if release.Spec.Data.ReleaseNotes.Type != "RHBA" {
		t.Errorf("expected release note type RHBA, got %q", release.Spec.Data.ReleaseNotes.Type)
	}

	expectedReferences := []string{
		"https://access.redhat.com/downloads/content/980",
		"https://docs.redhat.com/en/documentation/red_hat_advanced_cluster_security_for_kubernetes/4.11/html-single/release_notes/index#about-this-release-4118_release-notes-411",
	}
	if !reflect.DeepEqual(release.Spec.Data.ReleaseNotes.References, expectedReferences) {
		t.Errorf("expected references %v, got %v", expectedReferences, release.Spec.Data.ReleaseNotes.References)
	}
}

func TestRenderCdnReleasePlanNameAarch64(t *testing.T) {
	// The release plan name must match the ReleasePlanAdmission names
	// managed in konflux-release-data.
	tests := []struct {
		env      string
		expected string
	}{
		{env: "stage", expected: "acs-cdn-aarch64-stage-4-11"},
		{env: "prod", expected: "acs-cdn-aarch64-prod-4-11"},
	}
	for _, test := range tests {
		t.Run(test.env, func(t *testing.T) {
			version, err := utils.NewVersion("4.11.8")
			if err != nil {
				t.Fatalf("failed to parse version: %v", err)
			}
			plan := renderCdnReleasePlanName("aarch64", test.env, version)
			if plan != test.expected {
				t.Errorf("expected plan %q, got %q", test.expected, plan)
			}
		})
	}
}
