package experiment

import (
	"os"
	"path/filepath"
	"testing"
)

func writeCampaignConfig(t *testing.T, contents string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "campaign.yaml")
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatalf("write campaign config: %v", err)
	}

	return path
}

func TestLoadCampaignTimeoutDefault(t *testing.T) {
	path := writeCampaignConfig(t, `
campaign:
  name: default-timeout
  repetitions: 2
  random_scenarios: false
  scenarios:
    - S1
`)

	config, err := LoadCampaign(path)
	if err != nil {
		t.Fatalf("LoadCampaign returned error: %v", err)
	}

	if config.TimeoutSeconds != 0 {
		t.Fatalf("expected omitted timeout to remain zero for default resolution, got %d", config.TimeoutSeconds)
	}
}

func TestLoadCampaignExplicitTimeout(t *testing.T) {
	path := writeCampaignConfig(t, `
campaign:
  name: explicit-timeout
  repetitions: 2
  timeout_seconds: 45
`)

	config, err := LoadCampaign(path)
	if err != nil {
		t.Fatalf("LoadCampaign returned error: %v", err)
	}

	if config.TimeoutSeconds != 45 {
		t.Fatalf("expected timeout 45, got %d", config.TimeoutSeconds)
	}
}

func TestLoadCampaignRejectsNegativeTimeout(t *testing.T) {
	path := writeCampaignConfig(t, `
campaign:
  name: invalid-timeout
  repetitions: 2
  timeout_seconds: -1
`)

	if _, err := LoadCampaign(path); err == nil {
		t.Fatal("expected negative timeout to be rejected")
	}
}
