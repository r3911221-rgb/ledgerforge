package main

import (
	"flag"
	"github.com/ledgerflow/ledger/migrations"
	"github.com/ledgerflow/shared-go/pkg/migrate"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	httpadapter "github.com/ledgerflow/ledger/internal/adapter/http"
	"github.com/ledgerflow/ledger/internal/adapter/postgres"
	"github.com/ledgerflow/ledger/internal/config"
	authmw "github.com/ledgerflow/shared-go/pkg/auth"
	"github.com/ledgerflow/ledger/internal/usecase"
)

func main() {
	migrateOnly := flag.Bool("migrate", false, "run migrations and exit")
	flag.Parse()
	cfg := config.Load()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("db connect: ", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("db ping: ", err)
	}

	if *migrateOnly {
		if err := migrate.Run(ctx, pool, migrations.FS); err != nil {
			log.Fatal("migrate: ", err)
		}
		return
	}

	// Wire layers: repository -> usecase -> HTTP handler
	repo := postgres.NewLedgerRepo(pool)
	uc := usecase.NewLedgerUsecase(repo)
	handler := httpadapter.NewHandler(uc, pool)
	authURL := os.Getenv("AUTH_URL")
	if authURL == "" {
		authURL = "http://localhost:8086"
	}
	root := authmw.Middleware(authmw.NewClient(authURL), "/health")(handler.Routes())

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      root,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// Run server in background goroutine
	go func() {
		log.Printf("Ledger API running on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server error: ", err)
		}
	}()

	// Wait for SIGINT or SIGTERM
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down gracefully...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Println("graceful shutdown error: ", err)
	}
	log.Println("server stopped")
}
