// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"plantcare/internal/model"
)

var (
	// ErrNotFound 记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法。
type Store interface {
	// Plant
	CreatePlant(p *model.Plant) error
	GetPlant(id string) (*model.Plant, error)
	ListPlants() []*model.Plant
	UpdatePlant(p *model.Plant) error
	DeletePlant(id string) error

	// Watering
	CreateWatering(w *model.Watering) error
	GetWatering(id string) (*model.Watering, error)
	ListWaterings() []*model.Watering
	UpdateWatering(w *model.Watering) error
	DeleteWatering(id string) error

	// Fertilizing
	CreateFertilizing(f *model.Fertilizing) error
	GetFertilizing(id string) (*model.Fertilizing, error)
	ListFertilizings() []*model.Fertilizing
	UpdateFertilizing(f *model.Fertilizing) error
	DeleteFertilizing(id string) error

	// PestRecord
	CreatePestRecord(p *model.PestRecord) error
	GetPestRecord(id string) (*model.PestRecord, error)
	ListPestRecords() []*model.PestRecord
	UpdatePestRecord(p *model.PestRecord) error
	DeletePestRecord(id string) error
}
