package main

import (
	"fmt"

	"github.com/addcx1developer/ticket-booking-go-react/config"
	"github.com/addcx1developer/ticket-booking-go-react/db"
	"github.com/addcx1developer/ticket-booking-go-react/handlers"
	"github.com/addcx1developer/ticket-booking-go-react/repositories"
	"github.com/gofiber/fiber/v2"
)

func main() {
	envConfig := config.NewEnvConfig()
	db := db.Init(envConfig, db.DBMigrator)

	app := fiber.New(fiber.Config{
		AppName:      "Ticket Booking Go React API",
		ServerHeader: "Fiber",
	})

	// Repositories
	eventRepository := repositories.NewEventRepository(db)

	// Routing
	server := app.Group("/api")

	// Handlers
	handlers.NewEventHandler(server.Group("/event"), eventRepository)

	app.Listen(fmt.Sprintf(":%s", envConfig.ServerPort))

}
