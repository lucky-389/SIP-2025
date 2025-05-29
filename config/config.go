package config

type Config struct {
	AccessToken string
	ProjectID string
	BranchName string
	FilePath string

	LicenseKey string
	Domain string
}

func Load()(Config, error) {
	config := Config{
		AccessToken: "glpat-dz4aKx2yFbZssnFBh7my",
		ProjectID: "70209414",
		BranchName: "main",
	}
	return config, nil
}