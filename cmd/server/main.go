package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"lab3/internal/handler"
	"lab3/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed index.html
var embeddedWeb embed.FS

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dsn := os.Getenv("DB_DNS")
	if dsn == "" {
		log.Fatal("env базы данныз не указана")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("ошибка создания пула подключений: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("не удалось подключиться к PostgreSQL: %v", err)
	}

	repo := repository.NewPostgresRepo(pool)
	if err := repo.Migrate(context.Background()); err != nil {
		log.Fatalf("ошибка миграции БД: %v", err)
	}

	webSub, err := fs.Sub(embeddedWeb, ".")
	if err != nil {
		log.Fatalf("ошибка доступа к embedded FS: %v", err)
	}

	h := handler.New(repo, webSub)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("сервер запущен на http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("ошибка HTTP-сервера: %v", err)
	}
}
