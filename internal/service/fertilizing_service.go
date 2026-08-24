package service

import (
	"sort"
	"time"

	"plantcare/internal/model"
	"plantcare/pkg/idgen"
)

// CreateFertilizing 记录一次施肥。
func (s *Service) CreateFertilizing(plantID, fertilizerType string, amount int, note string) (*model.Fertilizing, error) {
	if _, err := s.store.GetPlant(plantID); err != nil {
		return nil, err
	}
	now := time.Now()
	f := &model.Fertilizing{
		ID:             idgen.Hex(),
		PlantID:        plantID,
		FertilizerType: fertilizerType,
		Amount:         amount,
		AppliedAt:      now,
		Note:           note,
		CreatedAt:      now,
	}
	if err := f.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateFertilizing(f); err != nil {
		return nil, err
	}
	return f, nil
}

// ListFertilizings 分页查询施肥记录（按时间倒序）。
func (s *Service) ListFertilizings(filter model.FertilizingFilter, page, size int) ([]*model.Fertilizing, int, error) {
	all := s.store.ListFertilizings()
	matched := make([]*model.Fertilizing, 0, len(all))
	for _, f := range all {
		if filter.Match(f) {
			matched = append(matched, f)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].AppliedAt.After(matched[j].AppliedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Fertilizing{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// DeleteFertilizing 删除施肥记录。
func (s *Service) DeleteFertilizing(id string) error {
	return s.store.DeleteFertilizing(id)
}

// FertilizingStats 施肥统计。
type FertilizingStats struct {
	PlantID string `json:"plant_id"`
	Count   int    `json:"count"`
	TotalG  int    `json:"total_g"`
}

// StatsFertilizing 统计指定植物的施肥次数与总施肥量。
func (s *Service) StatsFertilizing(plantID string) (*FertilizingStats, error) {
	if _, err := s.store.GetPlant(plantID); err != nil {
		return nil, err
	}
	stats := &FertilizingStats{PlantID: plantID}
	for _, f := range s.store.ListFertilizings() {
		if f.PlantID == plantID {
			stats.Count++
			stats.TotalG += f.Amount
		}
	}
	return stats, nil
}
