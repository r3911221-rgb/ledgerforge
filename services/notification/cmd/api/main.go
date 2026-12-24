package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	httpadapter "github.com/ledgerflow/notification/internal/adapter/http"
	authadapter "github.com/ledgerflow/notification/internal/adapter/auth"
	authmw "github.com/ledgerflow/shared-go/pkg/auth"
	"github.com/ledgerflow/notification/internal/adapter/postgres"
	"github.com/ledgerflow/notification/internal/usecase"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://u0_a222@localhost:5432/ledgerforge?sslmode=disable"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8088"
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

	repo := postgres.NewNotificationRepo(pool)
	uc := usecase.NewNotificationUsecase(repo)
	handler := httpadapter.NewHandler(uc, pool)
	authURL := os.Getenv("AUTH_URL")
	if authURL == "" {
		authURL = "http://127.0.0.1:8086"
	}
	root := authmw.Middleware(authadapter.NewClient(authURL), "/health")(handler.Routes())

	log.Printf("Notification API running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, root))
}
