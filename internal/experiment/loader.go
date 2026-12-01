package experiment

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type campaignFile struct {
	Campaign struct {
		Name            string   `yaml:"name"`
		Repetitions     int      `yaml:"repetitions"`
		RandomScenarios bool     `yaml:"random_scenarios"`
		Scenarios       []string `yaml:"scenarios"`
		TimeoutSeconds  int      `yaml:"timeout_seconds"`
		Seed            *int64   `yaml:"seed"`
	} `yaml:"campaign"`
}

func LoadCampaign(path string) (*CampaignConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var file campaignFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, err
	}

	if file.Campaign.TimeoutSeconds < 0 {
		return nil, fmt.Errorf(
			"campaign timeout_seconds must not be negative: %d",
			file.Campaign.TimeoutSeconds,
		)
	}

	maxTimeoutSeconds := int64((time.Duration(1<<63 - 1)) / time.Second)
	if int64(file.Campaign.TimeoutSeconds) > maxTimeoutSeconds {
		return nil, fmt.Errorf(
			"campaign timeout_seconds exceeds the maximum supported duration: %d",
			file.Campaign.TimeoutSeconds,
		)
	}

	return &CampaignConfig{
		Name:            file.Campaign.Name,
		Repetitions:     file.Campaign.Repetitions,
		RandomScenarios: file.Campaign.RandomScenarios,
		Scenarios:       file.Campaign.Scenarios,
		TimeoutSeconds:  file.Campaign.TimeoutSeconds,
		Seed:            file.Campaign.Seed,
	}, nil
}
