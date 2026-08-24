package service

import (
	"time"

	"plantcare/internal/model"
)

// CareStats 植物养护统计。
type CareStats struct {
	PlantID      string `json:"plant_id"`
	Waterings    int    `json:"waterings"`
	Fertilizings int    `json:"fertilizings"`
	Pests        int    `json:"pests"`
	ActivePests  int    `json:"active_pests"`
}

// StatsCare 统计指定植物的养护记录数量。
func (s *Service) StatsCare(plantID string) (*CareStats, error) {
	if _, err := s.store.GetPlant(plantID); err != nil {
		return nil, err
	}
	stats := &CareStats{PlantID: plantID}
	for _, w := range s.store.ListWaterings() {
		if w.PlantID == plantID {
			stats.Waterings++
		}
	}
	for _, f := range s.store.ListFertilizings() {
		if f.PlantID == plantID {
			stats.Fertilizings++
		}
	}
	for _, p := range s.store.ListPestRecords() {
		if p.PlantID == plantID {
			stats.Pests++
			if p.Status == model.PestActive {
				stats.ActivePests++
			}
		}
	}
	return stats, nil
}

// WaterReminder 浇水提醒结果。
type WaterReminder struct {
	PlantID       string     `json:"plant_id"`
	LastWateredAt *time.Time `json:"last_watered_at,omitempty"`
	DaysSince     int        `json:"days_since"`
	NeedWater     bool       `json:"need_water"`
}

// CheckWaterReminder 检查植物是否需要浇水。
func (s *Service) CheckWaterReminder(plantID string) (*WaterReminder, error) {
	if _, err := s.store.GetPlant(plantID); err != nil {
		return nil, err
	}
	last, err := s.LastWatering(plantID)
	if err != nil {
		return &WaterReminder{PlantID: plantID, NeedWater: true}, nil
	}
	days := int(time.Since(last.WateredAt).Hours() / 24)
	threshold := s.cfg.WaterReminderDays
	if threshold <= 0 {
		threshold = 3
	}
	return &WaterReminder{
		PlantID:       plantID,
		LastWateredAt: &last.WateredAt,
		DaysSince:     days,
		NeedWater:     days >= threshold,
	}, nil
}
