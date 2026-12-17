package domain

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
// event_id     uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
// name         varchar(255) NOT NULL,
// capacity     integer NOT NULL CHECK (capacity >= 0),
// price_cents  bigint NOT NULL CHECK (price_cents >= 0),
// currency     varchar(3) NOT NULL DEFAULT 'EUR',
// created_at   timestamptz NOT NULL DEFAULT now(),
// updated_at   timestamptz NOT NULL DEFAULT now(),
type EventZone struct {
	ID         uuid.UUID
	EventID    uuid.UUID
	Name       string
	Capacity   int
	PriceCents int64
	Currency   string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type CreateEventZoneParams struct {
	EventID    uuid.UUID
	Name       string
	Capacity   int
	PriceCents int64
	Currency   string
}

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

func (e *CreateEventZoneParams) Validate() error {
	e.Name = strings.TrimSpace(e.Name)

	if e.Name == "" {
		return fmt.Errorf("%w: name is required", ErrValidate)
	}
	if e.EventID == uuid.Nil {
		return fmt.Errorf("%w: event id is required", ErrValidate)
	}
	if e.Capacity < 0 {
		return fmt.Errorf("%w: capacity < 0", ErrValidate)
	}
	if e.Capacity > math.MaxInt32 {
		return fmt.Errorf("%w: capacity > 2 147 483 647", ErrValidate)
	}
	if e.PriceCents < 0 {
		return fmt.Errorf("%w: price < 0", ErrValidate)
	}
	if !currencyPattern.MatchString(e.Currency) {
		return fmt.Errorf("%w: currency must consist of exactly three uppercase Latin letters", ErrValidate)
	}

	if utf8.RuneCountInString(e.Name) > maxNameCharacters {
		return fmt.Errorf("%w: name must be at most %d characters long", ErrValidate, maxNameCharacters)
	}

	return nil
}
