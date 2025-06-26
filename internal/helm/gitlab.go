package helm

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"project/internal/config"
)

func downloadChartFromGitLab(ctx context.Context, cfg *config.Config, destDir string) (error) {
    // Use path parameter to download only the specific folder
    archiveURL := fmt.Sprintf(
        "%s/projects/%s/repository/archive.tar.gz?ref=%s&path=%s",
        cfg.GitlabBaseUrl,
        cfg.GitlabProjectID,
        cfg.GitlabBranchName,
        cfg.HelmChartPath, // Download only this folder
    )

    req, err := http.NewRequestWithContext(ctx, "GET", archiveURL, nil)
    if err != nil {
        return fmt.Errorf("creating GitLab request: %w", err)
    }
    req.Header.Set("PRIVATE-TOKEN", cfg.GitlabAccessToken)

    client := &http.Client{Timeout: 30 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return fmt.Errorf("downloading archive: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("GitLab API status %d", resp.StatusCode)
    }

    return extractTarGzOptimized(resp.Body, destDir)
}

func extractTarGzOptimized(gzipStream io.Reader, destDir string) error {
    if err := os.MkdirAll(destDir, 0755); err != nil {
        return fmt.Errorf("mkdir %s: %w", destDir, err)
    }

    gzReader, err := gzip.NewReader(gzipStream)
    if err != nil {
        return fmt.Errorf("gzip reader: %w", err)
    }
    defer gzReader.Close()

    tarReader := tar.NewReader(gzReader)
    for {
        hdr, err := tarReader.Next()
        if err == io.EOF {
            break
        }
        if err != nil {
            return fmt.Errorf("tarstream: %w", err)
        }

        // With path parameter, we get only test-helm-charts content
        parts := strings.SplitN(hdr.Name, "/", 2)
        if len(parts) < 2 {
            continue
        }
        
		if (parts[1] == "") {
			continue
		}
        targetPath := parts[1]

        switch hdr.Typeflag {
        case tar.TypeDir:
            if err := os.MkdirAll(targetPath, 0755); err != nil {
                return fmt.Errorf("mkdir %s: %w", targetPath, err)
            }
        case tar.TypeReg:
            if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
                return fmt.Errorf("mkdir parent %s: %w", targetPath, err)
            }
            outFile, err := os.Create(targetPath)
            if err != nil {
                return fmt.Errorf("create %s: %w", targetPath, err)
            }
            if _, err := io.Copy(outFile, tarReader); err != nil {
                outFile.Close()
                return fmt.Errorf("write %s: %w", targetPath, err)
            }
            outFile.Close()
        }
    }
    return nil
}


// removeDirectory removes the specified directory and all its contents.
func removeDirectory(dirPath string) error {
	if (os.RemoveAll(dirPath) != nil) {
		return fmt.Errorf("failed to remove directory '%s': %w", dirPath, os.RemoveAll(dirPath))
	}
	return nil
}
