package main

import (
	"flag"
	"github.com/ledgerflow/reconciliation/migrations"
	"github.com/ledgerflow/shared-go/pkg/migrate"
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	httpadapter "github.com/ledgerflow/reconciliation/internal/adapter/http"
	authmw "github.com/ledgerflow/shared-go/pkg/auth"
	"github.com/ledgerflow/reconciliation/internal/adapter/postgres"
	"github.com/ledgerflow/reconciliation/internal/usecase"
)

func main() {
	migrateOnly := flag.Bool("migrate", false, "run migrations and exit")
	flag.Parse()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://u0_a222@localhost:5432/ledgerforge?sslmode=disable"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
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

	repo := postgres.NewReconRepo(pool)
	uc := usecase.NewReconciliationUsecase(repo)
	handler := httpadapter.NewHandler(uc, pool)
	authURL := os.Getenv("AUTH_URL")
	if authURL == "" {
		authURL = "http://127.0.0.1:8086"
	}
	root := authmw.Middleware(authmw.NewClient(authURL), "/health")(handler.Routes())

	log.Printf("Reconciliation API running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, root))
}
