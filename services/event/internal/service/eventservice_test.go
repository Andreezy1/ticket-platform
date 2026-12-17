package service_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Andreezy1/ticket-platform/services/event/internal/domain"
	"github.com/Andreezy1/ticket-platform/services/event/internal/service"
	"github.com/google/uuid"
)

var (
	eventID = uuid.New()
	venueID = uuid.New()
	startAt = time.Now()
)

type standEvent struct {
	svc       *service.EventService
	eventRepo *fakeEventRepo
}

func newStandEvent(
	t *testing.T,
) *standEvent {
	t.Helper()
	s := &standEvent{
		eventRepo: &fakeEventRepo{},
	}
	s.svc = service.CreateNewEventService(
		s.eventRepo,
	)
	return s
}

func validEventParams() *domain.CreateEventParams {
	return &domain.CreateEventParams{
		ID:          eventID,
		VenueID:     venueID,
		Title:       "Вечер джаза",
		Description: nil,
		StartsAt:    startAt,
		EndsAt:      nil,
	}
}

func createEventValid() *domain.Event {
	return &domain.Event{
		ID:          eventID,
		VenueID:     venueID,
		Title:       "Вечер джаза",
		Description: nil,
		StartsAt:    startAt,
		EndsAt:      nil,
		Status:      "draft",
		CreatedAt:   startAt,
		UpdatedAt:   startAt,
		PublishedAt: nil,
		DeletedAt:   nil,
	}
}

func publishedEvent() *domain.Event {
	return &domain.Event{
		ID:          eventID,
		VenueID:     venueID,
		Title:       "Вечер джаза",
		Description: nil,
		StartsAt:    startAt,
		EndsAt:      nil,
		Status:      "published",
		CreatedAt:   startAt,
		UpdatedAt:   startAt,
		PublishedAt: &startAt,
		DeletedAt:   nil,
	}
}

func cancelEvent() *domain.Event {
	return &domain.Event{
		ID:          eventID,
		VenueID:     venueID,
		Title:       "Вечер джаза",
		Description: nil,
		StartsAt:    startAt,
		EndsAt:      nil,
		Status:      "cancelled",
		CreatedAt:   startAt,
		UpdatedAt:   startAt,
		PublishedAt: &startAt,
		DeletedAt:   nil,
	}
}

func TestService_CreateEvent(t *testing.T) {
	tests := []struct {
		name            string
		mutate          func(s *standEvent)
		mutateParams    func(p *domain.CreateEventParams)
		wantErr         error
		wantTitle       string
		wantDescription string
		wantCalls       int
	}{
		{
			name: "succefull create event",
			mutate: func(s *standEvent) {
				s.eventRepo.createErr = nil
				s.eventRepo.createEvent = createEventValid()
			},
			mutateParams: func(p *domain.CreateEventParams) {
				p.Title = "  Вечер джаза  "
				desc := " Слушаем классическую музыку  "
				p.Description = &desc
			},
			wantErr:         nil,
			wantTitle:       "Вечер джаза",
			wantDescription: "Слушаем классическую музыку",
			wantCalls:       1,
		},
		{
			name: "time endsAt = startsAt",
			mutateParams: func(p *domain.CreateEventParams) {
				p.EndsAt = &startAt
			},
			wantErr:   domain.ErrValidate,
			wantCalls: 0,
		},
		{
			name: "Write conflict",
			mutate: func(s *standEvent) {
				s.eventRepo.createErr = domain.ErrConflict
			},
			wantErr:   domain.ErrConflict,
			wantCalls: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStandEvent(t)
			if tt.mutate != nil {
				tt.mutate(s)
			}
			event := validEventParams()
			if tt.mutateParams != nil {
				tt.mutateParams(event)
			}

			createEvent, err := s.svc.Create(t.Context(), *event)

			if len(s.eventRepo.createEventCalls) != tt.wantCalls {
				t.Fatalf("Create() called with %d args, want %d", len(s.eventRepo.createEventCalls), tt.wantCalls)
			}
			if tt.wantCalls == 1 {
				if s.eventRepo.createEventCalls[0].context != t.Context() {
					t.Errorf("Crate() create called args with %s, want %s", s.eventRepo.createEventCalls[0].context, t.Context())
				}
			}

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Create() error = %v, want %v", err, tt.wantErr)
				}
				if createEvent != nil {
					t.Fatalf("Create() event want nil, got %v", createEvent)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if createEvent == nil {
				t.Fatalf("Create() event got nil, want %v", createEventValid())
			}
			if *createEvent != *createEventValid() {
				t.Errorf("Create() create Evebt not equal: %v, want %v", createEvent, createEventValid())
			}
			if s.eventRepo.createEventCalls[0].Title != tt.wantTitle {
				t.Errorf("Create() create called args with %s, want %s", s.eventRepo.createEventCalls[0].Title, tt.wantTitle)
			}
			got := s.eventRepo.createEventCalls[0].Description
			if got == nil {
				t.Fatal("Create() called repo with nil description")
			}
			if *got != tt.wantDescription {
				t.Errorf("Create() create called args with %s, want %s", *s.eventRepo.createEventCalls[0].Description, tt.wantDescription)
			}
			if s.eventRepo.createEventCalls[0].ID != eventID {
				t.Errorf("Create() create called args with %s, want %s", s.eventRepo.createEventCalls[0].ID, eventID)
			}
			if s.eventRepo.createEventCalls[0].VenueID != venueID {
				t.Errorf("Create() create called args with %s, want %s", s.eventRepo.createEventCalls[0].VenueID, venueID)
			}

		})
	}
}

