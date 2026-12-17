package service_test

import (
	"context"
	"time"

	"github.com/Andreezy1/ticket-platform/services/event/internal/domain"
	"github.com/google/uuid"
)

type createVenueCall struct {
	name     string
	address  string
	timezone string

	context context.Context
}

type fakeVenueRepo struct {
	createVenue      *domain.Venue
	createErr        error
	createVenueCalls []createVenueCall
}

func (v *fakeVenueRepo) Create(ctx context.Context, venue domain.CreateVenueParams) (*domain.Venue, error) {
	v.createVenueCalls = append(v.createVenueCalls, createVenueCall{name: venue.Name, address: venue.Address, timezone: venue.Timezone, context: ctx})
	return v.createVenue, v.createErr
}

type createEventCall struct {
	ID          uuid.UUID
	VenueID     uuid.UUID
	Title       string
	Description *string
	StartsAt    time.Time
	EndsAt      *time.Time

	context context.Context
}

type getPublishedByIDCalls struct {
	ID      uuid.UUID
	context context.Context
}

type publishCalls struct {
	ID      uuid.UUID
	context context.Context
}

type cancelCalls struct {
	ID      uuid.UUID
	context context.Context
}

type fakeEventRepo struct {
	createEvent      *domain.Event
	createErr        error
	createEventCalls []createEventCall

	getPublishedByIDEvent *domain.Event
	getPublishedByIDErr   error
	getPublishedByIDCalls []getPublishedByIDCalls

	publishEvent *domain.Event
	publishErr   error
	publishCalls []publishCalls

	cancelEvent *domain.Event
	cancelErr   error
	cancelCalls []cancelCalls
}

func (e *fakeEventRepo) Create(ctx context.Context, event domain.CreateEventParams) (*domain.Event, error) {
	e.createEventCalls = append(e.createEventCalls, createEventCall{
		ID:          event.ID,
		VenueID:     event.VenueID,
		Title:       event.Title,
		Description: event.Description,
		StartsAt:    event.StartsAt,
		EndsAt:      event.EndsAt,
		context:     ctx,
	})
	return e.createEvent, e.createErr
}

func (e *fakeEventRepo) GetPublishedByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	e.getPublishedByIDCalls = append(e.getPublishedByIDCalls, getPublishedByIDCalls{
		ID:      id,
		context: ctx,
	})
	return e.getPublishedByIDEvent, e.getPublishedByIDErr
}

func (e *fakeEventRepo) Publish(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	e.publishCalls = append(e.publishCalls, publishCalls{
		ID:      id,
		context: ctx,
	})
	return e.publishEvent, e.publishErr
}

func (e *fakeEventRepo) Cancel(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	e.cancelCalls = append(e.cancelCalls, cancelCalls{
		ID:      id,
		context: ctx,
	})
	return e.cancelEvent, e.cancelErr
}
