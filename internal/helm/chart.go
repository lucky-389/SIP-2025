package helm

import (
	"fmt"
	"path/filepath"

	"helm.sh/helm/v3/pkg/chart"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/cli/values"
	"helm.sh/helm/v3/pkg/getter"

	"project/internal/config"
)

// LoadChartFromPath loads a Helm chart from a local path.
func LoadChartFromPath(chartPath string) (*chart.Chart, error) {
	chart, err := loader.Load(chartPath)
	if (err != nil) {
		return nil, fmt.Errorf("failed to load chart from path '%s': %w", chartPath, err)
	}
	return chart, nil
}

// MergeReleaseValues merges base and release-specific values.yaml files.
func MergeReleaseValues(cfg *config.Config) (map[string]interface{}, error) {
	
	// FOR TESTING ONLY
	// temp := cfg.ReleaseName
	// cfg.ReleaseName = "qa6-app1"
	// FOR TESTING ONLY

	valueFiles := []string{
		filepath.Join(cfg.HelmChartPath, "values.yaml"),
		filepath.Join(cfg.HelmChartPath, "releases", cfg.ReleaseName, "values.yaml"),
	}

	// FOR TESTING ONLY
	// cfg.ReleaseName = temp
	// FOR TESTING ONLY

	valueOpts := &values.Options{
		ValueFiles: valueFiles,
	}

	vals, err := valueOpts.MergeValues(getter.All(cli.New()))
	if (err != nil) {
		return nil, fmt.Errorf("failed to merge base and partner-specific values from files %v: %w", valueFiles, err)
	}
	return vals, nil
}

// copy the helm chart from gitlab repository to the local filesystem
// func CopyChartFromGitlab(cfg *config.Config) (error) {

	

// }