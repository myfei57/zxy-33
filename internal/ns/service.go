package ns

import (
	"farmctl/internal/clock"
	"farmctl/internal/store"
)

// Service registers parks and zones and resolves greenhouse namespaces.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns a namespace service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}

// ParkPath returns the persisted location of a park.
func (s *Service) ParkPath(id string) string {
	return s.store.Join("parks", id+".json")
}

// ZonePath returns the persisted location of a zone.
func (s *Service) ZonePath(id string) string {
	return s.store.Join("zones", id+".json")
}

// Lookup resolves park and zone names for a greenhouse position.
func (s *Service) Lookup(parkID, zoneID string) (ParkView, ZoneView, error) {
	var p Park
	if err := store.ReadJSON(s.ParkPath(parkID), &p); err != nil {
		return ParkView{}, ZoneView{}, err
	}
	var z Zone
	if err := store.ReadJSON(s.ZonePath(zoneID), &z); err != nil {
		return ParkView{}, ZoneView{}, err
	}
	return ParkView{ID: p.ID, Name: p.Name, Location: p.Location}, ZoneView{ID: z.ID, ParkID: z.ParkID, Name: z.Name, Greenhouses: z.Greenhouses}, nil
}

// Tree builds the full park/zone hierarchy for the overview page.
func (s *Service) Tree() ([]TreeView, error) {
	parks, err := s.ListParks()
	if err != nil {
		return nil, err
	}
	out := make([]TreeView, 0, len(parks))
	for _, p := range parks {
		zones, err := s.ListZones(p.ID)
		if err != nil {
			return nil, err
		}
		views := make([]ZoneView, 0, len(zones))
		for _, z := range zones {
			views = append(views, ZoneView{ID: z.ID, ParkID: z.ParkID, Name: z.Name, Greenhouses: z.Greenhouses})
		}
		out = append(out, TreeView{
			Park:  ParkView{ID: p.ID, Name: p.Name, Location: p.Location},
			Zones: views,
		})
	}
	return out, nil
}
