package simulation

import (
	"os"

	"gopkg.in/yaml.v3"
)

type ExperimentConfig struct {
	Mode string `yaml:"mode"`

	Repetitions int `yaml:"repetitions"`

	Scenarios []string `yaml:"scenarios"`
}

type ExperimentFile struct {
	Experiment ExperimentConfig `yaml:"experiment"`
}

func LoadExperimentConfig(
	path string,
) (*ExperimentConfig, error) {

	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var cfg ExperimentFile

	err = yaml.Unmarshal(
		data,
		&cfg,
	)

	if err != nil {
		return nil, err
	}

	return &cfg.Experiment, nil
}
