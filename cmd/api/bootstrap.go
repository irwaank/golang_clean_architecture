package main

import (
	"database/sql"
	"log"
	"net/http"
    "time"

	"go_pupuk/internal/handler"
	"go_pupuk/internal/repository"
	"go_pupuk/internal/service"
	"go_pupuk/pkg/config"

	_ "github.com/jackc/pgx/v5/stdlib" // Driver Postgres
)

func initiationDatabase(cfg config.Configuration) *sql.DB {
    db, err := sql.Open("pgx", cfg.ReadApplicationDatabaseConfiguration())
    if err != nil {
        log.Fatal("Failed to connect DB:", err)
    }
    if err := db.Ping(); err != nil {
        log.Fatal("DB Unreachable:", err)
    }
    return db
}

func initiationRouter(db *sql.DB, cfg config.Configuration) *http.ServeMux {
    // A. Init Repositories
    exampleRepo := repository.NewPostgresExampleRepository(db)
    postRepo := repository.NewJsonPlaceholderRepository()

    // B. Init Services
    contextTimeout := 5 * time.Second
    exampleService := service.NewExampleService(exampleRepo, contextTimeout)
    postService := service.NewPostService(postRepo)

    // C. Init Handlers
    exampleHandler := handler.NewExampleHandler(exampleService)
    postHandler := handler.NewPostHandler(postService)

    // D. Wiring Routes
    mux := http.NewServeMux()
    mux.HandleFunc("POST /examples", exampleHandler.Create)
    mux.HandleFunc("GET /examples", exampleHandler.Fetch)
    mux.HandleFunc("GET /posts", postHandler.Fetch)

    return mux
}