package helm

import (
	"context"
	"fmt"
	"log"
	// "strconv"
	// "time"

	"helm.sh/helm/v3/pkg/release"

	"project/internal/config"
)

// InstallRelease installs a Helm release for a partner.
func InstallRelease(ctx context.Context, cfg *config.Config) (*release.Release, error) {
	log.Printf("Installing Helm chart for partner '%s' (release: %s) in namespace '%s'...", cfg.PartnerId, cfg.ReleaseName, cfg.K8sClusterNamespace)

	err:= downloadChartFromGitLab(ctx, cfg, cfg.HelmChartPath)
	if err != nil {
		return nil, fmt.Errorf("installation failed: %w", err)
	}

	chart, err := LoadChartFromPath(cfg.HelmChartPath)
	if err != nil {
		return nil, fmt.Errorf("installation failed: %w", err)
	}

	// FOR TESTING ONLY
	// cfg.ReleaseName += strconv.Itoa(int(time.Now().Unix()))
	// FOR TESTING ONLY

	vals, err := MergeReleaseValues(cfg)
	if err != nil {
		return nil, fmt.Errorf("installation failed: %w", err)
	}

	actionConfig, err := NewActionConfig(cfg.K8sClusterNamespace)
	if err != nil {
		return nil, fmt.Errorf("installation failed: %w", err)
	}

	// CreateNamespace=true is mainly for dev/testing
	installClient := NewInstallClient(actionConfig, cfg.ReleaseName, cfg.K8sClusterNamespace, true)

	release, err := installClient.RunWithContext(ctx, chart, vals)
	if err != nil {
		return nil, fmt.Errorf("failed to install chart in cluster for release '%s': %w", cfg.ReleaseName, err)
	}

	removeDirectory(cfg.HelmChartPath)

	log.Printf("Successfully deployed Helm release '%s'!\n", release.Name)
	return release, nil
}

// UpdateRelease upgrades an existing Helm release.
func UpdateRelease(ctx context.Context, cfg *config.Config) (*release.Release, error) {

	err := downloadChartFromGitLab(ctx, cfg, cfg.HelmChartPath)
	if (err != nil) {
		return nil, fmt.Errorf("upgrade failed: %w", err)
	}

	log.Printf("Updating Helm chart for partner '%s' (release: %s) in namespace '%s'...",
		cfg.PartnerId, cfg.ReleaseName, cfg.K8sClusterNamespace)

	chart, err := LoadChartFromPath(cfg.HelmChartPath)
	if err != nil {
		return nil, fmt.Errorf("upgrade failed: %w", err)
	}

	vals, err := MergeReleaseValues(cfg)
	if err != nil {
		return nil, fmt.Errorf("upgrade failed: %w", err)
	}

	actionConfig, err := NewActionConfig(cfg.K8sClusterNamespace)
	if err != nil {
		return nil, fmt.Errorf("upgrade failed: %w", err)
	}

	upgradeClient := NewUpgradeClient(actionConfig, cfg.K8sClusterNamespace)

	release, err := upgradeClient.RunWithContext(ctx, cfg.ReleaseName, chart, vals)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade chart in cluster for release '%s': %w", cfg.ReleaseName, err)
	}

	removeDirectory(cfg.HelmChartPath)

	log.Printf("Successfully upgraded Helm release '%s'!\n", release.Name)
	return release, nil
}
