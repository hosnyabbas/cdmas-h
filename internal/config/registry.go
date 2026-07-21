package config

import "fmt"

type DomainRegistry struct {
	domains map[string]Domain
}

func NewDomainRegistry(cfg *DomainsConfig) *DomainRegistry {
	r := &DomainRegistry{
		domains: make(map[string]Domain),
	}

	for _, d := range cfg.Domains {
		r.domains[d.ID] = d
	}

	return r
}

func (r *DomainRegistry) Exists(id string) bool {
	_, ok := r.domains[id]
	return ok
}

func (r *DomainRegistry) Get(id string) (Domain, error) {
	d, ok := r.domains[id]
	if !ok {
		return Domain{}, fmt.Errorf("domain %s not found", id)
	}
	return d, nil
}

func (r *DomainRegistry) IDs() []string {
	ids := make([]string, 0, len(r.domains))

	for id := range r.domains {
		ids = append(ids, id)
	}

	return ids
}
