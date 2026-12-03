package service

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"angular-go-starter/backend/internal/events/domain"
)

const MaxPageSize = 100
const maxTicketPrice = 1<<31 - 1

type Repository interface {
	List(ctx context.Context, offset, limit int) ([]domain.EventListItem, int64, error)
	ListAdmin(ctx context.Context, offset, limit int) ([]domain.AdminEvent, int64, error)
	FindByID(ctx context.Context, id string) (domain.EventDetail, error)
	Create(ctx context.Context, input domain.EventInput) (domain.Event, error)
	Update(ctx context.Context, id string, input domain.EventInput) (domain.Event, error)
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) List(ctx context.Context, page, limit int) (domain.EventPage, error) {
	offset, err := paginationOffset(page, limit)
	if err != nil {
		return domain.EventPage{}, err
	}

	items, total, err := s.repository.List(ctx, offset, limit)
	if err != nil {
		return domain.EventPage{}, err
	}
	return domain.EventPage{Items: items, Page: page, Limit: limit, Total: total}, nil
}

func (s *Service) ListAdmin(ctx context.Context, page, limit int) (domain.AdminEventPage, error) {
	offset, err := paginationOffset(page, limit)
	if err != nil {
		return domain.AdminEventPage{}, err
	}

	items, total, err := s.repository.ListAdmin(ctx, offset, limit)
	if err != nil {
		return domain.AdminEventPage{}, err
	}
	return domain.AdminEventPage{Items: items, Page: page, Limit: limit, Total: total}, nil
}

func (s *Service) FindByID(ctx context.Context, id string) (domain.EventDetail, error) {
	return s.repository.FindByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, input domain.EventInput) (domain.Event, error) {
	input, err := validate(input)
	if err != nil {
		return domain.Event{}, err
	}
	return s.repository.Create(ctx, input)
}

func (s *Service) Update(ctx context.Context, id string, input domain.EventInput) (domain.Event, error) {
	if len(input.TicketTypes) > 0 {
		return domain.Event{}, domain.ErrInvalidEvent
	}
	input, err := validate(input)
	if err != nil {
		return domain.Event{}, err
	}
	return s.repository.Update(ctx, id, input)
}

func validate(input domain.EventInput) (domain.EventInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Venue = strings.TrimSpace(input.Venue)
	if input.Title == "" || input.Venue == "" || input.StartsAt.IsZero() {
		return domain.EventInput{}, domain.ErrInvalidEvent
	}

	if len(input.TicketTypes) == 0 {
		if input.Capacity <= 0 || input.Price < 0 || input.Price > maxTicketPrice ||
			math.Trunc(input.Price) != input.Price {
			return domain.EventInput{}, domain.ErrInvalidEvent
		}
		return input, nil
	}

	names := make(map[string]struct{}, len(input.TicketTypes))
	totalCapacity := int64(0)
	minimumPrice := int64(maxTicketPrice)
	for i := range input.TicketTypes {
		ticketType := &input.TicketTypes[i]
		ticketType.Name = strings.TrimSpace(ticketType.Name)
		nameKey := strings.ToLower(ticketType.Name)
		if ticketType.Name == "" || utf8.RuneCountInString(ticketType.Name) > 100 ||
			ticketType.Price < 0 || ticketType.Price > maxTicketPrice ||
			ticketType.Capacity <= 0 || int64(ticketType.Capacity) > maxTicketPrice-totalCapacity {
			return domain.EventInput{}, domain.ErrInvalidEvent
		}
		if _, exists := names[nameKey]; exists {
			return domain.EventInput{}, domain.ErrInvalidEvent
		}
		names[nameKey] = struct{}{}
		totalCapacity += int64(ticketType.Capacity)
		if ticketType.Price < minimumPrice {
			minimumPrice = ticketType.Price
		}
	}
	input.Capacity = int(totalCapacity)
	input.Price = float64(minimumPrice)
	return input, nil
}

func paginationOffset(page, limit int) (int, error) {
	if page < 1 || limit < 1 || limit > MaxPageSize {
		return 0, domain.ErrInvalidPageRange
	}
	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/limit {
		return 0, domain.ErrInvalidPageRange
	}
	return (page - 1) * limit, nil
}
