package domain

import (
	"errors"
	"time"
)

var (
	ErrEventNotFound    = errors.New("evento no encontrado")
	ErrInvalidEvent     = errors.New("evento inválido")
	ErrInvalidPageRange = errors.New("paginación inválida")
)

type Event struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Venue       string       `json:"venue"`
	StartsAt    time.Time    `json:"starts_at"`
	Capacity    int          `json:"capacity"`
	Price       float64      `json:"price"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	TicketTypes []TicketType `json:"ticket_types,omitempty"`
}

type TicketType struct {
	ID       string `json:"id"`
	EventID  string `json:"event_id"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Capacity int    `json:"capacity"`
	Sold     int    `json:"sold"`
}

type TicketTypeInput struct {
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Capacity int    `json:"capacity"`
}

type EventDetail struct {
	Event
	Available int `json:"available"`
}

type EventListItem struct {
	Event
	Available int `json:"available"`
}

type EventInput struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Venue       string            `json:"venue"`
	StartsAt    time.Time         `json:"starts_at"`
	Capacity    int               `json:"capacity"`
	Price       float64           `json:"price"`
	TicketTypes []TicketTypeInput `json:"ticket_types,omitempty"`
}

type EventPage struct {
	Items []EventListItem `json:"items"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
	Total int64           `json:"total"`
}

type AdminEvent struct {
	Event
	Sold int `json:"sold"`
}

type AdminEventPage struct {
	Items []AdminEvent `json:"items"`
	Page  int          `json:"page"`
	Limit int          `json:"limit"`
	Total int64        `json:"total"`
}
