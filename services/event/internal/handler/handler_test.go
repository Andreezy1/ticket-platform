package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Andreezy1/ticket-platform/services/event/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func newJSONRequest(t *testing.T, method, path, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

// ---------------------------------------------------------------------
// create
// ---------------------------------------------------------------------

func TestHandler_VenueCreate_Success(t *testing.T) {
	svc := &fakeVenueService{
		createVenue: &domain.Venue{
			ID:        uuid.New(),
			Name:      "Екатеринбург Арена",
			Address:   "Екатеринбург, ул. Репина, 5",
			Timezone:  "Asia/Yekaterinburg",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now().Add(10 * time.Hour),
		},
	}
	h := NewHandler(svc, nil)

	req := newJSONRequest(t, http.MethodPost, "/venues", `{"name":"Екатеринбург Арена","address":"Екатеринбург, ул. Репина, 5","timezone":"Asia/Yekaterinburg"}`)
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if rec.Body.Len() == 0 {
		t.Fatal("expected non-empty body on 201")
	}

	if len(svc.createVenueCalls) != 1 {
		t.Fatalf("service not calls")
	}
	if svc.createVenueCalls[0].name != svc.createVenue.Name {
		t.Errorf("service.Create called with %s, want name %s", svc.createVenueCalls[0].name, svc.createVenue.Name)
	}
	if svc.createVenueCalls[0].address != svc.createVenue.Address {
		t.Errorf("service.Create called with %s, want address %s", svc.createVenueCalls[0].address, svc.createVenue.Address)
	}
	if svc.createVenueCalls[0].timezone != svc.createVenue.Timezone {
		t.Errorf("service.Create called with %s, want timezone %s", svc.createVenueCalls[0].timezone, svc.createVenue.Timezone)
	}

	var resp createVenuesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if resp.ID != svc.createVenue.ID {
		t.Errorf("resp.ID = %q, want %q", resp.ID, svc.createVenue.ID)
	}
	if resp.Name != svc.createVenue.Name {
		t.Errorf("resp.Name = %q, want %q", resp.Name, svc.createVenue.Name)
	}
	if resp.Address != svc.createVenue.Address {
		t.Errorf("resp.Address = %q, want %q", resp.Address, svc.createVenue.Address)
	}
	if resp.Timezone != svc.createVenue.Timezone {
		t.Errorf("resp.Timezone = %q, want %q", resp.Timezone, svc.createVenue.Timezone)
	}
	if !resp.CreatedAt.Equal(svc.createVenue.CreatedAt) {
		t.Errorf("resp.CreatedAT = %q, want %q", resp.CreatedAt, svc.createVenue.CreatedAt)
	}
	if !resp.UpdatedAt.Equal(svc.createVenue.UpdatedAt) {
		t.Errorf("resp.UpdatedAt = %q, want %q", resp.UpdatedAt, svc.createVenue.UpdatedAt)
	}
}

func TestHandler_VenueCreate_IncorectBody(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "invalid json",
			body: `{"name":}`,
		},
		{
			name: "two object in 1 HTTP request",
			body: `{"name":"Арена","address":"ул. Репина, 5","timezone":"Asia/Yekaterinburg"} {}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeVenueService{
				createVenue: &domain.Venue{},
			}
			h := NewHandler(svc, nil)

			req := newJSONRequest(t, http.MethodPost, "/venues", tt.body)
			rec := httptest.NewRecorder()

			h.createVenue(rec, req)

			if len(svc.createVenueCalls) != 0 {
				t.Fatalf("service calls")
			}

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		})
	}
}

func TestHandler_VenueCreate_ValidateError(t *testing.T) {
	svc := &fakeVenueService{
		createErr: domain.ErrValidate,
	}
	h := NewHandler(svc, nil)

	req := newJSONRequest(t, http.MethodPost, "/venues", `{}`)
	rec := httptest.NewRecorder()

	h.createVenue(rec, req)

	if len(svc.createVenueCalls) != 1 {
		t.Fatalf("service call %d, want %d", len(svc.createVenueCalls), 1)
	}

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}

}

var (
	testEventID  = uuid.MustParse("f47ac10b-58cc-4372-a567-0e02b2c3d479")
	testVenueID  = uuid.MustParse("8d2f6a91-3c74-4b08-9e15-6a0c2f7d1b43")
	testStartsAt = time.Date(2026, 01, 01, 12, 0, 0, 0, time.UTC)
)

func TestHandler_EventCreate_Success(t *testing.T) {
	svc := &fakeEventService{
		createEvent: &domain.Event{
			ID:          testEventID,
			VenueID:     testVenueID,
			Title:       "Вечер джаза",
			Description: nil,
			StartsAt:    testStartsAt,
			EndsAt:      nil,
			Status:      "draft",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now().Add(10 * time.Hour),
			PublishedAt: nil,
			DeletedAt:   nil,
		},
	}
	h := NewHandler(nil, svc)

	req := newJSONRequest(t, http.MethodPost, "/events", `{
	"id":"f47ac10b-58cc-4372-a567-0e02b2c3d479",
	"venue_id":"8d2f6a91-3c74-4b08-9e15-6a0c2f7d1b43",
	"title":"Вечер джаза",
	"description":null,
	"starts_at":"2026-01-01T12:00:00Z",
	"ends_at":null}`,
	)
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	h.RegisterRoutes(router)
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if rec.Body.Len() == 0 {
		t.Fatal("expected non-empty body on 201")
	}

	if len(svc.createEventCalls) != 1 {
		t.Fatalf("service not calls")
	}
	if svc.createEventCalls[0].ID != testEventID {
		t.Errorf("event ID = %s, want %s", svc.createEventCalls[0].ID, testEventID)
	}
	if svc.createEventCalls[0].VenueID != testVenueID {
		t.Errorf("venue ID = %s, want %s", svc.createEventCalls[0].VenueID, testVenueID)
	}

	var resp eventResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if resp.ID != testEventID {
		t.Errorf("response event id = %s, want %s", resp.ID, testEventID)
	}
	if resp.VenueID != testVenueID {
		t.Errorf("response venue id = %s, want %s", resp.VenueID, testVenueID)
	}
	if resp.Status != "draft" {
		t.Errorf("response status = %s, want %s", resp.Status, "draft")
	}
}

func TestHandler_EventCreate_ServiceError(t *testing.T) {
	tests := []struct {
		name          string
		svc           fakeEventService
		body          string
		wantStatusErr int
	}{
		{
			name: "return error domain.ErrConflict",
			svc: fakeEventService{
				createErr: domain.ErrConflict},
			body: `{
					"id":"f47ac10b-58cc-4372-a567-0e02b2c3d479",
					"venue_id":"8d2f6a91-3c74-4b08-9e15-6a0c2f7d1b43",
					"title":"Вечер джаза",
					"description":null,
					"starts_at":"2026-01-01T12:00:00Z",
					"ends_at":null}`,
			wantStatusErr: http.StatusConflict,
		},
		{
			name: "return error domain.ErrValidate",
			svc: fakeEventService{
				createErr: domain.ErrValidate},
			body: `{
					"id":"f47ac10b-58cc-4372-a567-0e02b2c3d479",
					"venue_id":"8d2f6a91-3c74-4b08-9e15-6a0c2f7d1b43",
					"title":"Вечер джаза",
					"description":null,
					"starts_at":"2026-01-01T12:00:00Z",
					"ends_at":null}`,
			wantStatusErr: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			h := NewHandler(nil, &tt.svc)

			req := newJSONRequest(t, http.MethodPost, "/events", tt.body)
			rec := httptest.NewRecorder()

			h.createEvents(rec, req)

			if len(tt.svc.createEventCalls) != 1 {
				t.Fatalf("service calls = %d, want %d", len(tt.svc.createEventCalls), 1)
			}

			if rec.Code != tt.wantStatusErr {
				t.Fatalf("status = %d, want %d, body=%s", rec.Code, tt.wantStatusErr, rec.Body.String())
			}
		})
	}
}

func publishEvent() *domain.Event {
	return &domain.Event{
		ID:          testEventID,
		VenueID:     testVenueID,
		Title:       "Вечер джаза",
		Description: nil,
		StartsAt:    testStartsAt,
		EndsAt:      nil,
		Status:      "published",
		CreatedAt:   testStartsAt,
		UpdatedAt:   testStartsAt,
		PublishedAt: &testStartsAt,
		DeletedAt:   nil,
	}
}

func cancelEvent() *domain.Event {
	return &domain.Event{
		ID:          testEventID,
		VenueID:     testVenueID,
		Title:       "Вечер джаза",
		Description: nil,
		StartsAt:    testStartsAt,
		EndsAt:      nil,
		Status:      "cancelled",
		CreatedAt:   testStartsAt,
		UpdatedAt:   testStartsAt,
		PublishedAt: &testStartsAt,
		DeletedAt:   nil,
	}
}

func TestHandler_EventGetPublishedByID(t *testing.T) {
	tests := []struct {
		name       string
		svc        fakeEventService
		wantID     uuid.UUID
		wantCall   int
		urlparam   string
		wantStatus int
	}{
		{
			name: "success found event",
			svc: fakeEventService{
				getPublishedByIDEvent: publishEvent()},
			wantID:     testEventID,
			wantCall:   1,
			urlparam:   testEventID.String(),
			wantStatus: http.StatusOK,
		},
		{
			name: "uuid not found",
			svc: fakeEventService{
				getPublishedByIDErr: domain.ErrNotFound,
			},
			wantCall:   1,
			wantID:     testEventID,
			urlparam:   testEventID.String(),
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "incorect uuid",
			wantCall:   0,
			urlparam:   "jsaffd",
			wantStatus: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			h := NewHandler(nil, &tt.svc)

			req := newJSONRequest(t, http.MethodGet, "/events/"+tt.urlparam, "")
			rec := httptest.NewRecorder()

			router := chi.NewRouter()
			h.RegisterRoutes(router)
			router.ServeHTTP(rec, req)

			if len(tt.svc.getPublishedByIDCalls) != tt.wantCall {
				t.Fatalf("service calls = %d, want %d", len(tt.svc.getPublishedByIDCalls), tt.wantCall)
			}
			if tt.wantCall == 1 {
				if tt.svc.getPublishedByIDCalls[0].ID != tt.wantID {
					t.Fatalf("service calls id = %s want %s", tt.svc.getPublishedByIDCalls[0].ID, tt.wantID)
				}
			}

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if rec.Code == http.StatusOK {
				var resp eventResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("failed to decode body: %v", err)
				}
				if resp.ID != tt.wantID {
					t.Errorf("response event id = %s, want %s", resp.ID, tt.wantID)
				}
				if resp.Status != "published" {
					t.Errorf("response status = %s, want %s", resp.Status, "published")
				}
			}
		})
	}
}

func TestHandler_EventPublish(t *testing.T) {
	tests := []struct {
		name       string
		svc        fakeEventService
		wantID     uuid.UUID
		wantCall   int
		urlparam   string
		wantStatus int
	}{
		{
			name: "success publish event",
			svc: fakeEventService{
				publishEvent: publishEvent()},
			wantID:     testEventID,
			wantCall:   1,
			urlparam:   testEventID.String(),
			wantStatus: http.StatusOK,
		},
		{
			name: "uuid not found",
			svc: fakeEventService{
				publishErr: domain.ErrNotFound,
			},
			wantCall:   1,
			wantID:     testEventID,
			urlparam:   testEventID.String(),
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "incorect uuid",
			wantCall:   0,
			urlparam:   "jsaffd",
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "internal error",
			svc: fakeEventService{
				publishErr: fmt.Errorf("error")},
			wantID:     testEventID,
			wantCall:   1,
			urlparam:   testEventID.String(),
			wantStatus: http.StatusInternalServerError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			h := NewHandler(nil, &tt.svc)

			req := newJSONRequest(t, http.MethodPost, "/events/"+tt.urlparam+"/publish", "")
			rec := httptest.NewRecorder()

			router := chi.NewRouter()
			h.RegisterRoutes(router)
			router.ServeHTTP(rec, req)

			if len(tt.svc.publishCalls) != tt.wantCall {
				t.Fatalf("service calls = %d, want %d", len(tt.svc.publishCalls), tt.wantCall)
			}
			if tt.wantCall == 1 {
				if tt.svc.publishCalls[0].ID != tt.wantID {
					t.Fatalf("service calls id = %s, want %s", tt.svc.publishCalls[0].ID, tt.wantID)
				}
			}

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if rec.Code == http.StatusOK {
				var resp eventResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("failed to decode body: %v", err)
				}
				if resp.ID != tt.wantID {
					t.Errorf("response event id = %s, want %s", resp.ID, tt.wantID)
				}
				if resp.Status != "published" {
					t.Errorf("response status = %s, want %s", resp.Status, "published")
				}
				if resp.PublishedAt == nil {
					t.Errorf("response published_at = %s, want %s", resp.PublishedAt, "filled time")
				}
			}
		})
	}
}

func TestHandler_EventCancel(t *testing.T) {
	tests := []struct {
		name       string
		svc        fakeEventService
		wantID     uuid.UUID
		wantCall   int
		urlparam   string
		wantStatus int
	}{
		{
			name: "success cancel event",
			svc: fakeEventService{
				cancelEvent: cancelEvent()},
			wantID:     testEventID,
			wantCall:   1,
			urlparam:   testEventID.String(),
			wantStatus: http.StatusOK,
		},
		{
			name: "uuid not found",
			svc: fakeEventService{
				cancelErr: domain.ErrNotFound,
			},
			wantCall:   1,
			wantID:     testEventID,
			urlparam:   testEventID.String(),
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "incorect uuid",
			wantCall:   0,
			urlparam:   "jsaffd",
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "internal error",
			svc: fakeEventService{
				cancelErr: fmt.Errorf("error")},
			wantID:     testEventID,
			wantCall:   1,
			urlparam:   testEventID.String(),
			wantStatus: http.StatusInternalServerError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			h := NewHandler(nil, &tt.svc)

			req := newJSONRequest(t, http.MethodPost, "/events/"+tt.urlparam+"/cancel", "")
			rec := httptest.NewRecorder()

			router := chi.NewRouter()
			h.RegisterRoutes(router)
			router.ServeHTTP(rec, req)

			if len(tt.svc.cancelCalls) != tt.wantCall {
				t.Fatalf("service calls = %d, want %d", len(tt.svc.cancelCalls), tt.wantCall)
			}
			if tt.wantCall == 1 {
				if tt.svc.cancelCalls[0].ID != tt.wantID {
					t.Fatalf("service calls id = %s, want %s", tt.svc.cancelCalls[0].ID, tt.wantID)
				}
			}

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if rec.Code == http.StatusOK {
				var resp eventResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
					t.Fatalf("failed to decode body: %v", err)
				}
				if resp.ID != tt.wantID {
					t.Errorf("response event id = %s, want %s", resp.ID, tt.wantID)
				}
				if resp.Status != "cancelled" {
					t.Errorf("response status = %s, want %s", resp.Status, "cancelled")
				}
				if resp.DeletedAt != nil {
					t.Errorf("response deleted_at = %s, want %s", resp.DeletedAt, "nil")
				}
			}
		})
	}
}
