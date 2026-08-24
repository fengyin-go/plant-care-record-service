package store

import (
	"plantcare/internal/model"
)

func (s *MemoryStore) CreateWatering(w *model.Watering) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.waterings[w.ID] = w
	return nil
}

func (s *MemoryStore) GetWatering(id string) (*model.Watering, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.waterings[id]
	if !ok {
		return nil, ErrNotFound
	}
	return w, nil
}

func (s *MemoryStore) ListWaterings() []*model.Watering {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Watering, 0, len(s.waterings))
	for _, w := range s.waterings {
		list = append(list, w)
	}
	return list
}

func (s *MemoryStore) UpdateWatering(w *model.Watering) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.waterings[w.ID]; !ok {
		return ErrNotFound
	}
	s.waterings[w.ID] = w
	return nil
}

func (s *MemoryStore) DeleteWatering(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.waterings[id]; !ok {
		return ErrNotFound
	}
	delete(s.waterings, id)
	return nil
}
