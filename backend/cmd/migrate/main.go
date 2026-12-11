package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"order-management/internal/config"
	"order-management/internal/database"
	"order-management/migrations"
)

func main() {
	action := "up"
	if len(os.Args) > 1 {
		action = os.Args[1]
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("close database: %v", err)
		}
	}()

	switch action {
	case "up":
		applied, err := database.MigrateUp(ctx, db, migrations.Files)
		if err != nil {
			log.Fatalf("migrate up: %v", err)
		}
		if len(applied) == 0 {
			fmt.Println("database is already up to date")
			return
		}
		for _, version := range applied {
			fmt.Printf("applied %s\n", version)
		}
	case "down":
		rolledBack, err := database.MigrateDown(ctx, db, migrations.Files)
		if err != nil {
			log.Fatalf("migrate down: %v", err)
		}
		if rolledBack == "" {
			fmt.Println("no applied migrations to roll back")
			return
		}
		fmt.Printf("rolled back %s\n", rolledBack)
	case "status":
		statuses, err := database.Status(ctx, db, migrations.Files)
		if err != nil {
			log.Fatalf("migration status: %v", err)
		}
		for _, item := range statuses {
			state := "pending"
			if item.Applied {
				state = "applied"
			}
			fmt.Printf("%-30s %s\n", item.Version, state)
		}
	default:
		log.Fatalf("unknown command %q (supported: up, down, status)", action)
	}
}
