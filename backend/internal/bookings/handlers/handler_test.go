package handlers

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"angular-go-starter/backend/internal/auth/middleware"
	"angular-go-starter/backend/internal/auth/token"
	"angular-go-starter/backend/internal/bookings/domain"
)

type fakeBookingService struct {
	page       int
	limit      int
	userID     string
	listedMine bool
	mineResult *domain.UserBookingPage
}

func (*fakeBookingService) Create(context.Context, string, domain.CreateInput) (domain.Order, error) {
	return domain.Order{}, nil
}

func (*fakeBookingService) Get(context.Context, string, string, string) (domain.Order, error) {
	return domain.Order{}, nil
}

func (s *fakeBookingService) ListAll(_ context.Context, page, limit int) (domain.AdminBookingPage, error) {
	s.page, s.limit = page, limit
	return domain.AdminBookingPage{
		Items: []domain.AdminBooking{{
			Order:      domain.Order{Quantity: 2},
			UserEmail:  "buyer@example.com",
			EventTitle: "Concert",
		}},
		Page:  page,
		Limit: limit,
		Total: 1,
	}, nil
}

func (s *fakeBookingService) ListMine(
	_ context.Context,
	userID string,
	page, limit int,
) (domain.UserBookingPage, error) {
	s.userID, s.page, s.limit = userID, page, limit
	s.listedMine = true
	if s.mineResult != nil {
		result := *s.mineResult
		result.Page = page
		result.Limit = limit
		return result, nil
	}
	return domain.UserBookingPage{
		Items: []domain.UserBooking{{
			ID:             "order-1",
			EventTitle:     "Concert",
			EventStartsAt:  time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
			TicketTypeName: "VIP",
			Quantity:       2,
			TotalPrice:     50000,
			Status:         domain.StatusConfirmed,
			CreatedAt:      time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC),
		}},
		Page:  page,
		Limit: limit,
		Total: 1,
	}, nil
}

func (*fakeBookingService) Confirm(context.Context, string, string) (domain.Order, error) {
	return domain.Order{}, nil
}

func (*fakeBookingService) Cancel(context.Context, string, string) (domain.Order, error) {
	return domain.Order{}, nil
}

func TestAdminListReturnsPaginatedBookingDetails(t *testing.T) {
	t.Parallel()

	bookings := &fakeBookingService{}
	handler := New(bookings)
	response := httptest.NewRecorder()
	handler.AdminList(response, httptest.NewRequest(http.MethodGet, "/api/admin/bookings?page=2&limit=5", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}
	if bookings.page != 2 || bookings.limit != 5 {
		t.Fatalf("unexpected pagination: page=%d limit=%d", bookings.page, bookings.limit)
	}
	var result domain.AdminBookingPage
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].UserEmail != "buyer@example.com" ||
		result.Items[0].EventTitle != "Concert" || result.Items[0].Quantity != 2 {
		t.Fatalf("unexpected admin bookings response: %+v", result)
	}
}

func TestAdminListRejectsNonAdmin(t *testing.T) {
	t.Parallel()

	tokens, err := token.NewManager("0123456789abcdef0123456789abcdef", "test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rawToken, _, err := tokens.Issue("user-123", "requester")
	if err != nil {
		t.Fatal(err)
	}
	authenticator := middleware.NewAuthenticator(tokens, noRevocations{}, log.New(io.Discard, "", 0))
	protected := authenticator.RequireAuthentication(
		authenticator.RequireRoles("admin")(http.HandlerFunc(New(&fakeBookingService{}).AdminList)),
	)
	request := httptest.NewRequest(http.MethodGet, "/api/admin/bookings", nil)
	request.Header.Set("Authorization", "Bearer "+rawToken)
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected status 403 for non-admin, got %d", response.Code)
	}
}