func TestService_GetPublishedByID(t *testing.T) {
	tests := []struct {
		name         string
		mutate       func(s *standEvent)
		wantErr      error
		wantGetEvent *domain.Event
		wantID       uuid.UUID
		wantCalls    int
	}{
		{
			name: "succefull found event",
			mutate: func(s *standEvent) {
				s.eventRepo.getPublishedByIDErr = nil
				s.eventRepo.getPublishedByIDEvent = publishedEvent()
			},
			wantID:       eventID,
			wantGetEvent: publishedEvent(),
			wantErr:      nil,
			wantCalls:    1,
		},
		{
			name: "repo return ErrNotFound",
			mutate: func(s *standEvent) {
				s.eventRepo.getPublishedByIDErr = domain.ErrNotFound
			},
			wantID:    eventID,
			wantErr:   domain.ErrNotFound,
			wantCalls: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStandEvent(t)
			if tt.mutate != nil {
				tt.mutate(s)
			}

			foundEvent, err := s.svc.GetPublishedByID(t.Context(), tt.wantID)

			if len(s.eventRepo.getPublishedByIDCalls) != tt.wantCalls {
				t.Fatalf("GetPublishedByID() called with %d args, want %d", len(s.eventRepo.getPublishedByIDCalls), tt.wantCalls)
			}
			if tt.wantCalls == 1 {
				if s.eventRepo.getPublishedByIDCalls[0].context != t.Context() {
					t.Errorf("GetPublishedByID() create called args with %s, want %s", s.eventRepo.getPublishedByIDCalls[0].context, t.Context())
				}
				if s.eventRepo.getPublishedByIDCalls[0].ID != tt.wantID {
					t.Errorf("GetPublishedByID() create called args with %s, want %s", s.eventRepo.getPublishedByIDCalls[0].ID, tt.wantID)
				}
			}

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("GetPublishedByID() error = %v, want %v", err, tt.wantErr)
				}
				if foundEvent != nil {
					t.Fatalf("GetPublishedByID() event want nil, got %v", foundEvent)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if foundEvent == nil {
				t.Fatalf("GetPublishedByID() event got nil, want %v", tt.wantGetEvent)
			}
			if *foundEvent != *tt.wantGetEvent {
				t.Errorf("GetPublishedByID() create Evebt not equal: %v, want %v", foundEvent, tt.wantGetEvent)
			}

		})
	}
}

