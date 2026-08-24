package service

import (
	"sort"
	"time"

	"plantcare/internal/model"
	"plantcare/pkg/idgen"
)

// CreateWatering 记录一次浇水。
func (s *Service) CreateWatering(plantID string, amount int, note string) (*model.Watering, error) {
	if _, err := s.store.GetPlant(plantID); err != nil {
		return nil, err
	}
	now := time.Now()
	w := &model.Watering{
		ID:        idgen.Hex(),
		PlantID:   plantID,
		Amount:    amount,
		WateredAt: now,
		Note:      note,
		CreatedAt: now,
	}
	if err := w.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateWatering(w); err != nil {
		return nil, err
	}
	return w, nil
}

// ListWaterings 分页查询浇水记录（按时间倒序）。
func (s *Service) ListWaterings(filter model.WateringFilter, page, size int) ([]*model.Watering, int, error) {
	all := s.store.ListWaterings()
	matched := make([]*model.Watering, 0, len(all))
	for _, w := range all {
		if filter.Match(w) {
			matched = append(matched, w)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].WateredAt.After(matched[j].WateredAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Watering{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// DeleteWatering 删除浇水记录。
func (s *Service) DeleteWatering(id string) error {
	return s.store.DeleteWatering(id)
}

// LastWatering 返回指定植物最近一次浇水记录。
func (s *Service) LastWatering(plantID string) (*model.Watering, error) {
	if _, err := s.store.GetPlant(plantID); err != nil {
		return nil, err
	}
	var last *model.Watering
	for _, w := range s.store.ListWaterings() {
		if w.PlantID != plantID {
			continue
		}
		if last == nil || w.WateredAt.After(last.WateredAt) {
			last = w
		}
	}
	if last == nil {
		return nil, model.NewValidationError("plant_id", "该植物暂无浇水记录")
	}
	return last, nil
}

// WaterStats 浇水统计。
type WaterStats struct {
	PlantID string `json:"plant_id"`
	Count   int    `json:"count"`
	TotalML int    `json:"total_ml"`
}

// StatsWater 统计指定植物的浇水次数与总浇水量。
func (s *Service) StatsWater(plantID string) (*WaterStats, error) {
	if _, err := s.store.GetPlant(plantID); err != nil {
		return nil, err
	}
	stats := &WaterStats{PlantID: plantID}
	for _, w := range s.store.ListWaterings() {
		if w.PlantID == plantID {
			stats.Count++
			stats.TotalML += w.Amount
		}
	}
	return stats, nil
}
