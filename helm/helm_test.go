// helm/helm_test.go
package helm

import (
	// "context"
	// "fmt"
	// "path/filepath"
	"testing"
	// "time"
	"os"
	"log"

	"project/config"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/cli"
)

// getActionConfig returns an initialized action.Configuration pointing at the "default" namespace.
// It assumes your KUBECONFIG (or default) is already set to a cluster where you can install Helm charts.
func getActionConfig(t *testing.T) *action.Configuration {
	t.Helper()

	settings := cli.New()
	actionConfig := new(action.Configuration)
	if err := actionConfig.Init(
		settings.RESTClientGetter(),
		"default",         // namespace
		os.Getenv("HELM_DRIVER"), // usually empty or "secret"
		log.Printf,
	); err != nil {
		t.Fatalf("failed to init Helm action configuration: %v", err)
	}
	return actionConfig
}

func TestCreateAndUninstallHelmPod(t *testing.T) {
	// 1) Generate a unique release name so tests don’t clash if run in parallel.
	releaseName := "qa6-app1"

	// 2) Ensure the relative path to your chart is correct.
	//    Tests are running from helm/, so "../test-helm-charts" must exist.
	chartPath := "./../../test-helm-charts"
	if _, err := os.Stat(chartPath); err != nil {
		t.Fatalf("cannot find chart directory %q: %v", chartPath, err)
	}

	// 3) Prepare a minimal config.Config with the ReleaseName.
	cfg := &config.Config{
		ReleaseName: releaseName,
	}

	// 4) Call CreateHelmPod → installs the chart.
	if err := CreateHelmPod(cfg); err != nil {
		t.Fatalf("CreateHelmPod failed: %v", err)
	}

	// 5) Verify the release actually exists in Helm’s storage.
	actionConfig := getActionConfig(t)
	getClient := action.NewGet(actionConfig)
	rel, err := getClient.Run(releaseName)
	if err != nil {
		t.Fatalf("expected to find release %q, but got error: %v", releaseName, err)
	}
	// Basic sanity check: release.Name should match
	if rel.Name != releaseName {
		t.Errorf("unexpected release.Name: got %q, want %q", rel.Name, releaseName)
	}

	// Optionally: verify that at least one Pod is running under that release’s labels.
	// (Skipping here, but you could use a Kubernetes client-go call to check pods with label "app=<chartName>")

	// 6) Uninstall the release so we clean up.
	uninstallClient := action.NewUninstall(actionConfig)
	if _, err := uninstallClient.Run(releaseName); err != nil {
		t.Fatalf("failed to uninstall release %q: %v", releaseName, err)
	}

	// 7) Finally, ensure the release is gone.
	_, err = getClient.Run(releaseName)
	if err == nil {
		t.Errorf("expected release %q to be deleted, but it still exists", releaseName)
	}
}
