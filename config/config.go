package config

type Config struct {
	AccessToken string
	ProjectID string
	BranchName string
	FilePath string
	ReleaseName string		// updated while updating filePath
	MongoDB string
	RedisUrl string
	RedisDBNo int
	GitlabBaseUrl string
	Namespace string

	LicenseKey string
	Domain string
}

func Load()(Config) {
	config := Config{
		AccessToken: "glpat-dz4aKx2yFbZssnFBh7my",
		ProjectID: "70209414",
		BranchName: "main",
		GitlabBaseUrl: "https://gitlab.com/api/v4",
		Namespace: "default",
	}
	return config
}