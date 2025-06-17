package service

import (
	"fmt"
	"strings"

	// "log"
	// "net/http"

	"project/internal/config"

	"github.com/golang-jwt/jwt/v4"
)

func validateDomain(cfg *config.Config) (error) {

	// parsing domain from license key (jwt)
	token, _, err := jwt.NewParser().ParseUnverified(cfg.LicenseKey, jwt.MapClaims{})
	if (err != nil) {
		return fmt.Errorf("failed to parse license key: %w", err)
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if (!ok) {
		return fmt.Errorf("failed to parse claims from license key")
	}

	// get domain from claims
	domain, ok := claims["domain"].(string)
	if (!ok) {
		return fmt.Errorf("domain not found in license key claims")
	}

	if (domain != cfg.Domain) {
		return fmt.Errorf("domain in license key does not match the provided domain")
	}

	return nil
}

func validatePartnerId(cfg *config.Config) (error) {

	if (cfg.PartnerId == "") {
		return fmt.Errorf("partnerId cannot be empty")
	}

	return nil
}

func setFilePath(cfg *config.Config) (error) {
	// Determine the folder based on the domain
	var folder string = cfg.Domain
	if (strings.HasPrefix(folder, "https://")) {
		folder = strings.TrimPrefix(folder, "https://")
	}

	if (strings.HasSuffix(folder, "cobrowse.sprinklr.com")) {
		folder = strings.TrimSuffix(folder, "cobrowse.sprinklr.com")
		folder = folder + "app1"

	} else if (strings.HasSuffix(folder, ".sprinklr.com") && strings.HasPrefix(folder, "cobrowse-")) {
		folder = strings.TrimSuffix(folder, ".sprinklr.com")
		folder = strings.TrimPrefix(folder, "cobrowse-")

	} else {
		return fmt.Errorf("invalid domain")
	}
	cfg.ReleaseName = folder
	cfg.GitlabFilePath += ("/" + folder + "/values.yaml")

	return nil
}
