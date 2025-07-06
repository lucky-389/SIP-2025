package helm

import (
	"fmt"
	// "log"
	"os"
	"time"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/cli"
)

// NewActionConfig returns a Helm action.Configuration for the given namespace.
func NewActionConfig(namespace string) (*action.Configuration, error) {
	settings := cli.New()
	actionConfig := new(action.Configuration)

	err := actionConfig.Init(settings.RESTClientGetter(), namespace, os.Getenv("HELM_DRIVER"), func(format string, v ...interface{}) {},)
	if (err != nil) {
		return nil, fmt.Errorf("failed to initialize Helm action configuration for namespace '%s': %w", namespace, err)
	}
	return actionConfig, nil
}

// NewInstallClient returns a Helm install client
func NewInstallClient(actionConfig *action.Configuration, releaseName, namespace string, createNamespace bool) *action.Install {
	installClient := action.NewInstall(actionConfig)
	installClient.ReleaseName = releaseName

	// FOR TESTING ONLY
	installClient.ReleaseName = "qa6-app1"
	// FOR TESTING ONLY

	installClient.Namespace = namespace
	installClient.CreateNamespace = createNamespace
	installClient.Timeout = 300 * time.Second
	installClient.Wait = true
	return installClient
}

// NewUpgradeClient returns a Helm upgrade client.
func NewUpgradeClient(actionConfig *action.Configuration, namespace string) *action.Upgrade {
	upgradeClient := action.NewUpgrade(actionConfig)
	upgradeClient.Namespace = namespace
	return upgradeClient
}
