package store

import (
	"plantcare/internal/model"
)

func (s *MemoryStore) CreatePestRecord(p *model.PestRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pests[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPestRecord(id string) (*model.PestRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pests[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPestRecords() []*model.PestRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.PestRecord, 0, len(s.pests))
	for _, p := range s.pests {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdatePestRecord(p *model.PestRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pests[p.ID]; !ok {
		return ErrNotFound
	}
	s.pests[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePestRecord(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pests[id]; !ok {
		return ErrNotFound
	}
	delete(s.pests, id)
	return nil
}
