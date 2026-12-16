package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func validEventParams() CreateEventParams {
	return CreateEventParams{
		ID:          uuid.New(),
		VenueID:     uuid.New(),
		Title:       "Праздник",
		Description: nil,
		StartsAt:    time.Date(2026, 01, 01, 12, 0, 0, 0, time.UTC),
		EndsAt:      nil,
	}
}

func TestEventParams_Validate(t *testing.T) {
	tests := []struct {
		name            string
		mutate          func(p *CreateEventParams)
		wantErr         error
		wantTitle       string
		wantDescription string
	}{
		{
			name:    "valid params",
			mutate:  func(p *CreateEventParams) {},
			wantErr: nil,
		},
		{
			name:      "valid trim space title",
			mutate:    func(p *CreateEventParams) { p.Title = "   Праздник  " },
			wantErr:   nil,
			wantTitle: "Праздник",
		},
		{
			name: "valid trim space description",
			mutate: func(p *CreateEventParams) {
				desc := "   Концерт  "
				p.Description = &desc
			},
			wantErr:         nil,
			wantDescription: "Концерт",
		},
		{
			name: "description is empty",
			mutate: func(p *CreateEventParams) {
				desc := "     "
				p.Description = &desc
			},
			wantErr: ErrValidate,
		},
		{
			name:    "empty id",
			mutate:  func(p *CreateEventParams) { p.ID = uuid.UUID{} },
			wantErr: ErrValidate,
		},
		{
			name:    "empty venue id",
			mutate:  func(p *CreateEventParams) { p.VenueID = uuid.UUID{} },
			wantErr: ErrValidate,
		},
		{
			name:    "empty title",
			mutate:  func(p *CreateEventParams) { p.Title = "  " },
			wantErr: ErrValidate,
		},
		{
			name:    "255-character title is accepted",
			mutate:  func(p *CreateEventParams) { p.Title = strings.Repeat("ч", 255) },
			wantErr: nil,
		},
		{
			name:    "256-character title returns validation error",
			mutate:  func(p *CreateEventParams) { p.Title = strings.Repeat("ч", 256) },
			wantErr: ErrValidate,
		},
		{
			name:    "empty starts date",
			mutate:  func(p *CreateEventParams) { p.StartsAt = time.Time{} },
			wantErr: ErrValidate,
		},
		{
			name: "end date after start date ",
			mutate: func(p *CreateEventParams) {
				end := p.StartsAt.Add(time.Hour)
				p.EndsAt = &end
			},
			wantErr: nil,
		},
		{
			name: "end date equal start date ",
			mutate: func(p *CreateEventParams) {
				end := p.StartsAt
				p.EndsAt = &end
			},
			wantErr: ErrValidate,
		},
		{
			name: "end date before start date ",
			mutate: func(p *CreateEventParams) {
				end := p.StartsAt.Add(-time.Hour)
				p.EndsAt = &end
			},
			wantErr: ErrValidate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := validEventParams()
			tt.mutate(&event)

			err := event.Validate()
			if tt.wantTitle != "" {
				if tt.wantTitle != event.Title {
					t.Fatalf("title not normalized: got %q, want %q", event.Title, tt.wantTitle)
				}
			}
			if tt.wantDescription != "" {
				if tt.wantDescription != *event.Description {
					t.Fatalf("description not normalized: got %q, want %q", *event.Description, tt.wantDescription)
				}
			}
			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected validation error, got nil")
				}
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error %v is not wrapped with ErrValidate", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