func TestMyBookingsUsesAuthenticatedUserAndPagination(t *testing.T) {
	t.Parallel()

	tokens, err := token.NewManager("0123456789abcdef0123456789abcdef", "test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rawToken, _, err := tokens.Issue("user-123", "requester")
	if err != nil {
		t.Fatal(err)
	}

	bookings := &fakeBookingService{}
	authenticator := middleware.NewAuthenticator(tokens, noRevocations{}, log.New(io.Discard, "", 0))
	protected := authenticator.RequireAuthentication(http.HandlerFunc(New(bookings).MyBookings))
	request := httptest.NewRequest(http.MethodGet, "/api/my-bookings?page=1&limit=20", nil)
	request.Header.Set("Authorization", "Bearer "+rawToken)
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}
	if bookings.userID != "user-123" || bookings.page != 1 || bookings.limit != 20 {
		t.Fatalf("unexpected service arguments: user=%q page=%d limit=%d",
			bookings.userID, bookings.page, bookings.limit)
	}
	var result domain.UserBookingPage
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0].EventTitle != "Concert" ||
		result.Items[0].TicketTypeName != "VIP" || result.Items[0].Quantity != 2 ||
		result.Items[0].TotalPrice != 50000 || result.Items[0].Status != domain.StatusConfirmed {
		t.Fatalf("unexpected booking history response: %+v", result)
	}
}

func TestMyBookingsRequiresAuthenticationClaims(t *testing.T) {
	t.Parallel()

	response := httptest.NewRecorder()
	New(&fakeBookingService{}).MyBookings(
		response,
		httptest.NewRequest(http.MethodGet, "/api/my-bookings", nil),
	)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", response.Code)
	}
}

func TestMyBookingsUsesDefaultPaginationAndReturnsEmptyArray(t *testing.T) {
	t.Parallel()

	tokens, err := token.NewManager("0123456789abcdef0123456789abcdef", "test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rawToken, _, err := tokens.Issue("user-123", "requester")
	if err != nil {
		t.Fatal(err)
	}

	bookings := &fakeBookingService{
		mineResult: &domain.UserBookingPage{Items: []domain.UserBooking{}, Total: 0},
	}
	authenticator := middleware.NewAuthenticator(tokens, noRevocations{}, log.New(io.Discard, "", 0))
	protected := authenticator.RequireAuthentication(http.HandlerFunc(New(bookings).MyBookings))
	request := httptest.NewRequest(http.MethodGet, "/api/my-bookings", nil)
	request.Header.Set("Authorization", "Bearer "+rawToken)
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", response.Code, response.Body.String())
	}
	if bookings.userID != "user-123" || bookings.page != defaultPage ||
		bookings.limit != defaultLimit || !bookings.listedMine {
		t.Fatalf("unexpected defaults or user scope: %+v", bookings)
	}
	var result domain.UserBookingPage
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Items == nil || len(result.Items) != 0 {
		t.Fatalf("expected an empty array, got %+v", result.Items)
	}
	if result.Total != 0 || result.Page != defaultPage || result.Limit != defaultLimit {
		t.Fatalf("unexpected page metadata: %+v", result)
	}
}

func TestMyBookingsRejectsLimitAboveMaximum(t *testing.T) {
	t.Parallel()

	tokens, err := token.NewManager("0123456789abcdef0123456789abcdef", "test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rawToken, _, err := tokens.Issue("user-123", "requester")
	if err != nil {
		t.Fatal(err)
	}

	bookings := &fakeBookingService{}
	authenticator := middleware.NewAuthenticator(tokens, noRevocations{}, log.New(io.Discard, "", 0))
	protected := authenticator.RequireAuthentication(http.HandlerFunc(New(bookings).MyBookings))
	request := httptest.NewRequest(http.MethodGet, "/api/my-bookings?page=1&limit=101", nil)
	request.Header.Set("Authorization", "Bearer "+rawToken)
	response := httptest.NewRecorder()
	protected.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 for excessive limit, got %d", response.Code)
	}
	if bookings.listedMine {
		t.Fatal("service should not be called with an excessive limit")
	}
}

type noRevocations struct{}

func (noRevocations) IsRevoked(context.Context, string) (bool, error) {
	return false, nil
}
