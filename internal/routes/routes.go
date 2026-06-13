package routes

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"user-api/internal/handler"
	"user-api/internal/middleware"
)

func Register(app *fiber.App, userHandler *handler.UserHandler, logger *zap.Logger) {
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(logger))

	app.Post("/users", userHandler.CreateUser)
	app.Get("/users/:id", userHandler.GetUser)
	app.Put("/users/:id", userHandler.UpdateUser)
	app.Delete("/users/:id", userHandler.DeleteUser)
	app.Get("/users", userHandler.ListUsers)
}
