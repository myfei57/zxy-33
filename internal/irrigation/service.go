package irrigation

import (
	"farmctl/internal/climate"
	"farmctl/internal/clock"
	"farmctl/internal/device"
	"farmctl/internal/store"
)

// Service evaluates irrigation rules against readings and drives the control
// devices.
type Service struct {
	store   *store.Root
	clock   clock.Clock
	climate *climate.Service
	devices *device.Service
	cache   map[string]climate.Rule
}

// New returns an irrigation service backed by root.
func New(root *store.Root, clk clock.Clock, cl *climate.Service, dv *device.Service) *Service {
	return &Service{
		store:   root,
		clock:   clk,
		climate: cl,
		devices: dv,
		cache:   map[string]climate.Rule{},
	}
}

// VerdictPath returns the persisted location of a verdict log.
func (s *Service) VerdictPath(id string) string {
	return s.store.Join("irrigation", "verdicts", id+".json")
}

// SaveVerdict persists one evaluation verdict.
func (s *Service) SaveVerdict(v Verdict) error {
	return store.WriteJSONAtomic(s.VerdictPath(v.GreenhouseID+"-"+v.DecidedAt.Format("20060102150405")+"-"+v.RuleID), v)
}

// ListVerdicts returns the recent verdicts of a greenhouse.
func (s *Service) ListVerdicts(greenhouseID string) ([]Verdict, error) {
	names, err := store.ListFiles(s.store.Join("irrigation", "verdicts"), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Verdict, 0, len(names))
	for _, name := range names {
		var v Verdict
		if err := store.ReadJSON(s.VerdictPath(name), &v); err != nil {
			continue
		}
		if v.GreenhouseID != greenhouseID {
			continue
		}
		out = append(out, v)
	}
	return out, nil
}
