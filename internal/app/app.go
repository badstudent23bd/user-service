package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpHandler "user-service/internal/handler/http"
	"user-service/internal/middleware"
	"user-service/internal/repository"
	userRepo "user-service/internal/repository/_postgres/users"
	"user-service/internal/usecase"
	"user-service/pkg/modules"

	"user-service/internal/database/postgres"
)

func Run() error {
	ctx := context.Background()
	cfg := modules.LoadPostgreConfigFromEnv()

	if err := RunMigrationCheck(ctx, cfg); err != nil {
		return fmt.Errorf("migration check failed: %w", err)
	}

	db, err := postgres.Connect(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	repos := repository.Repositories{
		User: userRepo.NewUserRepository(db.SQLX),
	}
	uc := usecase.NewUserUsecase(repos.User)
	h := httpHandler.NewUserHandler(uc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not found"}`))
	})

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		apiKey = "secret"
	}

	protected := middleware.APIKeyAuth(apiKey, mux)
	logged := middleware.Logging(protected)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      logged,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("server is running on %s", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen and serve: %w", err)
		}
	case <-quit:
		log.Printf("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}

	return nil
}
