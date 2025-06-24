package helm

import (
	"fmt"
	"log"
	"os"
	// "time"
	// "path/filepath"
	// "io"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/cli"
)

// NewActionConfig returns a Helm action.Configuration for the given namespace.
func NewActionConfig(namespace string) (*action.Configuration, error) {
	settings := cli.New()
	actionConfig := new(action.Configuration)

	err := actionConfig.Init(settings.RESTClientGetter(), namespace, os.Getenv("HELM_DRIVER"), log.Printf)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Helm action configuration for namespace '%s': %w", namespace, err)
	}
	return actionConfig, nil
}

// NewInstallClient returns a Helm install client.
func NewInstallClient(actionConfig *action.Configuration, releaseName, namespace string, createNamespace bool) *action.Install {
	installClient := action.NewInstall(actionConfig)
	installClient.ReleaseName = releaseName
	installClient.Namespace = namespace
	installClient.CreateNamespace = createNamespace
	// installClient.Timeout = 10 * time.Minute
	// installClient.Wait = true
	return installClient
}

// NewUpgradeClient returns a Helm upgrade client.
func NewUpgradeClient(actionConfig *action.Configuration, namespace string) *action.Upgrade {
	upgradeClient := action.NewUpgrade(actionConfig)
	upgradeClient.Namespace = namespace
	return upgradeClient
}

// // createTempDir creates a new temporary directory and returns its path.
// func createTempDir(prefix string) (string, error) {
// 	tempDir, err := os.MkdirTemp("", prefix)
// 	if err != nil {
// 		return "", fmt.Errorf("failed to create temporary directory: %w", err)
// 	}
// 	log.Printf("Created temporary directory: %s", tempDir)
// 	return tempDir, nil
// }

// // copyFile copies a single file from src to dest.
// func copyFile(src, dest string) error {
// 	in, err := os.Open(src)
// 	if err != nil {
// 		return fmt.Errorf("failed to open source file '%s': %w", src, err)
// 	}
// 	defer in.Close()

// 	out, err := os.Create(dest)
// 	if err != nil {
// 		return fmt.Errorf("failed to create destination file '%s': %w", dest, err)
// 	}
// 	defer out.Close()

// 	_, err = io.Copy(out, in)
// 	if err != nil {
// 		return fmt.Errorf("failed to copy content from '%s' to '%s': %w", src, dest, err)
// 	}
// 	return out.Close()
// }

// // copyDir recursively copies a directory from src to dest.
// func copyDir(src, dest string) error {
// 	src = filepath.Clean(src)
// 	dest = filepath.Clean(dest)

// 	srcInfo, err := os.Stat(src)
// 	if err != nil {
// 		return fmt.Errorf("failed to stat source directory '%s': %w", src, err)
// 	}

// 	if !srcInfo.IsDir() {
// 		return fmt.Errorf("source '%s' is not a directory", src)
// 	}

// 	// Create destination directory
// 	if err := os.MkdirAll(dest, srcInfo.Mode()); err != nil {
// 		return fmt.Errorf("failed to create destination directory '%s': %w", dest, err)
// 	}

// 	// Walk through the source directory
// 	err = filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
// 		if err != nil {
// 			return err // Propagate errors encountered during walk
// 		}

// 		// Calculate relative path from source root
// 		relPath, err := filepath.Rel(src, path)
// 		if err != nil {
// 			return fmt.Errorf("failed to get relative path for '%s' from '%s': %w", path, src, err)
// 		}

// 		destPath := filepath.Join(dest, relPath)

// 		if info.IsDir() {
// 			// Create directory if it doesn't exist
// 			return os.MkdirAll(destPath, info.Mode())
// 		} else {
// 			// Copy file
// 			return copyFile(path, destPath)
// 		}
// 	})

// 	if err != nil {
// 		return fmt.Errorf("failed to copy directory '%s' to '%s': %w", src, dest, err)
// 	}
// 	log.Printf("Copied directory from '%s' to '%s'", src, dest)
// 	return nil
// }

// // deleteDir removes a directory and all its contents.
// func deleteDir(path string) error {
// 	err := os.RemoveAll(path)
// 	if err != nil {
// 		return fmt.Errorf("failed to remove directory '%s': %w", path, err)
// 	}
// 	log.Printf("Deleted directory: %s", path)
// 	return nil
// }