package model

import (
	"strings"
	"time"
)

const (
	FertOrganic = "organic"
	FertChem    = "chemical"
	FertLiquid  = "liquid"
)

// Fertilizing 施肥记录实体。
type Fertilizing struct {
	ID             string    `json:"id"`
	PlantID        string    `json:"plant_id"`
	FertilizerType string    `json:"fertilizer_type"`
	Amount         int       `json:"amount"`
	AppliedAt      time.Time `json:"applied_at"`
	Note           string    `json:"note"`
	CreatedAt      time.Time `json:"created_at"`
}

// Validate 校验施肥记录字段。
func (f *Fertilizing) Validate() error {
	f.PlantID = strings.TrimSpace(f.PlantID)
	f.FertilizerType = strings.TrimSpace(f.FertilizerType)
	f.Note = strings.TrimSpace(f.Note)
	if f.PlantID == "" {
		return NewValidationError("plant_id", "植物ID不能为空")
	}
	if f.FertilizerType == "" {
		f.FertilizerType = FertOrganic
	}
	switch f.FertilizerType {
	case FertOrganic, FertChem, FertLiquid:
	default:
		return NewValidationError("fertilizer_type", "肥料类型不合法")
	}
	if f.Amount <= 0 {
		return NewValidationError("amount", "施肥量必须大于 0")
	}
	return nil
}

// FertilizingFilter 施肥记录筛选条件。
type FertilizingFilter struct {
	PlantID        string
	FertilizerType string
}

// Match 判断施肥记录是否命中筛选条件。
func (f FertilizingFilter) Match(r *Fertilizing) bool {
	if f.PlantID != "" && r.PlantID != f.PlantID {
		return false
	}
	if f.FertilizerType != "" && r.FertilizerType != f.FertilizerType {
		return false
	}
	return true
}
