//go:build integration

package integration_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"angular-go-starter/backend/internal/auth/middleware"
	"angular-go-starter/backend/internal/auth/token"
	"angular-go-starter/backend/internal/bookings/domain"
	"angular-go-starter/backend/internal/bookings/handlers"
	bookingrepository "angular-go-starter/backend/internal/bookings/repository"
	bookingservice "angular-go-starter/backend/internal/bookings/service"
)

const (
	bookingsDBName     = "tickets"
	bookingsDBUser     = "tickets"
	bookingsDBPassword = "bookings-test-password"
	bookingAdminID     = "11111111-1111-4111-8111-111111111111"
	bookingUserOneID   = "22222222-2222-4222-8222-222222222222"
	bookingUserTwoID   = "33333333-3333-4333-8333-333333333333"
)

type bookingTestEvent struct {
	eventID      string
	ticketTypeID string
}

type noRevocations struct{}

func (noRevocations) IsRevoked(context.Context, string) (bool, error) {
	return false, nil
}

func TestBookingReservationConfirmationCancellationAndConcurrency(t *testing.T) {
	db := startBookingsPostgres(t)
	redisClient := startBookingsRedis(t)
	applyBookingSchemas(t, db)
	insertBookingUsers(t, db)

	tokens, err := token.NewManager("booking-integration-secret-0123456789", "booking-integration", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authenticator := middleware.NewAuthenticator(tokens, noRevocations{}, log.New(io.Discard, "", 0))
	bookingHandler := handlers.New(bookingservice.New(bookingrepository.NewPostgresRepository(db, redisClient)))
	mux := http.NewServeMux()
	mux.Handle("POST /api/bookings", authenticator.RequireAuthentication(http.HandlerFunc(bookingHandler.Create)))
	mux.Handle("GET /api/my-bookings", authenticator.RequireAuthentication(http.HandlerFunc(bookingHandler.MyBookings)))
	mux.Handle("GET /api/bookings/{id}", authenticator.RequireAuthentication(http.HandlerFunc(bookingHandler.Get)))
	mux.Handle("POST /api/bookings/{id}/confirm", authenticator.RequireAuthentication(http.HandlerFunc(bookingHandler.Confirm)))
	mux.Handle("DELETE /api/bookings/{id}", authenticator.RequireAuthentication(http.HandlerFunc(bookingHandler.Cancel)))

	adminToken := issueBookingToken(t, tokens, bookingAdminID, "admin")
	userOneToken := issueBookingToken(t, tokens, bookingUserOneID, "requester")
	userTwoToken := issueBookingToken(t, tokens, bookingUserTwoID, "requester")

	t.Run("reservation is idempotent and confirmation is transactional", func(t *testing.T) {
		event := insertBookingEvent(t, db, 4)
		body := bookingRequestBody(event.ticketTypeID, 2, "same-request")

		first := sendBookingRequest(t, mux, http.MethodPost, "/api/bookings", body, userOneToken)
		if first.Code != http.StatusCreated {
			t.Fatalf("create booking returned %d: %s", first.Code, first.Body.String())
		}
		order := decodeOrder(t, first)
		if order.Status != domain.StatusPending || order.Quantity != 2 || order.UserID != bookingUserOneID {
			t.Fatalf("unexpected pending order: %+v", order)
		}
		timeUntilExpiry := time.Until(order.ExpiresAt)
		if timeUntilExpiry <= 9*time.Minute || timeUntilExpiry > 10*time.Minute+time.Second {
			t.Fatalf("reservation expiry is not close to 10 minutes from now: %s", order.ExpiresAt)
		}

		retry := sendBookingRequest(t, mux, http.MethodPost, "/api/bookings", body, userOneToken)
		if retry.Code != http.StatusCreated {
			t.Fatalf("idempotent retry returned %d: %s", retry.Code, retry.Body.String())
		}
		retriedOrder := decodeOrder(t, retry)
		if retriedOrder.ID != order.ID {
			t.Fatalf("idempotent retry created order %q, want existing order %q", retriedOrder.ID, order.ID)
		}
		assertOrderCount(t, db, "same-request", bookingUserOneID, 1)
		locked, err := redisClient.Get(context.Background(), "booking:lock:"+event.ticketTypeID).Int()
		if err != nil || locked != 2 {
			t.Fatalf("Redis held quantity = %d, err=%v; want 2", locked, err)
		}
		lockTTL, err := redisClient.TTL(context.Background(), "booking:lock:"+event.ticketTypeID).Result()
		if err != nil || lockTTL <= 0 || lockTTL > 10*time.Minute {
			t.Fatalf("Redis lock TTL = %s, err=%v; want (0, 10m]", lockTTL, err)
		}

		confirm := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings/"+order.ID+"/confirm",
			"",
			userOneToken,
		)
		if confirm.Code != http.StatusOK {
			t.Fatalf("confirm returned %d: %s", confirm.Code, confirm.Body.String())
		}
		confirmed := decodeOrder(t, confirm)
		if confirmed.Status != domain.StatusConfirmed {
			t.Fatalf("status = %q, want confirmed", confirmed.Status)
		}
		assertTicketTypeSold(t, db, event.ticketTypeID, 2)

		historyResponse := sendBookingRequest(t, mux, http.MethodGet, "/api/my-bookings", "", userOneToken)
		if historyResponse.Code != http.StatusOK {
			t.Fatalf("booking history returned %d: %s", historyResponse.Code, historyResponse.Body.String())
		}
		var history domain.UserBookingPage
		if err := json.Unmarshal(historyResponse.Body.Bytes(), &history); err != nil {
			t.Fatalf("decode booking history: %v", err)
		}
		if history.Total != 1 || len(history.Items) != 1 {
			t.Fatalf("booking history contains %d items (total %d), want one: %+v",
				len(history.Items), history.Total, history)
		}
		historyItem := history.Items[0]
		if historyItem.ID != order.ID || historyItem.EventTitle != "Integration event" ||
			historyItem.EventStartsAt.IsZero() || historyItem.TicketTypeName != "General" ||
			historyItem.Quantity != 2 || historyItem.TotalPrice != 20000 ||
			historyItem.Status != domain.StatusConfirmed || historyItem.CreatedAt.IsZero() {
			t.Fatalf("unexpected booking history item: %+v", historyItem)
		}

		otherHistory := sendBookingRequest(t, mux, http.MethodGet, "/api/my-bookings", "", userTwoToken)
		if otherHistory.Code != http.StatusOK {
			t.Fatalf("other user's booking history returned %d: %s", otherHistory.Code, otherHistory.Body.String())
		}
		var otherResult domain.UserBookingPage
		if err := json.Unmarshal(otherHistory.Body.Bytes(), &otherResult); err != nil {
			t.Fatalf("decode other user's booking history: %v", err)
		}
		if otherResult.Total != 0 || len(otherResult.Items) != 0 {
			t.Fatalf("booking history exposed another user's order: %+v", otherResult)
		}

		adminGet := sendBookingRequest(t, mux, http.MethodGet, "/api/bookings/"+order.ID, "", adminToken)
		if adminGet.Code != http.StatusOK {
			t.Fatalf("admin GET returned %d: %s", adminGet.Code, adminGet.Body.String())
		}
	})

	t.Run("ticket type capacities have independent reservations", func(t *testing.T) {
		event := insertBookingEvent(t, db, 1)
		vipTypeID := insertBookingTicketType(t, db, event.eventID, "VIP", 25000, 2)

		vip := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings",
			bookingRequestBody(vipTypeID, 2, "vip-capacity"),
			userOneToken,
		)
		if vip.Code != http.StatusCreated {
			t.Fatalf("VIP reservation returned %d: %s", vip.Code, vip.Body.String())
		}
		general := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings",
			bookingRequestBody(event.ticketTypeID, 1, "general-capacity"),
			userTwoToken,
		)
		if general.Code != http.StatusCreated {
			t.Fatalf("General reservation returned %d: %s", general.Code, general.Body.String())
		}
	})

	t.Run("rejects quantity above availability", func(t *testing.T) {
		event := insertBookingEvent(t, db, 1)
		response := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings",
			bookingRequestBody(event.ticketTypeID, 2, "too-many"),
			userOneToken,
		)
		if response.Code != http.StatusConflict {
			t.Fatalf("oversized reservation returned %d, want 409: %s", response.Code, response.Body.String())
		}
	})

	t.Run("cancellation releases availability", func(t *testing.T) {
		event := insertBookingEvent(t, db, 1)
		first := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings",
			bookingRequestBody(event.ticketTypeID, 1, "cancel-me"),
			userOneToken,
		)
		if first.Code != http.StatusCreated {
			t.Fatalf("create booking returned %d: %s", first.Code, first.Body.String())
		}
		order := decodeOrder(t, first)
		cancel := sendBookingRequest(t, mux, http.MethodDelete, "/api/bookings/"+order.ID, "", userOneToken)
		if cancel.Code != http.StatusOK {
			t.Fatalf("cancel returned %d: %s", cancel.Code, cancel.Body.String())
		}
		if cancelled := decodeOrder(t, cancel); cancelled.Status != domain.StatusCancelled {
			t.Fatalf("status = %q, want cancelled", cancelled.Status)
		}

		next := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings",
			bookingRequestBody(event.ticketTypeID, 1, "after-cancel"),
			userTwoToken,
		)
		if next.Code != http.StatusCreated {
			t.Fatalf("booking after cancellation returned %d: %s", next.Code, next.Body.String())
		}
		nextOrder := decodeOrder(t, next)
		confirmed := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings/"+nextOrder.ID+"/confirm",
			"",
			userTwoToken,
		)
		if confirmed.Code != http.StatusOK {
			t.Fatalf("confirm booking after cancellation returned %d: %s", confirmed.Code, confirmed.Body.String())
		}
		assertTicketTypeSold(t, db, event.ticketTypeID, 1)

		cancelConfirmed := sendBookingRequest(
			t,
			mux,
			http.MethodDelete,
			"/api/bookings/"+nextOrder.ID,
			"",
			userTwoToken,
		)
		if cancelConfirmed.Code != http.StatusOK {
			t.Fatalf("cancel confirmed booking returned %d: %s", cancelConfirmed.Code, cancelConfirmed.Body.String())
		}
		assertTicketTypeSold(t, db, event.ticketTypeID, 0)
		last := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings",
			bookingRequestBody(event.ticketTypeID, 1, "after-confirmed-cancel"),
			userOneToken,
		)
		if last.Code != http.StatusCreated {
			t.Fatalf("booking after confirmed cancellation returned %d: %s", last.Code, last.Body.String())
		}
	})

	t.Run("legacy event requests reserve General tickets", func(t *testing.T) {
		event := insertBookingEvent(t, db, 1)
		response := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings",
			legacyBookingRequestBody(event.eventID, 1, "legacy-general"),
			userOneToken,
		)
		if response.Code != http.StatusCreated {
			t.Fatalf("legacy booking returned %d: %s", response.Code, response.Body.String())
		}
		if order := decodeOrder(t, response); order.TicketTypeID != event.ticketTypeID {
			t.Fatalf("legacy event request selected ticket type %q, want %q", order.TicketTypeID, event.ticketTypeID)
		}
	})

	t.Run("legacy Redis holds remain counted for General tickets", func(t *testing.T) {
		event := insertBookingEvent(t, db, 1)
		if err := redisClient.Set(
			context.Background(),
			"booking:lock:"+event.eventID,
			1,
			10*time.Minute,
		).Err(); err != nil {
			t.Fatalf("set legacy event reservation: %v", err)
		}

		response := sendBookingRequest(
			t,
			mux,
			http.MethodPost,
			"/api/bookings",
			bookingRequestBody(event.ticketTypeID, 1, "legacy-redis-hold"),
			userOneToken,
		)
		if response.Code != http.StatusConflict {
			t.Fatalf("reservation with legacy hold returned %d, want 409: %s", response.Code, response.Body.String())
		}
	})

	t.Run("only one user reserves and confirms the last ticket", func(t *testing.T) {
		event := insertBookingEvent(t, db, 1)
		bodyOne := bookingRequestBody(event.ticketTypeID, 1, "last-ticket-user-one")
		bodyTwo := bookingRequestBody(event.ticketTypeID, 1, "last-ticket-user-two")
		type result struct {
			response *httptest.ResponseRecorder
		}
		start := make(chan struct{})
		results := make(chan result, 2)
		var workers sync.WaitGroup
		for _, candidate := range []struct {
			body, accessToken string
		}{
			{body: bodyOne, accessToken: userOneToken},
			{body: bodyTwo, accessToken: userTwoToken},
		} {
			workers.Add(1)
			go func(body, accessToken string) {
				defer workers.Done()
				<-start
				response := sendBookingRequest(t, mux, http.MethodPost, "/api/bookings", body, accessToken)
				results <- result{response: response}
			}(candidate.body, candidate.accessToken)
		}
		close(start)
		workers.Wait()
		close(results)

		var winner *domain.Order
		statuses := map[int]int{}
		for result := range results {
			statuses[result.response.Code]++
			switch result.response.Code {
			case http.StatusCreated:
				order := decodeOrder(t, result.response)
				winner = &order
			case http.StatusConflict:
			default:
				t.Errorf("concurrent reservation returned %d: %s", result.response.Code, result.response.Body.String())
			}
		}
		if statuses[http.StatusCreated] != 1 || statuses[http.StatusConflict] != 1 || winner == nil {
			t.Fatalf("concurrent reservation statuses = %v, want one 201 and one 409", statuses)
		}
		winnerToken := userOneToken
		if winner.UserID == bookingUserTwoID {
			winnerToken = userTwoToken
		}
		confirm := sendBookingRequest(t, mux, http.MethodPost, "/api/bookings/"+winner.ID+"/confirm", "", winnerToken)
		if confirm.Code != http.StatusOK {
			t.Fatalf("winning confirmation returned %d: %s", confirm.Code, confirm.Body.String())
		}
		if confirmed := decodeOrder(t, confirm); confirmed.Status != domain.StatusConfirmed {
			t.Fatalf("winning order status = %q, want confirmed", confirmed.Status)
		}
		assertTicketTypeSold(t, db, event.ticketTypeID, 1)
	})
}

