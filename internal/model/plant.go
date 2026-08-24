package model

import (
	"strings"
	"time"
)

const (
	PlantHealthy  = "healthy"
	PlantAttention = "attention"
	PlantSick     = "sick"
	PlantDormant  = "dormant"
)

var plantTransitions = map[string]map[string]bool{
	PlantHealthy:  {PlantAttention: true, PlantSick: true, PlantDormant: true},
	PlantAttention: {PlantHealthy: true, PlantSick: true, PlantDormant: true},
	PlantSick:     {PlantHealthy: true, PlantAttention: true, PlantDormant: true},
	PlantDormant:  {PlantHealthy: true, PlantAttention: true, PlantSick: true},
}

// CanPlantTransition 判断植物状态是否可流转。
func CanPlantTransition(from, to string) bool {
	if m, ok := plantTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Plant 植物实体。
type Plant struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Species   string    `json:"species"`
	Location  string    `json:"location"`
	PlantDate string    `json:"plant_date"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验植物字段。
func (p *Plant) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Species = strings.TrimSpace(p.Species)
	p.Location = strings.TrimSpace(p.Location)
	p.PlantDate = strings.TrimSpace(p.PlantDate)
	if p.Name == "" {
		return NewValidationError("name", "植物名称不能为空")
	}
	if p.Species == "" {
		return NewValidationError("species", "植物品种不能为空")
	}
	if p.Status == "" {
		p.Status = PlantHealthy
	}
	switch p.Status {
	case PlantHealthy, PlantAttention, PlantSick, PlantDormant:
	default:
		return NewValidationError("status", "植物状态不合法")
	}
	return nil
}

// PlantFilter 植物筛选条件。
type PlantFilter struct {
	Status  string
	Keyword string
}

// Match 判断植物是否命中筛选条件。
func (f PlantFilter) Match(p *Plant) bool {
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Name), k) &&
			!strings.Contains(strings.ToLower(p.Species), k) {
			return false
		}
	}
	return true
}
