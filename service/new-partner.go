package service

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"project/config"
	"project/gitlab"
)

func Create_partner(config *config.Config) error {
	fmt.Println("Creating values.yaml file...")
	Domain := "https://" + config.Domain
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
					{Kind: yaml.ScalarNode, Value: config.LicenseKey, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "streamingLocateUrl"},
					{Kind: yaml.ScalarNode, Value: Domain, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "streamingUrlTemplate"},
					{Kind: yaml.ScalarNode, Value: Domain, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "mongodb"},
					{Kind: yaml.ScalarNode, Value: "qa6-cobrowse-mongo1.sprinklr.com:53421,qa6-cobrowse-mongo2.sprinklr.com:53421", Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "redis"},
					{Kind: yaml.ScalarNode, Value: Domain, Style: yaml.DoubleQuotedStyle},
					{Kind: yaml.ScalarNode, Value: "redisDBNo"},
					{Kind: yaml.ScalarNode, Value: "1", Style: yaml.DoubleQuotedStyle},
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
					{Kind: yaml.SequenceNode, Tag:  "!!seq",
						Content: []*yaml.Node{
							{Kind: yaml.MappingNode, Tag:  "!!map",
								Content: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "host",Tag: "!!str"},
									{Kind: yaml.ScalarNode,Value: Domain, Tag: "!!str"},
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
	err := gitlab.Create_repository(config, *doc)
	if err != nil {
		return fmt.Errorf("error creating repository: %w", err)
	}
	fmt.Println("New partner created successfully with values.yaml file at", config.FilePath)
	return nil
}