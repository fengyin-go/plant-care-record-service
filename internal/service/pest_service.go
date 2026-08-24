package service

import (
	"sort"
	"time"

	"plantcare/internal/model"
	"plantcare/pkg/idgen"
)

// CreatePestRecord 记录一次病虫害。
func (s *Service) CreatePestRecord(plantID, pestType, severity, treatment string) (*model.PestRecord, error) {
	if _, err := s.store.GetPlant(plantID); err != nil {
		return nil, err
	}
	now := time.Now()
	p := &model.PestRecord{
		ID:         idgen.Hex(),
		PlantID:    plantID,
		PestType:   pestType,
		Severity:   severity,
		Treatment:  treatment,
		Status:     model.PestActive,
		DetectedAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreatePestRecord(p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetPestRecord 获取病虫害记录详情。
func (s *Service) GetPestRecord(id string) (*model.PestRecord, error) {
	return s.store.GetPestRecord(id)
}

// ListPestRecords 分页查询病虫害记录（按时间倒序）。
func (s *Service) ListPestRecords(filter model.PestFilter, page, size int) ([]*model.PestRecord, int, error) {
	all := s.store.ListPestRecords()
	matched := make([]*model.PestRecord, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].DetectedAt.After(matched[j].DetectedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.PestRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// ResolvePest 将病虫害标记为已处理（状态机 active → resolved）。
func (s *Service) ResolvePest(id string) (*model.PestRecord, error) {
	existing, err := s.store.GetPestRecord(id)
	if err != nil {
		return nil, err
	}
	if !model.CanPestTransition(existing.Status, model.PestResolved) {
		return nil, model.NewValidationError("status", "病虫害状态不允许流转到 resolved")
	}
	now := time.Now()
	existing.Status = model.PestResolved
	existing.ResolvedAt = &now
	existing.UpdatedAt = now
	if err := s.store.UpdatePestRecord(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeletePestRecord 删除病虫害记录。
func (s *Service) DeletePestRecord(id string) error {
	return s.store.DeletePestRecord(id)
}

// PestStats 病虫害统计。
type PestStats struct {
	Total    int `json:"total"`
	Active   int `json:"active"`
	Resolved int `json:"resolved"`
	High     int `json:"high"`
}

// StatsPests 全局统计病虫害数量。
func (s *Service) StatsPests() *PestStats {
	stats := &PestStats{}
	for _, p := range s.store.ListPestRecords() {
		stats.Total++
		if p.Status == model.PestActive {
			stats.Active++
		} else {
			stats.Resolved++
		}
		if p.Severity == model.SeverityHigh {
			stats.High++
		}
	}
	return stats
}
