package policy

import (
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Policies, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var p Policies

	if err := yaml.Unmarshal(data, &p); err != nil {
		return nil, err
	}

	return &p, nil
}
