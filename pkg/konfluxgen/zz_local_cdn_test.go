package konfluxgen

import (
	"path/filepath"
	"testing"

	gosemver "github.com/coreos/go-semver/semver"
)

// Scratch helper: regenerates the CDN RPA + ReleasePlan into .konflux from a local
// serverless-operator checkout, without cloning openshift/release or pushing branches.
//
//	go test ./pkg/konfluxgen/ -run TestLocalGenerateCDN -count=1 -v
func TestLocalGenerateCDN(t *testing.T) {
	const soBranch = "release-1.37"
	const firstRelease = "1.37.0"

	soDir := "../../openshift-knative/serverless-operator"
	csvPath := filepath.Join(soDir, "olm-catalog", "serverless-operator", "manifests", "serverless-operator.clusterserviceversion.yaml")

	csv, err := loadClusterServiceVerion(csvPath)
	if err != nil {
		t.Fatalf("load CSV: %v", err)
	}

	cfg := Config{
		ApplicationName:     AppName(soBranch),
		ResourcesOutputPath: "../../.konflux",
		ComponentReleasePlanConfig: &ComponentReleasePlanConfig{
			FirstRelease: gosemver.New(firstRelease),
		},
	}

	version := consistentVersion(cfg, csv).String()
	t.Logf("generating CDN CRs for %s (%s)", cfg.ApplicationName, version)

	if err := GenerateCDNReleasePlanAdmission(cfg, csv); err != nil {
		t.Fatalf("generate CDN RPA: %v", err)
	}
	if err := GenerateCDNReleasePlans(cfg.ResourcesOutputPath, cfg.ApplicationName, version); err != nil {
		t.Fatalf("generate CDN ReleasePlan: %v", err)
	}
}
