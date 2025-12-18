package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"user/config"
	"user/db/sqlc"
	"user/internal/handler"
	"user/internal/routes"
)

func main() {
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}

	queries := sqlc.New(db)
	app := fiber.New()

	h := handler.NewUserHandler(queries)
	routes.Setup(app, h)

	log.Println("✅ Connected to MySQL")
	log.Fatal(app.Listen(":3000"))
}
