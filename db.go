package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func mustConnect() *sql.DB {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://taskuser:taskpass@localhost:5433/tasks?sslmode=disable"
	}

	db, err := sql.Open("postgres", url)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("ping: %v", err)
	}
	log.Println("connected to postgres")
	return db
}
