package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"tax-review-api/src/config"
	"tax-review-api/src/database"
	"tax-review-api/src/router"
	"tax-review-api/src/seed"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	cfg := config.Load()

	if err := database.Initialize(&cfg.Database); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "seed":
			log.Println("Running seed data...")
			if err := seed.RunSeed(); err != nil {
				log.Fatalf("Failed to run seed: %v", err)
			}
			log.Println("Seed data completed successfully")
			return
		case "reset":
			log.Println("Resetting database...")
			if err := database.Reset(); err != nil {
				log.Fatalf("Failed to reset database: %v", err)
			}
			log.Println("Database reset completed successfully")
			return
		}
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	router.SetupRouter(e)

	go func() {
		if err := e.Start(fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Printf("Server started on %s:%s", cfg.Server.Host, cfg.Server.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	e.Close()
}