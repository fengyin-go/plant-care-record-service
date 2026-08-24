package model

import (
	"strings"
	"time"
)

// Watering 浇水记录实体。
type Watering struct {
	ID        string    `json:"id"`
	PlantID   string    `json:"plant_id"`
	Amount    int       `json:"amount"`
	WateredAt time.Time `json:"watered_at"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// Validate 校验浇水记录字段。
func (w *Watering) Validate() error {
	w.PlantID = strings.TrimSpace(w.PlantID)
	w.Note = strings.TrimSpace(w.Note)
	if w.PlantID == "" {
		return NewValidationError("plant_id", "植物ID不能为空")
	}
	if w.Amount <= 0 {
		return NewValidationError("amount", "浇水量必须大于 0")
	}
	return nil
}

// WateringFilter 浇水记录筛选条件。
type WateringFilter struct {
	PlantID string
}

// Match 判断浇水记录是否命中筛选条件。
func (f WateringFilter) Match(w *Watering) bool {
	if f.PlantID != "" && w.PlantID != f.PlantID {
		return false
	}
	return true
}
