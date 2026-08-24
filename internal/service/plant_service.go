package service

import (
	"sort"
	"time"

	"plantcare/internal/model"
	"plantcare/pkg/idgen"
)

// CreatePlant 创建植物。
func (s *Service) CreatePlant(name, species, location, plantDate string) (*model.Plant, error) {
	now := time.Now()
	p := &model.Plant{
		ID:        idgen.Hex(),
		Name:      name,
		Species:   species,
		Location:  location,
		PlantDate: plantDate,
		Status:    model.PlantHealthy,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreatePlant(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetPlant 获取植物详情。
func (s *Service) GetPlant(id string) (*model.Plant, error) {
	return s.store.GetPlant(id)
}

// ListPlants 分页查询植物。
func (s *Service) ListPlants(filter model.PlantFilter, page, size int) ([]*model.Plant, int, error) {
	all := s.store.ListPlants()
	matched := make([]*model.Plant, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Plant{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdatePlant 更新植物信息。
func (s *Service) UpdatePlant(id, name, species, location, plantDate string) (*model.Plant, error) {
	existing, err := s.store.GetPlant(id)
	if err != nil {
		return nil, err
	}
	existing.Name = name
	existing.Species = species
	existing.Location = location
	existing.PlantDate = plantDate
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdatePlant(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeletePlant 删除植物并级联删除其养护记录。
func (s *Service) DeletePlant(id string) error {
	if _, err := s.store.GetPlant(id); err != nil {
		return err
	}
	for _, w := range s.store.ListWaterings() {
		if w.PlantID == id {
			_ = s.store.DeleteWatering(w.ID)
		}
	}
	for _, f := range s.store.ListFertilizings() {
		if f.PlantID == id {
			_ = s.store.DeleteFertilizing(f.ID)
		}
	}
	for _, p := range s.store.ListPestRecords() {
		if p.PlantID == id {
			_ = s.store.DeletePestRecord(p.ID)
		}
	}
	return s.store.DeletePlant(id)
}

// SetPlantStatus 设置植物状态（状态机流转）。
func (s *Service) SetPlantStatus(id, status string) (*model.Plant, error) {
	existing, err := s.store.GetPlant(id)
	if err != nil {
		return nil, err
	}
	switch status {
	case model.PlantHealthy, model.PlantAttention, model.PlantSick, model.PlantDormant:
	default:
		return nil, model.NewValidationError("status", "植物状态不合法")
	}
	if !model.CanPlantTransition(existing.Status, status) {
		return nil, model.NewValidationError("status", "植物状态不允许流转到 "+status)
	}
	existing.Status = status
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdatePlant(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// PlantStats 植物状态统计。
type PlantStats struct {
	Total     int `json:"total"`
	Healthy   int `json:"healthy"`
	Attention int `json:"attention"`
	Sick      int `json:"sick"`
	Dormant   int `json:"dormant"`
}

// StatsPlants 按状态统计植物数量。
func (s *Service) StatsPlants() *PlantStats {
	stats := &PlantStats{}
	for _, p := range s.store.ListPlants() {
		stats.Total++
		switch p.Status {
		case model.PlantHealthy:
			stats.Healthy++
		case model.PlantAttention:
			stats.Attention++
		case model.PlantSick:
			stats.Sick++
		case model.PlantDormant:
			stats.Dormant++
		}
	}
	return stats
}

// LocationStats 位置分布统计。
type LocationStats struct {
	Location string `json:"location"`
	Count    int    `json:"count"`
}

// StatsLocations 按位置统计植物数量（降序）。
func (s *Service) StatsLocations() []*LocationStats {
	m := make(map[string]int)
	for _, p := range s.store.ListPlants() {
		loc := p.Location
		if loc == "" {
			loc = "未知"
		}
		m[loc]++
	}
	out := make([]*LocationStats, 0, len(m))
	for loc, count := range m {
		out = append(out, &LocationStats{Location: loc, Count: count})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}

// SpeciesStats 品种分布统计。
type SpeciesStats struct {
	Species string `json:"species"`
	Count   int    `json:"count"`
}

// StatsSpecies 按品种统计植物数量（降序）。
func (s *Service) StatsSpecies() []*SpeciesStats {
	m := make(map[string]int)
	for _, p := range s.store.ListPlants() {
		m[p.Species]++
	}
	out := make([]*SpeciesStats, 0, len(m))
	for sp, count := range m {
		out = append(out, &SpeciesStats{Species: sp, Count: count})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}
