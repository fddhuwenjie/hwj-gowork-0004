package service

import (
	"errors"
	"time"

	"github.com/example/hydrological-sampling-bottle/internal/clock"
	"github.com/example/hydrological-sampling-bottle/internal/model"
	"github.com/example/hydrological-sampling-bottle/internal/store"
)

var (
	ErrInvalidTransition    = errors.New("invalid status transition")
	ErrSampleTimeTooEarly   = errors.New("sample time must be after assign time")
	ErrHandoverTimeTooEarly = errors.New("handover time must not be before sample time")
	ErrBottleNotFound       = errors.New("bottle not found")
)

type Service struct {
	store store.Store
	clock clock.Clock
}

func NewService(s store.Store, c clock.Clock) *Service {
	return &Service{store: s, clock: c}
}

// CreateBatch 创建批次并使用服务时钟记录创建时间。
func (s *Service) CreateBatch(batch model.Batch) (model.Batch, error) {
	batch.CreatedAt = s.clock.Now()
	if err := s.store.CreateBatch(batch); err != nil {
		return model.Batch{}, err
	}
	return batch, nil
}

// ListBatches 返回所有批次。
func (s *Service) ListBatches() []model.Batch {
	return s.store.ListBatches()
}

// AssignBottle 领用采样瓶，要求瓶处于 available 状态。
func (s *Service) AssignBottle(bottleID, assignee string) (model.Bottle, error) {
	bottle, ok := s.store.GetBottle(bottleID)
	if !ok {
		return model.Bottle{}, ErrBottleNotFound
	}
	if bottle.Status != model.StatusAvailable {
		return model.Bottle{}, ErrInvalidTransition
	}

	now := s.clock.Now()
	bottle.Status = model.StatusAssigned
	bottle.AssignedTo = assignee
	bottle.AssignedAt = now

	if err := s.store.UpdateBottle(bottle, model.StatusAvailable); err != nil {
		return model.Bottle{}, transitionError(err)
	}
	return bottle, nil
}

// RegisterSample 登记采样，要求瓶处于 assigned 状态，且采样时间不早于领用时间。
func (s *Service) RegisterSample(bottleID, river, sampler string, sampledAt time.Time) (model.Bottle, error) {
	bottle, ok := s.store.GetBottle(bottleID)
	if !ok {
		return model.Bottle{}, ErrBottleNotFound
	}
	if bottle.Status != model.StatusAssigned {
		return model.Bottle{}, ErrInvalidTransition
	}
	if sampledAt.IsZero() {
		sampledAt = s.clock.Now()
	}
	// 采样时间不能早于领用时间，避免出现先采样后领用的时间倒置。
	if sampledAt.Before(bottle.AssignedAt) {
		return model.Bottle{}, ErrSampleTimeTooEarly
	}
	bottle.Status = model.StatusSampled
	bottle.SampleInfo = &model.SampleInfo{
		River:     river,
		Sampler:   sampler,
		SampledAt: sampledAt,
	}

	if err := s.store.UpdateBottle(bottle, model.StatusAssigned); err != nil {
		return model.Bottle{}, transitionError(err)
	}
	return bottle, nil
}

// HandoverBottle 交接入库，要求瓶处于 sampled 状态，记录交出人、接收人和时间。
func (s *Service) HandoverBottle(bottleID, handedOverBy, receivedBy string, handedOverAt time.Time) (model.Bottle, error) {
	bottle, ok := s.store.GetBottle(bottleID)
	if !ok {
		return model.Bottle{}, ErrBottleNotFound
	}
	if bottle.Status != model.StatusSampled {
		return model.Bottle{}, ErrInvalidTransition
	}
	if handedOverAt.IsZero() {
		handedOverAt = s.clock.Now()
	}
	if bottle.SampleInfo != nil && handedOverAt.Before(bottle.SampleInfo.SampledAt) {
		return model.Bottle{}, ErrHandoverTimeTooEarly
	}

	bottle.Status = model.StatusHandedOver
	bottle.HandoverInfo = &model.HandoverInfo{
		HandedOverBy: handedOverBy,
		ReceivedBy:   receivedBy,
		HandedOverAt: handedOverAt,
	}

	if err := s.store.UpdateBottle(bottle, model.StatusSampled); err != nil {
		return model.Bottle{}, transitionError(err)
	}
	return bottle, nil
}

// GetPendingSamples 按河段返回待检测样品（状态为 sampled）。
func (s *Service) GetPendingSamples(river string) []model.Bottle {
	return s.store.ListPendingSamples(river)
}

func transitionError(err error) error {
	if errors.Is(err, store.ErrStateChanged) {
		return ErrInvalidTransition
	}
	if errors.Is(err, store.ErrNotFound) {
		return ErrBottleNotFound
	}
	return err
}
