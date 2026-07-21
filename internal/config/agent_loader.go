package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// LoadAgents reads agents configuration from a YAML file
func LoadAgents(path string) (*AgentsConfig, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg AgentsConfig

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
