package harvest

import (
	"sort"

	"farmctl/internal/store"
)

// AddStock accumulates the stored harvest of a greenhouse per crop.
func (s *Service) AddStock(greenhouseID, crop string, weightKG float64) error {
	inv := Inventory{GreenhouseID: greenhouseID, Crop: crop}
	_ = store.ReadJSON(s.InventoryPath(greenhouseID, crop), &inv)
	inv.TotalKG += weightKG
	inv.UpdatedAt = s.clock.Now()
	return store.WriteJSONAtomic(s.InventoryPath(greenhouseID, crop), inv)
}

// StockSummary returns the stored inventory of a greenhouse.
func (s *Service) StockSummary(greenhouseID string) ([]Inventory, error) {
	names, err := store.ListFiles(s.store.Join("harvest", "inventory", greenhouseID), ".json")
	if err != nil {
		return nil, err
	}
	out := make([]Inventory, 0, len(names))
	for _, crop := range names {
		var inv Inventory
		if err := store.ReadJSON(s.InventoryPath(greenhouseID, crop), &inv); err != nil {
			continue
		}
		out = append(out, inv)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TotalKG > out[j].TotalKG })
	return out, nil
}

// WeeklySummary aggregates the stored batches of one week.
func (s *Service) WeeklySummary(period string) (Summary, error) {
	names, err := store.ListFiles(s.store.Join("harvest", "batches"), ".json")
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{Period: period, CreatedAt: s.clock.Now()}
	seen := map[string]bool{}
	for _, id := range names {
		b, err := s.LoadBatch(id)
		if err != nil || !b.Stored {
			continue
		}
		sum.TotalKG += b.WeightKG
		sum.BatchCount++
		if !seen[b.Crop] {
			seen[b.Crop] = true
			sum.Crops = append(sum.Crops, b.Crop)
		}
	}
	sort.Strings(sum.Crops)
	return sum, nil
}
