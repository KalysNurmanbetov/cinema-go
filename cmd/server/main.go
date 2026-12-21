package main

import (
	"cinema/internal/config"
	"cinema/internal/httpapi"
	"cinema/internal/logger"
	"cinema/internal/repository/postgres"
	"cinema/internal/usecase"
	"cinema/pkg/clock"
	pgpkg "cinema/pkg/postgres"
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	cfg := config.MustLoad()
	logger.Init(cfg.Env)

	pool, err := pgxpool.New(ctx, cfg.Postgres.DNS())
	if err != nil {
		slog.Error("Pool is not created", "err", err)
	}
	defer pool.Close()

	mux := http.NewServeMux()

	txManager := pgpkg.NewTxManager(pool)

	roomRepository := postgres.NewRoomRepository(txManager)
	roomUsecase := usecase.NewRoomUseCase(txManager, roomRepository)
	roomHandler := httpapi.NewRoomHandler(roomUsecase)
	roomHandler.RegisterRoutes(mux)

	movieRepository := postgres.NewMovieRepository(txManager)
	movieUseCase := usecase.NewMovieUsecase(txManager, movieRepository)
	movieHandler := httpapi.NewMovieHandler(movieUseCase)
	movieHandler.RegisterRoutes(mux)

	screeningRepository := postgres.NewScreeningRepository(txManager)
	screeningUseCase := usecase.NewScreeningUsecase(txManager, screeningRepository)
	screeningHandler := httpapi.NewScreeningHandler(screeningUseCase)
	screeningHandler.RegisterRoutes(mux)

	bookingRepository := postgres.NewBookingRepository(txManager)
	bookingUsecase := usecase.NewBookingUseCase(txManager, clock.SystemClock{}, bookingRepository)
	bookingHandler := httpapi.NewBookingHandler(bookingUsecase)
	bookingHandler.RegisterRoutes(mux)

	wrappedMux := httpapi.RequestMiddleware(mux)

	slog.Info("server started...", "address", cfg.Address)
	if err := http.ListenAndServe(cfg.HTTPServer.Address, wrappedMux); err != nil {
		slog.Error("server start is failed", "err", err)
	}

}
