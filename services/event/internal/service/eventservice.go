package service

import (
	"context"

	"github.com/Andreezy1/ticket-platform/services/event/internal/domain"
	"github.com/google/uuid"
)

type EventRepository interface {
	Create(ctx context.Context, event domain.CreateEventParams) (*domain.Event, error)
	GetPublishedByID(ctx context.Context, id uuid.UUID) (*domain.Event, error)
	Publish(ctx context.Context, id uuid.UUID) (*domain.Event, error)
	Cancel(ctx context.Context, id uuid.UUID) (*domain.Event, error)
}

type EventService struct {
	eRepo EventRepository
}

func CreateNewEventService(eRepo EventRepository) *EventService {
	return &EventService{
		eRepo: eRepo,
	}
}

func (e *EventService) Create(ctx context.Context, event domain.CreateEventParams) (*domain.Event, error) {
	err := event.Validate()
	if err != nil {
		return nil, err
	}

	return e.eRepo.Create(ctx, event)
}

func (e *EventService) GetPublishedByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	return e.eRepo.GetPublishedByID(ctx, id)
}

func (e *EventService) Publish(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	return e.eRepo.Publish(ctx, id)
}

func (e *EventService) Cancel(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	return e.eRepo.Cancel(ctx, id)
}
