package experiment

import (
	"os"

	"gopkg.in/yaml.v3"
)

type campaignFile struct {
	Campaign struct {
		Name            string   `yaml:"name"`
		Repetitions     int      `yaml:"repetitions"`
		RandomScenarios bool     `yaml:"random_scenarios"`
		Scenarios       []string `yaml:"scenarios"`
	} `yaml:"campaign"`
}

func LoadCampaign(
	path string,
) (*CampaignConfig, error) {

	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var file campaignFile

	err = yaml.Unmarshal(
		data,
		&file,
	)

	if err != nil {
		return nil, err
	}

	return &CampaignConfig{

		Name: file.Campaign.Name,

		Repetitions: file.Campaign.Repetitions,

		RandomScenarios: file.Campaign.RandomScenarios,

		Scenarios: file.Campaign.Scenarios,
	}, nil
}
