package handler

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
}

type fakeVenueService struct {
	createVenue      *domain.Venue
	createErr        error
	createVenueCalls []createVenueCall
}

func (v *fakeVenueService) Create(ctx context.Context, venue domain.CreateVenueParams) (*domain.Venue, error) {
	v.createVenueCalls = append(v.createVenueCalls, createVenueCall{name: venue.Name, address: venue.Address, timezone: venue.Timezone})
	return v.createVenue, v.createErr
}

// ------------------
// Fake EVENT service
// ------------------

type createEventCall struct {
	ID          uuid.UUID
	VenueID     uuid.UUID
	Title       string
	Description *string
	StartsAt    time.Time
	EndsAt      *time.Time
}

type getPublishedByIDCall struct {
	ID uuid.UUID
}

type publishCalls struct {
	ID uuid.UUID
}

type cancelCalls struct {
	ID uuid.UUID
}

type fakeEventService struct {
	createEvent      *domain.Event
	createErr        error
	createEventCalls []createEventCall

	getPublishedByIDEvent *domain.Event
	getPublishedByIDErr   error
	getPublishedByIDCalls []getPublishedByIDCall

	publishEvent *domain.Event
	publishErr   error
	publishCalls []publishCalls

	cancelEvent *domain.Event
	cancelErr   error
	cancelCalls []cancelCalls
}

func (e *fakeEventService) Create(ctx context.Context, event domain.CreateEventParams) (*domain.Event, error) {
	e.createEventCalls = append(e.createEventCalls, createEventCall{
		ID:          event.ID,
		VenueID:     event.VenueID,
		Title:       event.Title,
		Description: event.Description,
		StartsAt:    event.StartsAt,
		EndsAt:      event.EndsAt,
	})
	return e.createEvent, e.createErr
}

func (e *fakeEventService) GetPublishedByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	e.getPublishedByIDCalls = append(e.getPublishedByIDCalls, getPublishedByIDCall{
		ID: id,
	})
	return e.getPublishedByIDEvent, e.getPublishedByIDErr
}

func (e *fakeEventService) Publish(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	e.publishCalls = append(e.publishCalls, publishCalls{
		ID: id,
	})
	return e.publishEvent, e.publishErr
}

func (e *fakeEventService) Cancel(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	e.cancelCalls = append(e.cancelCalls, cancelCalls{
		ID: id,
	})
	return e.cancelEvent, e.cancelErr
}
