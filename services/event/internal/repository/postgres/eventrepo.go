package postgres

import (
	"context"

	"github.com/Andreezy1/ticket-platform/services/event/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type eventRepository struct {
	db *pgxpool.Pool
}

func CreateNewEventRepository(db *pgxpool.Pool) *eventRepository {
	return &eventRepository{
		db: db,
	}
}

func (e *eventRepository) Create(ctx context.Context, event domain.CreateEventParams) (*domain.Event, error) {
	query := `INSERT INTO events (id, venue_id, title, description, starts_at, ends_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, venue_id, title, description, status, starts_at , ends_at, published_at, created_at, updated_at, deleted_at
			`
	return scanEvent(e.db.QueryRow(ctx, query,
		event.ID,
		event.VenueID,
		event.Title,
		event.Description,
		event.StartsAt,
		event.EndsAt,
	))

}

func (e *eventRepository) GetPublishedByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	query := `SELECT id, venue_id, title, description, status, starts_at , ends_at, published_at, created_at, updated_at, deleted_at 
			FROM events
			WHERE id = $1 
			AND status = 'published' 
			AND deleted_at is NULL
			`
	return scanEvent(e.db.QueryRow(ctx, query, id))
}

func (e *eventRepository) Publish(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	query := `UPDATE events
			SET status = 'published',
			published_at = now()
			WHERE id = $1
			AND status = 'draft'
			AND deleted_at IS NULL
			RETURNING id, venue_id, title, description, status, starts_at , ends_at, published_at, created_at, updated_at, deleted_at
			`
	return scanEvent(e.db.QueryRow(ctx, query, id))
}

func (e *eventRepository) Cancel(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	query := `UPDATE events
			SET status = 'cancelled'
			WHERE id = $1
			AND status IN ('draft', 'published')
			AND deleted_at IS NULL
			RETURNING id, venue_id, title, description, status, starts_at , ends_at, published_at, created_at, updated_at, deleted_at
	`
	return scanEvent(e.db.QueryRow(ctx, query, id))
}

func scanEvent(row pgx.Row) (*domain.Event, error) {
	var event domain.Event
	err := row.Scan(
		&event.ID,
		&event.VenueID,
		&event.Title,
		&event.Description,
		&event.Status,
		&event.StartsAt,
		&event.EndsAt,
		&event.PublishedAt,
		&event.CreatedAt,
		&event.UpdatedAt,
		&event.DeletedAt,
	)
	if err != nil {
		return nil, mapError(err)
	}
	return &event, nil
}
