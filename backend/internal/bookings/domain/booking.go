package domain

import (
	"errors"
	"time"
)

var (
	ErrInvalidBooking     = errors.New("reserva inválida")
	ErrEventNotFound      = errors.New("evento no encontrado")
	ErrTicketTypeNotFound = errors.New("tipo de entrada no encontrado")
	ErrBookingNotFound    = errors.New("reserva no encontrada")
	ErrBookingConflict    = errors.New("reserva en conflicto")
	ErrBookingExpired     = errors.New("reserva expirada")
	ErrForbidden          = errors.New("sin permiso para acceder a la reserva")
	ErrRedisUnavailable   = errors.New("servicio de reservas no disponible")
	ErrInvalidPageRange   = errors.New("paginación inválida")
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusConfirmed Status = "confirmed"
	StatusCancelled Status = "cancelled"
)

type Order struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	EventID        string    `json:"event_id"`
	TicketTypeID   string    `json:"ticket_type_id"`
	Quantity       int       `json:"quantity"`
	Status         Status    `json:"status"`
	IdempotencyKey string    `json:"idempotency_key"`
	ExpiresAt      time.Time `json:"expires_at"`
	CreatedAt      time.Time `json:"created_at"`
}

type AdminBooking struct {
	Order
	UserEmail  string `json:"user_email"`
	EventTitle string `json:"event_title"`
}

type AdminBookingPage struct {
	Items []AdminBooking `json:"items"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
	Total int64          `json:"total"`
}

type UserBooking struct {
	ID             string    `json:"id"`
	EventTitle     string    `json:"event_title"`
	EventStartsAt  time.Time `json:"event_starts_at"`
	TicketTypeName string    `json:"ticket_type_name"`
	Quantity       int       `json:"quantity"`
	TotalPrice     int64     `json:"total_price"`
	Status         Status    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type UserBookingPage struct {
	Items []UserBooking `json:"items"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

type CreateInput struct {
	TicketTypeID   string `json:"ticket_type_id"`
	EventID        string `json:"event_id,omitempty"`
	Quantity       int    `json:"quantity"`
	IdempotencyKey string `json:"idempotency_key"`
}
