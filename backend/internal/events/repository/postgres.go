package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"angular-go-starter/backend/internal/events/domain"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) List(ctx context.Context, offset, limit int) ([]domain.EventListItem, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM events`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT e.id::text, e.title, e.description, e.venue, e.starts_at,
		       COALESCE(SUM(tt.capacity), e.capacity) AS capacity,
		       COALESCE(MIN(tt.price)::numeric, e.price) AS price,
		       e.created_at, e.updated_at,
		       COALESCE(SUM(tt.capacity - tt.sold), e.capacity - e.sold) AS available
		FROM events AS e
		LEFT JOIN ticket_types AS tt ON tt.event_id = e.id
		GROUP BY e.id
		ORDER BY e.starts_at ASC, e.id ASC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	events := make([]domain.EventListItem, 0, limit)
	for rows.Next() {
		event, err := scanEventListItem(rows)
		if err != nil {
			return nil, 0, err
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return events, total, nil
}

func (r *PostgresRepository) ListAdmin(ctx context.Context, offset, limit int) ([]domain.AdminEvent, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM events`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT e.id::text, e.title, e.description, e.venue, e.starts_at,
		       COALESCE(SUM(tt.capacity), e.capacity) AS capacity,
		       COALESCE(MIN(tt.price)::numeric, e.price) AS price,
		       e.created_at, e.updated_at,
		       COALESCE(SUM(tt.sold), e.sold) AS sold
		FROM events AS e
		LEFT JOIN ticket_types AS tt ON tt.event_id = e.id
		GROUP BY e.id
		ORDER BY e.starts_at ASC, e.id ASC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	events := make([]domain.AdminEvent, 0, limit)
	for rows.Next() {
		event, err := scanAdminEvent(rows)
		if err != nil {
			return nil, 0, err
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return events, total, nil
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (domain.EventDetail, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT e.id::text, e.title, e.description, e.venue, e.starts_at,
		       COALESCE(SUM(tt.capacity) OVER (PARTITION BY e.id), e.capacity) AS capacity,
		       COALESCE(MIN(tt.price) OVER (PARTITION BY e.id)::numeric, e.price) AS price,
		       e.created_at, e.updated_at,
		       COALESCE(SUM(tt.capacity - tt.sold) OVER (PARTITION BY e.id), e.capacity - e.sold) AS available,
		       tt.id::text, tt.event_id::text, tt.name, tt.price, tt.capacity, tt.sold
		FROM events AS e
		LEFT JOIN ticket_types AS tt ON tt.event_id = e.id
		WHERE e.id = $1::uuid
		ORDER BY tt.name, tt.id
	`, id)
	if err != nil {
		return domain.EventDetail{}, err
	}
	defer rows.Close()

	var event domain.EventDetail
	found := false
	event.TicketTypes = make([]domain.TicketType, 0)
	for rows.Next() {
		var ticketID, ticketEventID, ticketName sql.NullString
		var ticketPrice, ticketCapacity, ticketSold sql.NullInt64
		if err := rows.Scan(
			&event.ID,
			&event.Title,
			&event.Description,
			&event.Venue,
			&event.StartsAt,
			&event.Capacity,
			&event.Price,
			&event.CreatedAt,
			&event.UpdatedAt,
			&event.Available,
			&ticketID,
			&ticketEventID,
			&ticketName,
			&ticketPrice,
			&ticketCapacity,
			&ticketSold,
		); err != nil {
			return domain.EventDetail{}, err
		}
		found = true
		if ticketID.Valid {
			event.TicketTypes = append(event.TicketTypes, domain.TicketType{
				ID:       ticketID.String,
				EventID:  ticketEventID.String,
				Name:     ticketName.String,
				Price:    ticketPrice.Int64,
				Capacity: int(ticketCapacity.Int64),
				Sold:     int(ticketSold.Int64),
			})
		}
	}
	if err := rows.Err(); err != nil {
		return domain.EventDetail{}, err
	}
	if !found {
		return domain.EventDetail{}, domain.ErrEventNotFound
	}
	return event, nil
}

func (r *PostgresRepository) Create(ctx context.Context, input domain.EventInput) (domain.Event, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Event{}, fmt.Errorf("iniciar transacción para crear evento: %w", err)
	}
	defer tx.Rollback()

	event, err := scanEvent(tx.QueryRowContext(ctx, `
		INSERT INTO events (title, description, venue, starts_at, capacity, price)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text, title, description, venue, starts_at, capacity, price, created_at, updated_at
	`, input.Title, input.Description, input.Venue, input.StartsAt, input.Capacity, input.Price))
	if err != nil {
		return domain.Event{}, fmt.Errorf("crear evento: %w", err)
	}

	ticketTypes := input.TicketTypes
	if len(ticketTypes) == 0 {
		ticketTypes = []domain.TicketTypeInput{{
			Name:     "General",
			Price:    int64(input.Price),
			Capacity: input.Capacity,
		}}
	}
	event.TicketTypes = make([]domain.TicketType, 0, len(ticketTypes))
	for _, inputTicketType := range ticketTypes {
		ticketType, err := scanTicketType(tx.QueryRowContext(ctx, `
			INSERT INTO ticket_types (event_id, name, price, capacity)
			VALUES ($1::uuid, $2, $3, $4)
			RETURNING id::text, event_id::text, name, price, capacity, sold
		`, event.ID, inputTicketType.Name, inputTicketType.Price, inputTicketType.Capacity))
		if err != nil {
			return domain.Event{}, fmt.Errorf("crear tipo de entrada %q: %w", inputTicketType.Name, err)
		}
		event.TicketTypes = append(event.TicketTypes, ticketType)
	}
	if err := tx.Commit(); err != nil {
		return domain.Event{}, fmt.Errorf("confirmar transacción para crear evento: %w", err)
	}
	return event, nil
}

func (r *PostgresRepository) Update(ctx context.Context, id string, input domain.EventInput) (domain.Event, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Event{}, fmt.Errorf("iniciar transacción para actualizar evento: %w", err)
	}
	defer tx.Rollback()

	event, err := scanEvent(tx.QueryRowContext(ctx, `
		UPDATE events
		SET title = $2, description = $3, venue = $4, starts_at = $5, capacity = $6, price = $7, updated_at = now()
		WHERE id = $1::uuid
		RETURNING id::text, title, description, venue, starts_at, capacity, price, created_at, updated_at
	`, id, input.Title, input.Description, input.Venue, input.StartsAt, input.Capacity, input.Price))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Event{}, domain.ErrEventNotFound
	}
	if err != nil {
		return domain.Event{}, fmt.Errorf("actualizar evento: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE ticket_types
		SET price = $2, capacity = GREATEST($3, sold)
		WHERE event_id = $1::uuid AND name = 'General'
	`, id, int64(input.Price), input.Capacity); err != nil {
		return domain.Event{}, fmt.Errorf("actualizar tipo de entrada general: %w", err)
	}
	event.TicketTypes, err = listTicketTypes(ctx, tx, id)
	if err != nil {
		return domain.Event{}, fmt.Errorf("listar tipos de entrada actualizados: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return domain.Event{}, fmt.Errorf("confirmar transacción para actualizar evento: %w", err)
	}
	return event, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanEvent(row scanner) (domain.Event, error) {
	var event domain.Event
	err := row.Scan(
		&event.ID,
		&event.Title,
		&event.Description,
		&event.Venue,
		&event.StartsAt,
		&event.Capacity,
		&event.Price,
		&event.CreatedAt,
		&event.UpdatedAt,
	)
	return event, err
}

func scanTicketType(row scanner) (domain.TicketType, error) {
	var ticketType domain.TicketType
	err := row.Scan(
		&ticketType.ID,
		&ticketType.EventID,
		&ticketType.Name,
		&ticketType.Price,
		&ticketType.Capacity,
		&ticketType.Sold,
	)
	return ticketType, err
}

func listTicketTypes(ctx context.Context, tx *sql.Tx, eventID string) ([]domain.TicketType, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id::text, event_id::text, name, price, capacity, sold
		FROM ticket_types
		WHERE event_id = $1::uuid
		ORDER BY name, id
	`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ticketTypes := make([]domain.TicketType, 0)
	for rows.Next() {
		ticketType, err := scanTicketType(rows)
		if err != nil {
			return nil, err
		}
		ticketTypes = append(ticketTypes, ticketType)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ticketTypes, nil
}

func scanEventListItem(row scanner) (domain.EventListItem, error) {
	var event domain.EventListItem
	err := row.Scan(
		&event.ID,
		&event.Title,
		&event.Description,
		&event.Venue,
		&event.StartsAt,
		&event.Capacity,
		&event.Price,
		&event.CreatedAt,
		&event.UpdatedAt,
		&event.Available,
	)
	return event, err
}

func scanAdminEvent(row scanner) (domain.AdminEvent, error) {
	var event domain.AdminEvent
	err := row.Scan(
		&event.ID,
		&event.Title,
		&event.Description,
		&event.Venue,
		&event.StartsAt,
		&event.Capacity,
		&event.Price,
		&event.CreatedAt,
		&event.UpdatedAt,
		&event.Sold,
	)
	return event, err
}
