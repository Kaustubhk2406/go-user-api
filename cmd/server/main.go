package main

import (
	"database/sql"
	"go-user-api/db/sqlc"
	"go-user-api/internal/handler"
	"go-user-api/internal/logger"
	"go-user-api/internal/service"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

func main() {
	// Initialize Logger
	logger.InitLogger()
	defer logger.Log.Sync()

	// Connect to Database
	connStr := "postgresql://localhost:5432/user_db?sslmode=disable"
	dbConn, err := sql.Open("postgres", connStr)
	if err != nil {
		logger.Log.Fatal("Could not connect to database")
	}

	// Initialize Layers
	queries := db.New(dbConn)
	userSvc := service.NewUserService(queries)
	userHandler := handler.NewUserHandler(userSvc)

	// Setup Fiber
	app := fiber.New()

	// Routes
	app.Post("/users", userHandler.CreateUser)
	app.Get("/users/:id", userHandler.GetUser)
	app.Get("/users", userHandler.ListUsers)
	app.Put("/users/:id", userHandler.UpdateUser)    // Add this
    app.Delete("/users/:id", userHandler.DeleteUser) // Add this

	logger.Log.Info("Server starting on port 3000...")
	app.Listen(":3000")
}
