package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/Andreezy1/ticket-platform/services/event/internal/domain"
	"github.com/Andreezy1/ticket-platform/services/event/internal/logger"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type VenuesService interface {
	Create(ctx context.Context, venue domain.CreateVenueParams) (*domain.Venue, error)
}
type EventService interface {
	Create(ctx context.Context, event domain.CreateEventParams) (*domain.Event, error)
	GetPublishedByID(ctx context.Context, id uuid.UUID) (*domain.Event, error)
	Publish(ctx context.Context, id uuid.UUID) (*domain.Event, error)
	Cancel(ctx context.Context, id uuid.UUID) (*domain.Event, error)
}

type Handler struct {
	venuesService VenuesService
	eventService  EventService
}

func NewHandler(venuesService VenuesService, eventService EventService) *Handler {
	return &Handler{
		venuesService: venuesService,
		eventService:  eventService,
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/healthz", h.healthCheck)
	r.Post("/venues", h.createVenue)
	r.Post("/events", h.createEvents)
	r.Get("/events/{id}", h.getPublishedByID)
	r.Post("/events/{id}/publish", h.publish)
	r.Post("/events/{id}/cancel", h.cancel)

}

func (h *Handler) healthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createVenue(w http.ResponseWriter, r *http.Request) {
	var req requestVenuesCreate
	ctx := r.Context()
	log := logger.FromContext(ctx)

	if err := decodeJSON(w, r, &req); err != nil {
		log.Error("decode request error", slog.Any("error", err))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	venues, err := h.venuesService.Create(ctx, req.toDomain())
	if err != nil {
		log.Info("create venues error", slog.Any("error", err))
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newCreateVenuesResponse(venues))
}

func (h *Handler) createEvents(w http.ResponseWriter, r *http.Request) {
	var req requestEventCreate
	ctx := r.Context()
	log := logger.FromContext(ctx)

	if err := decodeJSON(w, r, &req); err != nil {
		log.Error("decode request error", slog.Any("error", err))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	event, err := h.eventService.Create(ctx, req.toDomain())
	if err != nil {
		log.Info("create event error", slog.Any("error", err))
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newEventResponse(event))
}

func (h *Handler) getPublishedByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	id, err := parseID(r)
	if err != nil {
		log.Error("parse id request error", slog.Any("error", err))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	foundEvent, err := h.eventService.GetPublishedByID(ctx, id)
	if err != nil {
		log.Info("found event error", slog.Any("error", err))
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newEventResponse(foundEvent))
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	id, err := parseID(r)
	if err != nil {
		log.Error("parse id request error", slog.Any("error", err))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	publishEvent, err := h.eventService.Publish(ctx, id)
	if err != nil {
		log.Info("publish event error", slog.Any("error", err))
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newEventResponse(publishEvent))
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	id, err := parseID(r)
	if err != nil {
		log.Error("parse id request error", slog.Any("error", err))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	cancelEvent, err := h.eventService.Cancel(ctx, id)
	if err != nil {
		log.Info("cancel event error", slog.Any("error", err))
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newEventResponse(cancelEvent))
}
