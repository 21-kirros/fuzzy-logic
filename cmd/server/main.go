package main

import (
	"context"
	"embed"
	"log/slog"
	"net/http"
	"os"

	"lab3/internal/handler"
	"lab3/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed index.html
var webFS embed.FS

func main() {
	ctx := context.Background()
	dsn := os.Getenv("DB_DNS")

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	repo := repository.NewPostgresRepo(pool)
	if err := repo.Migrate(ctx); err != nil {
		slog.Error("migration failed", "err", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	h := handler.NewHandler(repo)
	h.RegisterRoutes(mux)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			data, err := webFS.ReadFile("index.html")
			if err != nil {
				http.Error(w, "index.html not found", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(data)
		}
	})

	addr := ":8080"
	slog.Info("Редактор продукционных правил запущен", "url", "http://localhost"+addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("server error", "err", err)
		os.Exit(1)
	}
}
