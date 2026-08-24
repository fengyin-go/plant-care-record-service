package store

import (
	"sync"

	"plantcare/internal/model"
)

// MemoryStore 基于内存的 Store 实现。
type MemoryStore struct {
	mu          sync.RWMutex
	plants      map[string]*model.Plant
	waterings   map[string]*model.Watering
	fertilizing map[string]*model.Fertilizing
	pests       map[string]*model.PestRecord
}

// NewMemoryStore 创建空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		plants:      make(map[string]*model.Plant),
		waterings:   make(map[string]*model.Watering),
		fertilizing: make(map[string]*model.Fertilizing),
		pests:       make(map[string]*model.PestRecord),
	}
}

var _ Store = (*MemoryStore)(nil)
