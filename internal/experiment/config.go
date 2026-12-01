package experiment

type CampaignConfig struct {
	Name            string
	Repetitions     int
	RandomScenarios bool
	Scenarios       []string
	TimeoutSeconds  int
	Seed            *int64
}
