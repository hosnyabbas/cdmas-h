package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type fabricWrapper struct {
	Fabric FabricConfig `yaml:"fabric"`
}

func LoadFabricConfig(path string) (*FabricConfig, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var wrapper fabricWrapper

	if err := yaml.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}

	return &wrapper.Fabric, nil
}