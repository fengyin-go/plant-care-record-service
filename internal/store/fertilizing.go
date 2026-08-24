package store

import (
	"plantcare/internal/model"
)

func (s *MemoryStore) CreateFertilizing(f *model.Fertilizing) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fertilizing[f.ID] = f
	return nil
}

func (s *MemoryStore) GetFertilizing(id string) (*model.Fertilizing, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.fertilizing[id]
	if !ok {
		return nil, ErrNotFound
	}
	return f, nil
}

func (s *MemoryStore) ListFertilizings() []*model.Fertilizing {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Fertilizing, 0, len(s.fertilizing))
	for _, f := range s.fertilizing {
		list = append(list, f)
	}
	return list
}

func (s *MemoryStore) UpdateFertilizing(f *model.Fertilizing) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.fertilizing[f.ID]; !ok {
		return ErrNotFound
	}
	s.fertilizing[f.ID] = f
	return nil
}

func (s *MemoryStore) DeleteFertilizing(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.fertilizing[id]; !ok {
		return ErrNotFound
	}
	delete(s.fertilizing, id)
	return nil
}
