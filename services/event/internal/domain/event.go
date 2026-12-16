package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type Event struct {
	ID          uuid.UUID
	VenueID     uuid.UUID
	Title       string
	Description *string
	StartsAt    time.Time
	EndsAt      *time.Time
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	PublishedAt *time.Time
	DeletedAt   *time.Time
}

type CreateEventParams struct {
	ID          uuid.UUID
	VenueID     uuid.UUID
	Title       string
	Description *string
	StartsAt    time.Time
	EndsAt      *time.Time
}

func (p *CreateEventParams) Validate() error {
	p.Title = strings.TrimSpace(p.Title)

	if p.ID == uuid.Nil {
		return fmt.Errorf("%w: id is required", ErrValidate)
	}
	if p.VenueID == uuid.Nil {
		return fmt.Errorf("%w: venue id is required", ErrValidate)
	}
	if p.Title == "" {
		return fmt.Errorf("%w: title is required", ErrValidate)
	}
	if p.StartsAt.IsZero() {
		return fmt.Errorf("%w: time starts is required", ErrValidate)
	}

	if p.EndsAt != nil {
		if !p.EndsAt.After(p.StartsAt) {
			return fmt.Errorf("%w: time end not after time start", ErrValidate)
		}
	}

	if utf8.RuneCountInString(p.Title) > maxNameCharacters {
		return fmt.Errorf("%w: title must be at most %d characters long", ErrValidate, maxNameCharacters)
	}

	if p.Description != nil {
		*p.Description = strings.TrimSpace(*p.Description)
		if *p.Description == "" {
			return fmt.Errorf("%w: description must not be blank", ErrValidate)
		}
	}
	return nil
}
