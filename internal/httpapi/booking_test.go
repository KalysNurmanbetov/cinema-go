package httpapi_test

import (
	"cinema/internal/httpapi"
	"cinema/internal/repository/postgres"
	"cinema/internal/usecase"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"cinema/pkg/clock"
	pgpkg "cinema/pkg/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

var dsn string

func TestMain(m *testing.M) {
	ctx := context.Background()

	//Create the test container (like in docker compose)
	ctr, err := tcpostgres.Run(ctx, "postgres:17",
		tcpostgres.WithDatabase("cinema"),
		tcpostgres.WithUsername("admin"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		log.Fatal(err)
	}

	//Build the dsn from container (what is sslmode?)
	dsn, err = ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	//Need for goose -> database with correct api (pgx driver)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}
	if err := goose.Up(db, "../../migrations"); err != nil {
		log.Fatal(err)
	}
	db.Close()

	code := m.Run()

	_ = testcontainers.TerminateContainer(ctr)
	os.Exit(code)
}

func newTestServer(t *testing.T) (*httptest.Server, *pgxpool.Pool) {
	t.Helper()

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	txManger := pgpkg.NewTxManager(pool)

	bookingRepo := postgres.NewBookingRepository(txManger)
	bookingUsecase := usecase.NewBookingUseCase(txManger, clock.SystemClock{}, bookingRepo)
	handler := httpapi.NewBookingHandler(bookingUsecase)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	srv := httptest.NewServer(mux)

	t.Cleanup(srv.Close)

	return srv, pool
}

func seedScreening(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	ctx := context.Background()

	var movieId, roomId, screeningId int

	// DB is shared between tests, so make unique data per test (movies.title is UNIQUE)
	title := fmt.Sprintf("Test Movie %s", t.Name())

	if err := pool.QueryRow(
		ctx,
		"INSERT INTO movies (title) VALUES ($1) RETURNING id",
		title,
	).Scan(&movieId); err != nil {
		t.Fatal(err)
	}

	if err := pool.QueryRow(
		ctx,
		"INSERT INTO rooms (room_name, row_amount, column_amount) VALUES ($1, 10, 15) RETURNING id",
		"Room "+t.Name(),
	).Scan(&roomId); err != nil {
		t.Fatal(err)
	}

	if err := pool.QueryRow(
		ctx,
		`INSERT INTO screenings (movie_id, room_id, starts_at, ends_at) VALUES ($1, $2, now(), now() + interval '2 hours') RETURNING id`,
		movieId,
		roomId,
	).Scan(&screeningId); err != nil {
		t.Fatal(err)
	}

	return screeningId
}

func createBody(t *testing.T, dto httpapi.CreateBookingDto) string {
	t.Helper()
	data, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("failed to marshal CreateBookingDto: %v", err)
	}

	return string(data)
}

func TestCreateBooking_DoubleBooking(t *testing.T) {
	srv, pool := newTestServer(t)
	screeningId := seedScreening(t, pool)

	body := createBody(t, httpapi.CreateBookingDto{
		ScreeningId: screeningId,
		Seats:       []httpapi.CreateSeatDto{{Row: 1, Column: 1}}},
	)

	resp1, err := http.Post(srv.URL+"/bookings", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp1.Body.Close()

	resp2, err := http.Post(srv.URL+"/bookings", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()

	if resp1.StatusCode != http.StatusCreated {
		t.Errorf("booking 1 should be created. got %d, want %d", resp1.StatusCode, http.StatusCreated)
	}

	if resp2.StatusCode != http.StatusConflict {
		t.Errorf("booking 2 should be rejected. got %d, want %d", resp2.StatusCode, http.StatusConflict)
	}

	var count int
	if err := pool.QueryRow(
		context.Background(),
		"SELECT count(*) FROM bookings WHERE screening_id = $1",
		screeningId,
	).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("it should be only one booking: got %d, want %d", count, 1)
	}
}

func TestCreateBooking_Concurent_OverlappingSeats(t *testing.T) {
	srv, pool := newTestServer(t)
	screeningId := seedScreening(t, pool)

	bodyA := createBody(t, httpapi.CreateBookingDto{
		ScreeningId: screeningId,
		Seats: []httpapi.CreateSeatDto{
			{Row: 1, Column: 1},
			{Row: 1, Column: 2},
			{Row: 1, Column: 3},
			{Row: 1, Column: 4},
		}},
	)
	bodyB := createBody(t, httpapi.CreateBookingDto{
		ScreeningId: screeningId,
		Seats: []httpapi.CreateSeatDto{
			{Row: 1, Column: 4},
			{Row: 1, Column: 3},
			{Row: 1, Column: 2},
			{Row: 1, Column: 1},
		}},
	)
	bodyC := createBody(t, httpapi.CreateBookingDto{
		ScreeningId: screeningId,
		Seats: []httpapi.CreateSeatDto{
			{Row: 1, Column: 4},
			{Row: 1, Column: 5},
			{Row: 1, Column: 6},
			{Row: 1, Column: 7},
		}},
	)
	bodyD := createBody(t, httpapi.CreateBookingDto{
		ScreeningId: screeningId,
		Seats: []httpapi.CreateSeatDto{
			{Row: 1, Column: 8},
			{Row: 1, Column: 9},
		}},
	)

	bodies := []string{bodyA, bodyB, bodyC, bodyD}
	codes := make(chan int, len(bodies))

	var wg sync.WaitGroup
	for i := range bodies {
		wg.Go(func() {
			resp, err := http.Post(srv.URL+"/bookings", "application/json", strings.NewReader(bodies[i]))
			if err != nil {
				// t.Fatal must not be called from a non-test goroutine
				t.Error(err)
				return
			}
			defer resp.Body.Close()
			codes <- resp.StatusCode
		})
	}
	wg.Wait()
	close(codes)

	codeCreated := 0
	codeConflicted := 0

	for code := range codes {
		switch code {
		case http.StatusCreated:
			codeCreated++
		case http.StatusConflict:
			codeConflicted++
		}
	}

	if codeCreated != 2 {
		t.Errorf("should be two booking cretead. got %d", codeCreated)
	}

	if codeConflicted != 2 {
		t.Errorf("should be two booking rejected. got %d", codeConflicted)
	}

	var count int
	if err := pool.QueryRow(
		context.Background(),
		"SELECT count(*) FROM bookings WHERE screening_id = $1",
		screeningId,
	).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("it should be only two bookings: got %d, want %d", count, 2)
	}

}

//Сancel,Confirm
