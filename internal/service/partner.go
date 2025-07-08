package service

import (
	"fmt"
	"log"
	"strconv"

	"context"
	"time"

	"project/internal/config"
	// FOR TESTING ONLY
	// "project/internal/gitlab"
	// FOR TESTING ONLY

	"project/internal/helm"

	"gopkg.in/yaml.v3"
)

func createValuesNode(cfg *config.Config) *yaml.Node {

	Domain := "https://" + cfg.Domain

	// Create a new YAML document with the provided values
	doc := &yaml.Node{Kind: yaml.DocumentNode,
		Content: []*yaml.Node{
			{Kind: yaml.MappingNode,
				Content: []*yaml.Node{
					{Kind: yaml.ScalarNode, Value: "tier"},
					{Kind: yaml.ScalarNode, Value: "app1", Style: yaml.DoubleQuotedStyle},

					{Kind: yaml.ScalarNode, Value: "frontendUrl", HeadComment: "\n"},
					{Kind: yaml.ScalarNode, Value: Domain, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "controlUrlTemplate"},
					{Kind: yaml.ScalarNode, Value: Domain, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "licenseKey"},
					{Kind: yaml.ScalarNode, Value: cfg.LicenseKey, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "streamingLocateUrl"},
					{Kind: yaml.ScalarNode, Value: Domain, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "streamingUrlTemplate"},
					{Kind: yaml.ScalarNode, Value: Domain, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "mongodb"},
					{Kind: yaml.ScalarNode, Value: cfg.CobrowseMongoDbUrl, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "redis"},
					{Kind: yaml.ScalarNode, Value: cfg.CobrowseRedisUrl, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "redisDBNo"},
					{Kind: yaml.ScalarNode, Value: strconv.Itoa(cfg.CobrowseRedisDbNo), Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "accountCreators"},
					{Kind: yaml.ScalarNode, Value: ".*@sprinklr.com", Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "superUsers"},
					{Kind: yaml.ScalarNode, Value: ".*@sprinklr.com", Style: yaml.DoubleQuotedStyle},

					{Kind: yaml.ScalarNode, Value: "replicas", HeadComment: "\n"},
					{Kind: yaml.ScalarNode, Value: "1", Tag: "!!int"},
					{Kind: yaml.ScalarNode, Value: "maxSurge"},
					{Kind: yaml.ScalarNode, Value: "1", Tag: "!!int"},
					{Kind: yaml.ScalarNode, Value: "maxUnavailable"},
					{Kind: yaml.ScalarNode, Value: "1", Tag: "!!int"},

					{Kind: yaml.ScalarNode, Value: "ingressHosts", HeadComment: "\n"},
					{Kind: yaml.SequenceNode, Tag: "!!seq",
						Content: []*yaml.Node{
							{Kind: yaml.MappingNode, Tag: "!!map",
								Content: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "host", Tag: "!!str"},
									{Kind: yaml.ScalarNode, Value: Domain, Tag: "!!str"},
								},
							},
						},
					},

					{Kind: yaml.ScalarNode, Value: "debug", HeadComment: "\n"},
					{Kind: yaml.ScalarNode, Value: "true", Style: yaml.DoubleQuotedStyle},

					{Kind: yaml.ScalarNode, Value: "resources", HeadComment: "\n"},
					{Kind: yaml.MappingNode,
						Content: []*yaml.Node{
							{Kind: yaml.ScalarNode, Value: "storageSize"},
							{Kind: yaml.ScalarNode, Value: "3G", Style: yaml.DoubleQuotedStyle},
							{Kind: yaml.ScalarNode, Value: "limits"},
							{Kind: yaml.MappingNode,
								Content: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "memory"},
									{Kind: yaml.ScalarNode, Value: "1G", Style: yaml.DoubleQuotedStyle},
								},
							},
							{Kind: yaml.ScalarNode, Value: "requests"},
							{Kind: yaml.MappingNode,
								Content: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "memory"},
									{Kind: yaml.ScalarNode, Value: "1G", Style: yaml.DoubleQuotedStyle},
								},
							},
						},
					},

					{Kind: yaml.ScalarNode, Value: "k8sClusterName", HeadComment: "\n"},
					{Kind: yaml.ScalarNode, Value: "apps-eks", Style: yaml.DoubleQuotedStyle},
				},
			},
		},
	}

	return doc
}

// SetupPartner initializes a new partner by creating a values.yaml file in the GitLab repository
func SetupPartner(cfg *config.Config) error {

	// validate the domain
	err := validateDomain(cfg)
	if err != nil {
		return err
	}
	// validate the partner ID
	err = validatePartnerId(cfg)
	if err != nil {
		return err
	}
	// setup the path to the values.yaml file
	err = setFilePath(cfg)
	if err != nil {
		return fmt.Errorf("error setting file path: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()

	st := time.Now()
	// FOR TESTING ONLY
	// doc := createValuesNode(cfg)

	// err = gitlab.DeployValuesFile(cfg, doc)
	// if (err != nil) {
	// 	return fmt.Errorf("error in deploying values.yaml file: %w", err)
	// }
	// FOR TESTING ONLY
	log.Printf("Time taken to deploy values.yaml file: %s", time.Since(st))
	st = time.Now()

	_, err = helm.InstallRelease(ctx, cfg)
	if err != nil {
		return fmt.Errorf("error creating helm chart: %w", err)
	}
	log.Println("New partner created successfully")
	log.Printf("Time taken to create helm chart: %s", time.Since(st))

	return nil
}