func TestService_Publish(t *testing.T) {
	tests := []struct {
		name         string
		mutate       func(s *standEvent)
		wantErr      error
		wantGetEvent *domain.Event
		wantID       uuid.UUID
		wantCalls    int
	}{
		{
			name: "succefull publish event",
			mutate: func(s *standEvent) {
				s.eventRepo.publishErr = nil
				s.eventRepo.publishEvent = publishedEvent()
			},
			wantID:       eventID,
			wantGetEvent: publishedEvent(),
			wantErr:      nil,
			wantCalls:    1,
		},
		{
			name: "repo return ErrNotFound",
			mutate: func(s *standEvent) {
				s.eventRepo.publishErr = domain.ErrNotFound
			},
			wantID:    eventID,
			wantErr:   domain.ErrNotFound,
			wantCalls: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStandEvent(t)
			if tt.mutate != nil {
				tt.mutate(s)
			}

			publishEvent, err := s.svc.Publish(t.Context(), tt.wantID)

			if len(s.eventRepo.publishCalls) != tt.wantCalls {
				t.Fatalf("Publish() called with %d args, want %d", len(s.eventRepo.publishCalls), tt.wantCalls)
			}
			if tt.wantCalls == 1 {
				if s.eventRepo.publishCalls[0].context != t.Context() {
					t.Errorf("Publish() called args with %s, want %s", s.eventRepo.publishCalls[0].context, t.Context())
				}
				if s.eventRepo.publishCalls[0].ID != tt.wantID {
					t.Errorf("Publish() called args with %s, want %s", s.eventRepo.publishCalls[0].ID, tt.wantID)
				}
			}

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Publish() error = %v, want %v", err, tt.wantErr)
				}
				if publishEvent != nil {
					t.Fatalf("Publish() event want nil, got %v", publishEvent)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if publishEvent == nil {
				t.Fatalf("Publish() event got nil, want %v", tt.wantGetEvent)
			}
			if *publishEvent != *tt.wantGetEvent {
				t.Errorf("Publish() Event not equal: %v, want %v", publishEvent, tt.wantGetEvent)
			}

		})
	}
}

func TestService_Cancel(t *testing.T) {
	tests := []struct {
		name         string
		mutate       func(s *standEvent)
		wantErr      error
		wantGetEvent *domain.Event
		wantID       uuid.UUID
		wantCalls    int
	}{
		{
			name: "succefull cancel event",
			mutate: func(s *standEvent) {
				s.eventRepo.cancelErr = nil
				s.eventRepo.cancelEvent = cancelEvent()
			},
			wantID:       eventID,
			wantGetEvent: cancelEvent(),
			wantErr:      nil,
			wantCalls:    1,
		},
		{
			name: "repo return ErrNotFound",
			mutate: func(s *standEvent) {
				s.eventRepo.cancelErr = domain.ErrNotFound
			},
			wantID:    eventID,
			wantErr:   domain.ErrNotFound,
			wantCalls: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStandEvent(t)
			if tt.mutate != nil {
				tt.mutate(s)
			}

			cancelEvent, err := s.svc.Cancel(t.Context(), tt.wantID)

			if len(s.eventRepo.cancelCalls) != tt.wantCalls {
				t.Fatalf("Cancel() called with %d args, want %d", len(s.eventRepo.cancelCalls), tt.wantCalls)
			}
			if tt.wantCalls == 1 {
				if s.eventRepo.cancelCalls[0].context != t.Context() {
					t.Errorf("Cancel() called args with %s, want %s", s.eventRepo.cancelCalls[0].context, t.Context())
				}
				if s.eventRepo.cancelCalls[0].ID != tt.wantID {
					t.Errorf("Cancel() called args with %s, want %s", s.eventRepo.cancelCalls[0].ID, tt.wantID)
				}
			}

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Cancel() error = %v, want %v", err, tt.wantErr)
				}
				if cancelEvent != nil {
					t.Fatalf("Cancel() event want nil, got %v", cancelEvent)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cancelEvent == nil {
				t.Fatalf("Cancel() event got nil, want %v", tt.wantGetEvent)
			}
			if *cancelEvent != *tt.wantGetEvent {
				t.Errorf("Cancel() Event not equal: %v, want %v", cancelEvent, tt.wantGetEvent)
			}

		})
	}
}
