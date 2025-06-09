package helm

import (
	"fmt"
	"project/config"
	"path/filepath"

	"context"
	"os"
	"log"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/cli/values"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/getter"
)

func CreateHelmPod(config *config.Config) error {
	fmt.Println("Creating Helm chart for partner...")

    chartPath := "./../test-helm-charts"     // ./../ (for main test), ./../../ (for unit-test)

	chart, err := loader.Load(chartPath)
    if (err != nil) {
        return fmt.Errorf("failed to load chart: %v", err)
    }

    valueOpts := &values.Options{
        ValueFiles: []string{
            filepath.Join(chartPath, "values.yaml"),
            filepath.Join(chartPath, "releases", config.ReleaseName, "values.yaml"),
        },
    }
    vals, err := valueOpts.MergeValues(getter.All(cli.New()))
    if( err != nil) {
        return fmt.Errorf("failed to merge values: %v", err)
    }

    settings := cli.New()
    actionConfig := new(action.Configuration)
    err = actionConfig.Init(settings.RESTClientGetter(), config.Namespace, os.Getenv("HELM_DRIVER"), log.Printf)
	if (err != nil) {
        return fmt.Errorf("failed to initialize action configuration: %v", err)
    }

    client := action.NewInstall(actionConfig)
    client.ReleaseName = config.ReleaseName // use config.ReleaseName if needed
    client.Namespace = config.Namespace
    client.CreateNamespace = true       // not each time

    release, err := client.RunWithContext(context.Background(), chart, vals)
    if (err != nil) {
        return fmt.Errorf("failed to install chart: %v", err)
    }

    fmt.Printf("Deployed release %s!\n", release.Name)
	return nil
}

func UpdateHelmPod(config *config.Config) error {
	fmt.Println("Updating Helm chart for partner...")
	
    chartPath := "./../test-helm-charts"

	chart, err := loader.Load(chartPath)
    if (err != nil) {
        return fmt.Errorf("failed to load chart: %v", err)
    }

    valueOpts := &values.Options{
        ValueFiles: []string{
            filepath.Join(chartPath, "values.yaml"),
            filepath.Join(chartPath, "releases", config.ReleaseName, "values.yaml"),
        },
    }
    vals, err := valueOpts.MergeValues(getter.All(cli.New()))
    if (err != nil) {
        return fmt.Errorf("failed to merge values: %v", err)
    }

    settings := cli.New()
    actionConfig := new(action.Configuration)
    err = actionConfig.Init(settings.RESTClientGetter(), "default", os.Getenv("HELM_DRIVER"), log.Printf)
	if (err != nil) {
        return fmt.Errorf("failed to initialize action configuration: %v", err)
    }

    client := action.NewUpgrade(actionConfig)
    client.Namespace = config.Namespace

    release, err := client.RunWithContext(context.Background(), config.ReleaseName, chart, vals)
    if (err != nil) {
        return fmt.Errorf("failed to upgrade chart: %v", err)
    }

    fmt.Printf("Deployed release %s!\n", release.Name)

	return nil
}