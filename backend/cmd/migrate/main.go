package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/jartiststore/backend/internal/config"
	"github.com/pressly/goose/v3"
)

func main() {
	flag.Parse()

	cfg := config.Load()

	dbURL := cfg.DatabaseURL
	if envURL := os.Getenv("DATABASE_URL"); envURL != "" {
		dbURL = envURL
	}

	migrationsDir := "migrations"

	args := flag.Args()
	if len(args) == 0 {
		args = []string{"up"}
	}

	switch args[0] {
	case "up":
		if err := goose.Run("up", nil, dbURL, migrationsDir); err != nil {
			log.Fatalf("Migration up failed: %v", err)
		}
		fmt.Println("Migrations applied successfully")

	case "down":
		if err := goose.Run("down", nil, dbURL, migrationsDir); err != nil {
			log.Fatalf("Migration down failed: %v", err)
		}
		fmt.Println("Migration rolled back successfully")

	case "status":
		if err := goose.Run("status", nil, dbURL, migrationsDir); err != nil {
			log.Fatalf("Migration status failed: %v", err)
		}

	case "create":
		if len(args) < 2 {
			log.Fatal("Migration name required. Usage: migrate create <name>")
		}
		if err := goose.Run("create", nil, dbURL, migrationsDir, args[1]); err != nil {
			log.Fatalf("Migration create failed: %v", err)
		}

	case "reset":
		if err := goose.Run("down", nil, dbURL, migrationsDir); err != nil {
			log.Fatalf("Migration down failed: %v", err)
		}
		if err := goose.Run("up", nil, dbURL, migrationsDir); err != nil {
			log.Fatalf("Migration up failed: %v", err)
		}
		fmt.Println("Database reset successfully")

	default:
		fmt.Printf("Unknown command: %s\n", args[0])
		fmt.Println("Available commands: up, down, status, create, reset")
		os.Exit(1)
	}
}
