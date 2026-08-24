package climate

import (
	"fmt"
	"sort"

	"farmctl/internal/store"
)

// RulePath returns the persisted location of one rule version.
func (s *Service) RulePath(id string) string {
	return s.store.Join("climate", "rules", id+".json")
}

// CurrentRulePath returns the persisted pointer to the effective rule.
func (s *Service) CurrentRulePath(greenhouseID string) string {
	return s.store.Join("climate", "rules", "current", greenhouseID+".json")
}

// PublishRule persists a new rule version and makes it the effective one.
func (s *Service) PublishRule(r Rule) (Rule, error) {
	if r.ID == "" || r.GreenhouseID == "" {
		return Rule{}, fmt.Errorf("rule id and greenhouse are required")
	}
	if r.Version < 1 {
		r.Version = 1
	}
	r.PublishedAt = s.clock.Now()
	if err := store.WriteJSONAtomic(s.RulePath(r.ID), r); err != nil {
		return Rule{}, err
	}
	pointer := map[string]string{"rule_id": r.ID}
	if err := store.WriteJSONAtomic(s.CurrentRulePath(r.GreenhouseID), pointer); err != nil {
		return Rule{}, err
	}
	return r, nil
}

// CurrentRule returns the currently effective rule of a greenhouse.
func (s *Service) CurrentRule(greenhouseID string) (Rule, error) {
	var pointer map[string]string
	if err := store.ReadJSON(s.CurrentRulePath(greenhouseID), &pointer); err != nil {
		return Rule{}, err
	}
	return s.LoadRule(pointer["rule_id"])
}

// LoadRule reads one rule version.
func (s *Service) LoadRule(id string) (Rule, error) {
	var r Rule
	if err := store.ReadJSON(s.RulePath(id), &r); err != nil {
		return Rule{}, err
	}
	return r, nil
}

// ListRules returns all published rule versions of a greenhouse.
func (s *Service) ListRules(greenhouseID string) ([]Rule, error) {
	names, err := store.ListFiles(s.store.Join("climate", "rules"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Rule, 0, len(names))
	for _, id := range names {
		r, err := s.LoadRule(id)
		if err != nil {
			continue
		}
		if r.GreenhouseID != greenhouseID {
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}
