package store

import (
	"errors"
	"sort"
	"sync"

	"github.com/example/hydrological-sampling-bottle/internal/model"
)

var (
	ErrBatchExists  = errors.New("batch already exists")
	ErrBottleExists = errors.New("bottle already exists")
	ErrNotFound     = errors.New("not found")
	ErrStateChanged = errors.New("bottle state changed")
)

type Store interface {
	CreateBatch(batch model.Batch) error
	GetBatch(id string) (model.Batch, bool)
	ListBatches() []model.Batch
	GetBottle(id string) (model.Bottle, bool)
	UpdateBottle(bottle model.Bottle, expectedStatus model.BottleStatus) error
	ListPendingSamples(river string) []model.Bottle
}

type MemoryStore struct {
	mu      sync.RWMutex
	batches map[string]model.Batch
	bottles map[string]model.Bottle
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		batches: make(map[string]model.Batch),
		bottles: make(map[string]model.Bottle),
	}
}

func (s *MemoryStore) CreateBatch(batch model.Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.batches[batch.ID]; exists {
		return ErrBatchExists
	}
	seen := make(map[string]struct{}, len(batch.BottleIDs))
	for _, id := range batch.BottleIDs {
		if _, duplicate := seen[id]; duplicate {
			return ErrBottleExists
		}
		seen[id] = struct{}{}
		if bottle, exists := s.bottles[id]; exists && bottle.Status != model.StatusHandedOver {
			return ErrBottleExists
		}
	}

	batch.BottleIDs = append([]string(nil), batch.BottleIDs...)
	s.batches[batch.ID] = batch
	for _, id := range batch.BottleIDs {
		s.bottles[id] = model.Bottle{
			ID:      id,
			BatchID: batch.ID,
			Status:  model.StatusAvailable,
		}
	}
	return nil
}

func (s *MemoryStore) GetBatch(id string) (model.Batch, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	batch, ok := s.batches[id]
	batch.BottleIDs = append([]string(nil), batch.BottleIDs...)
	return batch, ok
}

func (s *MemoryStore) ListBatches() []model.Batch {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Batch, 0, len(s.batches))
	for _, b := range s.batches {
		b.BottleIDs = append([]string(nil), b.BottleIDs...)
		result = append(result, b)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (s *MemoryStore) GetBottle(id string) (model.Bottle, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	bottle, ok := s.bottles[id]
	return cloneBottle(bottle), ok
}

func (s *MemoryStore) UpdateBottle(bottle model.Bottle, expectedStatus model.BottleStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.bottles[bottle.ID]
	if !exists {
		return ErrNotFound
	}
	if current.Status != expectedStatus {
		return ErrStateChanged
	}
	s.bottles[bottle.ID] = cloneBottle(bottle)
	return nil
}

func (s *MemoryStore) ListPendingSamples(river string) []model.Bottle {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []model.Bottle
	for _, b := range s.bottles {
		if b.Status == model.StatusSampled && b.SampleInfo != nil && b.SampleInfo.River == river {
			result = append(result, cloneBottle(b))
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func cloneBottle(bottle model.Bottle) model.Bottle {
	if bottle.SampleInfo != nil {
		sampleInfo := *bottle.SampleInfo
		bottle.SampleInfo = &sampleInfo
	}
	if bottle.HandoverInfo != nil {
		handoverInfo := *bottle.HandoverInfo
		bottle.HandoverInfo = &handoverInfo
	}
	return bottle
}
