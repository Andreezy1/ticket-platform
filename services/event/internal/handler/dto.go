package handler

import (
	"time"

	"github.com/Andreezy1/ticket-platform/services/event/internal/domain"
	"github.com/google/uuid"
)

type requestVenuesCreate struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Timezone string `json:"timezone"`
}

func (r *requestVenuesCreate) toDomain() domain.CreateVenueParams {
	return domain.CreateVenueParams{
		Name:     r.Name,
		Address:  r.Address,
		Timezone: r.Timezone,
	}
}

type createVenuesResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newCreateVenuesResponse(venues *domain.Venue) createVenuesResponse {
	return createVenuesResponse{
		ID:        venues.ID,
		Name:      venues.Name,
		Address:   venues.Address,
		Timezone:  venues.Timezone,
		CreatedAt: venues.CreatedAt,
		UpdatedAt: venues.UpdatedAt,
	}
}

type requestEventCreate struct {
	ID          uuid.UUID  `json:"id"`
	VenueID     uuid.UUID  `json:"venue_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	StartsAt    time.Time  `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
}

func (r *requestEventCreate) toDomain() domain.CreateEventParams {
	return domain.CreateEventParams{
		ID:          r.ID,
		VenueID:     r.VenueID,
		Title:       r.Title,
		Description: r.Description,
		StartsAt:    r.StartsAt,
		EndsAt:      r.EndsAt,
	}
}

type eventResponse struct {
	ID          uuid.UUID  `json:"id"`
	VenueID     uuid.UUID  `json:"venue_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	StartsAt    time.Time  `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	PublishedAt *time.Time `json:"published_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

func newEventResponse(event *domain.Event) eventResponse {
	return eventResponse{
		ID:          event.ID,
		VenueID:     event.VenueID,
		Title:       event.Title,
		Description: event.Description,
		StartsAt:    event.StartsAt,
		EndsAt:      event.EndsAt,
		Status:      event.Status,
		CreatedAt:   event.CreatedAt,
		UpdatedAt:   event.UpdatedAt,
		PublishedAt: event.PublishedAt,
		DeletedAt:   event.DeletedAt,
	}
}
