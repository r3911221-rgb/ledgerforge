package main

import (
	"flag"
	"github.com/ledgerflow/auth/migrations"
	"github.com/ledgerflow/shared-go/pkg/migrate"
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	httpadapter "github.com/ledgerflow/auth/internal/adapter/http"
	"github.com/ledgerflow/auth/internal/adapter/postgres"
	"github.com/ledgerflow/auth/internal/usecase"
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
		port = "8086"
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

	repo := postgres.NewAuthRepo(pool)
	uc := usecase.NewAuthUsecase(repo)
	handler := httpadapter.NewHandler(uc, pool)
	adminKey := os.Getenv("ADMIN_KEY")
	if adminKey == "" {
		log.Fatal("ADMIN_KEY is required")
	}
	root := httpadapter.AdminOnly(adminKey, handler.Routes())

	log.Printf("Auth API running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, root))
}
