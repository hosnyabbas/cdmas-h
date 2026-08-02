package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

func LoadExperiment(path string) (*ExperimentConfig, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg ExperimentConfig

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
