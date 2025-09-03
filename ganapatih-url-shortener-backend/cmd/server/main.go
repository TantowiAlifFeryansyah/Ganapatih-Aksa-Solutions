package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	fibercors "github.com/gofiber/fiber/v2/middleware/cors"
	"gorm.io/gorm"

	"ganapatih-url-shortener-backend/internal/config"
	"ganapatih-url-shortener-backend/internal/database"
	httpHandler "ganapatih-url-shortener-backend/internal/handler/http"
	"ganapatih-url-shortener-backend/internal/repository"
	"ganapatih-url-shortener-backend/internal/router"
	"ganapatih-url-shortener-backend/internal/service"
)

func main() {
	cfg := config.Load()
	var db *gorm.DB = database.Open(cfg.DatabaseURL)

	repo := repository.NewURLRepository(db)
	svc := service.NewURLService(repo, cfg.BaseURL, cfg.IPHashSalt)
	h := httpHandler.NewHandler(svc)

	app := fiber.New()

	// 🔑 ENABLE CORS
	app.Use(fibercors.New(fibercors.Config{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowMethods:     "GET,POST,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
	}))

	router.New(app, h)

	log.Printf("listening on :%s", cfg.AppPort)
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
