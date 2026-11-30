package konfluxgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blang/semver/v4"
	gosemver "github.com/coreos/go-semver/semver"
	"github.com/operator-framework/api/pkg/lib/version"
	operatorsv1alpha1 "github.com/operator-framework/api/pkg/operators/v1alpha1"
)

func cdnTestConfig(t *testing.T) (Config, *operatorsv1alpha1.ClusterServiceVersion) {
	t.Helper()

	csv := &operatorsv1alpha1.ClusterServiceVersion{
		Spec: operatorsv1alpha1.ClusterServiceVersionSpec{
			Version: version.OperatorVersion{Version: semver.MustParse("1.37.4")},
			RelatedImages: []operatorsv1alpha1.RelatedImage{{
				Name:  "kn-client-cli-artifacts",
				Image: prodRegistry + "/kn-client-cli-artifacts-rhel9@sha256:0000000000000000000000000000000000000000000000000000000000000000",
			}, {
				Name:  "serverless-operator",
				Image: prodRegistry + "/serverless-rhel9-operator@sha256:1111111111111111111111111111111111111111111111111111111111111111",
			}},
		},
	}

	cfg := Config{
		ApplicationName:     AppName("release-1.37"),
		ResourcesOutputPath: t.TempDir(),
		ComponentReleasePlanConfig: &ComponentReleasePlanConfig{
			FirstRelease: gosemver.New("1.37.0"),
		},
	}

	return cfg, csv
}

func TestGenerateCDNReleasePlanAdmission(t *testing.T) {
	cfg, csv := cdnTestConfig(t)

	if err := GenerateCDNReleasePlanAdmission(cfg, csv); err != nil {
		t.Fatalf("GenerateCDNReleasePlanAdmission: %v", err)
	}

	tests := []struct {
		file     string
		contains []string
	}{{
		file: "serverless-operator-137-1374-cdn-prod.yaml",
		contains: []string{
			"name: serverless-operator-137-1374-cdn-prod",
			"- serverless-operator-137",
			"policy: registry-ocp-serverless-prod",
			"repository: registry.redhat.io/openshift-serverless-1/kn-client-cli-artifacts-rhel9",
			"- name: kn-client-cli-artifacts-117",
			"env: production",
			"intention: production",
			"serviceAccountName: release-developer-portal",
			"pipelines/managed/push-artifacts-to-cdn/push-artifacts-to-cdn.yaml",
			`productVersionName: "1.37.4"`,
		},
	}, {
		file: "serverless-operator-137-1374-cdn-stage.yaml",
		contains: []string{
			"name: serverless-operator-137-1374-cdn-stage",
			// Stage deliberately runs the prod policy.
			"policy: registry-ocp-serverless-prod",
			"repository: registry.stage.redhat.io/openshift-serverless-1/kn-client-cli-artifacts-rhel9",
			"env: stage",
			"intention: staging",
			"serviceAccountName: release-developer-portal-stage",
		},
	}}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(cfg.ResourcesOutputPath, ReleasePlanAdmissionsDirectoryName, tt.file))
			if err != nil {
				t.Fatalf("read generated RPA: %v", err)
			}
			got := string(b)
			for _, want := range tt.contains {
				if !strings.Contains(got, want) {
					t.Errorf("generated RPA missing %q:\n%s", want, got)
				}
			}
		})
	}
}

// The CDN RPA maps a single component, so a CSV without the CLI artifacts image
// must fail loudly rather than emit an RPA with an empty mapping.
func TestGenerateCDNReleasePlanAdmissionWithoutCLIArtifacts(t *testing.T) {
	cfg, csv := cdnTestConfig(t)
	csv.Spec.RelatedImages = csv.Spec.RelatedImages[1:]

	if err := GenerateCDNReleasePlanAdmission(cfg, csv); err == nil {
		t.Fatal("expected an error when the CLI artifacts component is absent, got nil")
	}
}

func TestGenerateCDNReleasePlans(t *testing.T) {
	outputPath := t.TempDir()

	if err := GenerateCDNReleasePlans(outputPath, AppName("release-1.37"), "1.37.4"); err != nil {
		t.Fatalf("GenerateCDNReleasePlans: %v", err)
	}

	for _, name := range []string{"serverless-operator-137-1374-cdn-prod", "serverless-operator-137-1374-cdn-stage"} {
		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(outputPath, ReleasePlansDirName, name+".yaml"))
			if err != nil {
				t.Fatalf("read generated ReleasePlan: %v", err)
			}
			got := string(b)
			want := []string{
				"name: " + name,
				"release.appstudio.openshift.io/releasePlanAdmission: '" + name + "'",
				"release.appstudio.openshift.io/auto-release: 'false'",
				"application: serverless-operator-137",
				// major.minor only, and not backslash-escaped.
				"https://docs.redhat.com/documentation/en-us/red_hat_openshift_serverless/1.37/",
				`synopsis: "Red Hat OpenShift Serverless Client CLI 1.37.4."`,
			}
			for _, w := range want {
				if !strings.Contains(got, w) {
					t.Errorf("generated ReleasePlan missing %q:\n%s", w, got)
				}
			}
		})
	}
}
