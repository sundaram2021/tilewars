package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sundaram2021/tilewars/game/postgres"
	"github.com/sundaram2021/tilewars/game/server"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("Invalid DATABASE_URL")
	}
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal("Cannot open connection pool")
	}
	defer pool.Close()
	s := server.Server{Store: postgres.Store{DB: pool}}
	if err = s.Store.Init(ctx); err != nil {
		log.Fatal("Cannot initialize board")
	}
	httpServer := http.Server{Addr: ":" + port, Handler: s.Handler(os.Getenv("RENDER") == "true"), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, WriteTimeout: 15 * time.Second}
	log.Println("Listening on", port)
	log.Fatal(httpServer.ListenAndServe())
}