func TestSchemaBackfillsExistingOrdersToGeneralTicketType(t *testing.T) {
	db := startBookingsPostgres(t)
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve integration test file path")
	}
	base := filepath.Dir(currentFile)
	applySQLFile(t, db, filepath.Join(base, "..", "..", "auth", "repository", "schema.sql"))
	applySQLFile(t, db, filepath.Join(base, "..", "..", "events", "repository", "schema.sql"))
	insertBookingUsers(t, db)
	event := insertBookingEvent(t, db, 20)

	if _, err := db.Exec(`
		CREATE TABLE orders (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES auth_users(id) ON DELETE CASCADE,
			event_id UUID NOT NULL REFERENCES events(id) ON DELETE RESTRICT,
			quantity INTEGER NOT NULL CHECK (quantity > 0),
			status TEXT NOT NULL CHECK (status IN ('pending', 'confirmed', 'cancelled')),
			idempotency_key TEXT NOT NULL CHECK (length(trim(idempotency_key)) BETWEEN 1 AND 200),
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (user_id, idempotency_key)
		)
	`); err != nil {
		t.Fatalf("create legacy orders table: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO orders (user_id, event_id, quantity, status, idempotency_key, expires_at)
		VALUES ($1::uuid, $2::uuid, 2, 'pending', 'legacy-order', now() + interval '5 minutes')
	`, bookingUserOneID, event.eventID); err != nil {
		t.Fatalf("insert legacy order: %v", err)
	}

	applySQLFile(t, db, filepath.Join(base, "..", "repository", "schema.sql"))

	var ticketTypeID string
	if err := db.QueryRow(`
		SELECT ticket_type_id::text FROM orders WHERE idempotency_key = 'legacy-order'
	`).Scan(&ticketTypeID); err != nil {
		t.Fatalf("read migrated order ticket type: %v", err)
	}
	if ticketTypeID != event.ticketTypeID {
		t.Fatalf("migrated order ticket type = %q, want %q", ticketTypeID, event.ticketTypeID)
	}
	var updatedAt time.Time
	if err := db.QueryRow(`
		SELECT updated_at FROM orders WHERE idempotency_key = 'legacy-order'
	`).Scan(&updatedAt); err != nil {
		t.Fatalf("read migrated order updated_at: %v", err)
	}
	if updatedAt.IsZero() {
		t.Fatal("migrated order updated_at is zero")
	}
}

func startBookingsPostgres(t *testing.T) *sql.DB {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:16-alpine",
			ExposedPorts: []string{"5432/tcp"},
			Env: map[string]string{
				"POSTGRES_DB":       bookingsDBName,
				"POSTGRES_USER":     bookingsDBUser,
				"POSTGRES_PASSWORD": bookingsDBPassword,
			},
			WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(90 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("start PostgreSQL test container: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := container.Terminate(cleanupCtx); err != nil {
			t.Errorf("terminate PostgreSQL test container: %v", err)
		}
	})

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("get PostgreSQL container host: %v", err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatalf("get PostgreSQL mapped port: %v", err)
	}
	connectionString := fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=disable",
		bookingsDBUser,
		bookingsDBPassword,
		net.JoinHostPort(host, port.Port()),
		bookingsDBName,
	)
	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		t.Fatalf("open PostgreSQL connection: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close PostgreSQL connection: %v", err)
		}
	})
	pingPostgres(t, ctx, db)
	return db
}

func startBookingsRedis(t *testing.T) *redis.Client {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:8-alpine",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForListeningPort("6379/tcp").WithStartupTimeout(90 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("start Redis test container: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := container.Terminate(cleanupCtx); err != nil {
			t.Errorf("terminate Redis test container: %v", err)
		}
	})
	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("get Redis container host: %v", err)
	}
	port, err := container.MappedPort(ctx, "6379/tcp")
	if err != nil {
		t.Fatalf("get Redis mapped port: %v", err)
	}
	client := redis.NewClient(&redis.Options{Addr: net.JoinHostPort(host, port.Port())})
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close Redis client: %v", err)
		}
	})
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("ping Redis test container: %v", err)
	}
	return client
}

func pingPostgres(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	pingCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		if err := db.PingContext(pingCtx); err == nil {
			return
		}
		select {
		case <-pingCtx.Done():
			t.Fatalf("ping PostgreSQL test container: %v", pingCtx.Err())
		case <-ticker.C:
		}
	}
}

func applyBookingSchemas(t *testing.T, db *sql.DB) {
	t.Helper()
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve integration test file path")
	}
	base := filepath.Dir(currentFile)
	schemas := []string{
		filepath.Join(base, "..", "..", "auth", "repository", "schema.sql"),
		filepath.Join(base, "..", "..", "events", "repository", "schema.sql"),
		filepath.Join(base, "..", "repository", "schema.sql"),
	}
	for _, path := range schemas {
		applySQLFile(t, db, path)
	}
}

func applySQLFile(t *testing.T, db *sql.DB, path string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read schema %s: %v", path, err)
	}
	for _, statement := range strings.Split(string(content), ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("apply schema statement from %s: %v", path, err)
		}
	}
}

func insertBookingUsers(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, user := range []struct {
		id, email, role string
	}{
		{bookingAdminID, "booking-admin@example.com", "admin"},
		{bookingUserOneID, "booking-one@example.com", "requester"},
		{bookingUserTwoID, "booking-two@example.com", "requester"},
	} {
		if _, err := db.Exec(
			`INSERT INTO auth_users (id, email, password_hash, role) VALUES ($1::uuid, $2, 'unused', $3)`,
			user.id,
			user.email,
			user.role,
		); err != nil {
			t.Fatalf("insert booking test user: %v", err)
		}
	}
}

func insertBookingEvent(t *testing.T, db *sql.DB, capacity int) bookingTestEvent {
	t.Helper()
	var eventID string
	err := db.QueryRow(`
		INSERT INTO events (title, venue, starts_at, capacity)
		VALUES ('Integration event', 'Main Hall', now() + interval '1 day', $1)
		RETURNING id::text
	`, capacity).Scan(&eventID)
	if err != nil {
		t.Fatalf("insert booking test event: %v", err)
	}
	ticketTypeID := insertBookingTicketType(t, db, eventID, "General", 10000, capacity)
	return bookingTestEvent{eventID: eventID, ticketTypeID: ticketTypeID}
}

func insertBookingTicketType(t *testing.T, db *sql.DB, eventID, name string, price, capacity int) string {
	t.Helper()
	var ticketTypeID string
	if err := db.QueryRow(`
		INSERT INTO ticket_types (event_id, name, price, capacity)
		VALUES ($1::uuid, $2, $3, $4)
		RETURNING id::text
	`, eventID, name, price, capacity).Scan(&ticketTypeID); err != nil {
		t.Fatalf("insert booking test ticket type: %v", err)
	}
	return ticketTypeID
}

func issueBookingToken(t *testing.T, tokens *token.Manager, userID, role string) string {
	t.Helper()
	raw, _, err := tokens.Issue(userID, role)
	if err != nil {
		t.Fatalf("issue %s test token: %v", role, err)
	}
	return raw
}

func bookingRequestBody(ticketTypeID string, quantity int, key string) string {
	return fmt.Sprintf(
		`{"ticket_type_id":%q,"quantity":%d,"idempotency_key":%q}`,
		ticketTypeID,
		quantity,
		key,
	)
}

func legacyBookingRequestBody(eventID string, quantity int, key string) string {
	return fmt.Sprintf(
		`{"event_id":%q,"quantity":%d,"idempotency_key":%q}`,
		eventID,
		quantity,
		key,
	)
}

func sendBookingRequest(
	t *testing.T,
	handler http.Handler,
	method, path, body, accessToken string,
) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if accessToken != "" {
		request.Header.Set("Authorization", "Bearer "+accessToken)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func decodeOrder(t *testing.T, response *httptest.ResponseRecorder) domain.Order {
	t.Helper()
	var order domain.Order
	if err := json.Unmarshal(response.Body.Bytes(), &order); err != nil {
		t.Fatalf("decode booking response: %v", err)
	}
	return order
}

func assertOrderCount(t *testing.T, db *sql.DB, key, userID string, expected int) {
	t.Helper()
	var count int
	if err := db.QueryRow(
		`SELECT count(*) FROM orders WHERE user_id = $1::uuid AND idempotency_key = $2`,
		userID,
		key,
	).Scan(&count); err != nil {
		t.Fatalf("count idempotent orders: %v", err)
	}
	if count != expected {
		t.Fatalf("order count = %d, want %d", count, expected)
	}
}

func assertTicketTypeSold(t *testing.T, db *sql.DB, ticketTypeID string, expected int) {
	t.Helper()
	var sold int
	if err := db.QueryRow(`SELECT sold FROM ticket_types WHERE id = $1::uuid`, ticketTypeID).Scan(&sold); err != nil {
		t.Fatalf("query sold tickets by ticket type: %v", err)
	}
	if sold != expected {
		t.Fatalf("sold = %d, want %d", sold, expected)
	}
}
