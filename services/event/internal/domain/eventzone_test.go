package domain

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func validEventZoneParams() CreateEventZoneParams {
	return CreateEventZoneParams{
		EventID:    uuid.New(),
		Name:       "VIP",
		Capacity:   100,
		PriceCents: 100000,
		Currency:   "RUB",
	}
}

func TestEventZoneParams_Validate(t *testing.T) {
	tests := []struct {
		name     string
		mutate   func(p *CreateEventZoneParams)
		wantErr  error
		wantName string
	}{
		{
			name:    "valid params",
			mutate:  func(p *CreateEventZoneParams) {},
			wantErr: nil,
		},
		{
			name:     "valid trim space name",
			mutate:   func(p *CreateEventZoneParams) { p.Name = "   VIP  " },
			wantErr:  nil,
			wantName: "VIP",
		},
		{
			name:    "empty event id",
			mutate:  func(p *CreateEventZoneParams) { p.EventID = uuid.UUID{} },
			wantErr: ErrValidate,
		},
		{
			name:    "empty name",
			mutate:  func(p *CreateEventZoneParams) { p.Name = "  " },
			wantErr: ErrValidate,
		},
		{
			name:    "255-character name is accepted",
			mutate:  func(p *CreateEventZoneParams) { p.Name = strings.Repeat("ч", 255) },
			wantErr: nil,
		},
		{
			name:    "256-character name returns validation error",
			mutate:  func(p *CreateEventZoneParams) { p.Name = strings.Repeat("ч", 256) },
			wantErr: ErrValidate,
		},
		{
			name:    "capacity < 0",
			mutate:  func(p *CreateEventZoneParams) { p.Capacity = -100 },
			wantErr: ErrValidate,
		},
		{
			name:    "capacity = 0",
			mutate:  func(p *CreateEventZoneParams) { p.Capacity = 0 },
			wantErr: nil,
		},
		{
			name:    "capacity = math.maxint32",
			mutate:  func(p *CreateEventZoneParams) { p.Capacity = math.MaxInt32 },
			wantErr: nil,
		},
		{
			name:    "capacity = math.maxint32 + 1",
			mutate:  func(p *CreateEventZoneParams) { p.Capacity = math.MaxInt32 + 1 },
			wantErr: ErrValidate,
		},

		{
			name:    "price < 0",
			mutate:  func(p *CreateEventZoneParams) { p.PriceCents = -100 },
			wantErr: ErrValidate,
		},
		{
			name:    "price = 0",
			mutate:  func(p *CreateEventZoneParams) { p.PriceCents = 0 },
			wantErr: nil,
		},
		{
			name:    "two uppercase Latin letters",
			mutate:  func(p *CreateEventZoneParams) { p.Currency = "RU" },
			wantErr: ErrValidate,
		},
		{
			name:    "three lowercase Latin letters",
			mutate:  func(p *CreateEventZoneParams) { p.Currency = "rub" },
			wantErr: ErrValidate,
		},
		{
			name:    "four uppercase Latin letters",
			mutate:  func(p *CreateEventZoneParams) { p.Currency = "RUBB" },
			wantErr: ErrValidate,
		},
		{
			name:    "currency = ''",
			mutate:  func(p *CreateEventZoneParams) { p.Currency = "" },
			wantErr: ErrValidate,
		},
		{
			name:    "currency = 'RU1'",
			mutate:  func(p *CreateEventZoneParams) { p.Currency = "RU1" },
			wantErr: ErrValidate,
		},
		{
			name:    "currency kirilica",
			mutate:  func(p *CreateEventZoneParams) { p.Currency = "РУБ" },
			wantErr: ErrValidate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eventZone := validEventZoneParams()
			tt.mutate(&eventZone)

			err := eventZone.Validate()
			if tt.wantName != "" {
				if tt.wantName != eventZone.Name {
					t.Fatalf("title not normalized: got %q, want %q", eventZone.Name, tt.wantName)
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
