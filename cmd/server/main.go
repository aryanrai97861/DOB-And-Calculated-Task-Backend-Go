package main

import (
	"context"
	"fmt"
	"go-backend/internal/handler"
	"go-backend/internal/logger"
	"go-backend/internal/repository"
	"go-backend/internal/routes"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

func main() {
	// 1. Initialize Logger
	logger.InitLogger()
	defer logger.Log.Sync()

	// 2. Database Connection
	// TODO: Load from config
	dbURL := "postgres://user:password@localhost:5432/userdb?sslmode=disable"
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)
	logger.Log.Info("Connected to Database")

	// 3. Initialize Repository & Handler
	queries := repository.New(conn)
	userHandler := handler.NewUserHandler(queries)

	// 4. Initialize Fiber App
	app := fiber.New()

	// 5. Setup Routes
	routes.SetupRoutes(app, userHandler)

	// 6. Start Server
	logger.Log.Info("Starting server on :3000")
	if err := app.Listen(":3000"); err != nil {
		logger.Log.Fatal("Server failed to start", zap.Error(err))
	}
}
