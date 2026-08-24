package store

import (
	"plantcare/internal/model"
)

func (s *MemoryStore) CreatePlant(p *model.Plant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.plants[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPlant(id string) (*model.Plant, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.plants[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPlants() []*model.Plant {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Plant, 0, len(s.plants))
	for _, p := range s.plants {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdatePlant(p *model.Plant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.plants[p.ID]; !ok {
		return ErrNotFound
	}
	s.plants[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePlant(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.plants[id]; !ok {
		return ErrNotFound
	}
	delete(s.plants, id)
	return nil
}
