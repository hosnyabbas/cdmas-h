package policy

type Policies struct {
	Coordinator  CoordinatorPolicy  `yaml:"coordinator"`
	Activation   ActivationPolicy   `yaml:"activation"`
	Deactivation DeactivationPolicy `yaml:"deactivation"`
	Organization OrganizationPolicy `yaml:"organization"`
}

type CoordinatorPolicy struct {
	Protected           bool                   `yaml:"protected"`
	CannotBeDeactivated bool                   `yaml:"cannot_be_deactivated"`
	MissionRules        map[string]MissionRule `yaml:"mission_rules"`
}

type MissionRule struct {
	Allowed   []string `yaml:"allowed"`
	Forbidden []string `yaml:"forbidden"`
}

type ActivationPolicy struct {
	RequireRoles  bool `yaml:"require_roles"`
	RequireDomain bool `yaml:"require_domain"`
}

type DeactivationPolicy struct {
	AllowEmptyHierarchy bool `yaml:"allow_empty_hierarchy"`
}

type OrganizationPolicy struct {
	RequireReason      bool `yaml:"require_reason"`
	RequirePriority    bool `yaml:"require_priority"`
	RequireCoordinator bool `yaml:"require_coordinator"`
	RequireDomains     bool `yaml:"require_domains"`
}
