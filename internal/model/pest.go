package model

import (
	"strings"
	"time"
)

const (
	PestActive   = "active"
	PestResolved = "resolved"
)

const (
	SeverityLow    = "low"
	SeverityMedium = "medium"
	SeverityHigh   = "high"
)

var pestTransitions = map[string]map[string]bool{
	PestActive:   {PestResolved: true},
	PestResolved: {},
}

// CanPestTransition 判断病虫害状态是否可流转。
func CanPestTransition(from, to string) bool {
	if m, ok := pestTransitions[from]; ok {
		return m[to]
	}
	return false
}

// PestRecord 病虫害记录实体。
type PestRecord struct {
	ID         string     `json:"id"`
	PlantID    string     `json:"plant_id"`
	PestType   string     `json:"pest_type"`
	Severity   string     `json:"severity"`
	Treatment  string     `json:"treatment"`
	Status     string     `json:"status"`
	DetectedAt time.Time  `json:"detected_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Validate 校验病虫害记录字段。
func (p *PestRecord) Validate() error {
	p.PlantID = strings.TrimSpace(p.PlantID)
	p.PestType = strings.TrimSpace(p.PestType)
	p.Severity = strings.TrimSpace(p.Severity)
	p.Treatment = strings.TrimSpace(p.Treatment)
	if p.PlantID == "" {
		return NewValidationError("plant_id", "植物ID不能为空")
	}
	if p.PestType == "" {
		return NewValidationError("pest_type", "病虫害类型不能为空")
	}
	if p.Severity == "" {
		p.Severity = SeverityLow
	}
	switch p.Severity {
	case SeverityLow, SeverityMedium, SeverityHigh:
	default:
		return NewValidationError("severity", "严重程度不合法")
	}
	if p.Status == "" {
		p.Status = PestActive
	}
	if p.Status != PestActive && p.Status != PestResolved {
		return NewValidationError("status", "病虫害状态不合法")
	}
	return nil
}

// PestFilter 病虫害记录筛选条件。
type PestFilter struct {
	PlantID  string
	Severity string
	Status   string
}

// Match 判断病虫害记录是否命中筛选条件。
func (f PestFilter) Match(p *PestRecord) bool {
	if f.PlantID != "" && p.PlantID != f.PlantID {
		return false
	}
	if f.Severity != "" && p.Severity != f.Severity {
		return false
	}
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	return true
}
