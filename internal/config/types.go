package config

type Domain struct {
	ID          string `yaml:"id"`
	Description string `yaml:"description"`
}

type DomainsConfig struct {
	Domains []Domain `yaml:"domains"`
}
