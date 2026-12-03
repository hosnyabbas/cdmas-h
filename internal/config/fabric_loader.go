package config

import (
	"os"
	"strings"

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

	if root := strings.TrimSpace(os.Getenv("CDMAS_H_FABRIC_CRYPTO_PATH")); root != "" {
		wrapper.Fabric.CryptoPath = root
	}

	return &wrapper.Fabric, nil
}
