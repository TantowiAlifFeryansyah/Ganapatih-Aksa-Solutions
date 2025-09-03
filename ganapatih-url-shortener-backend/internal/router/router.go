package router

import (
	"github.com/gofiber/fiber/v2"
	fibermwlogger "github.com/gofiber/fiber/v2/middleware/logger"
	fibermwrecover "github.com/gofiber/fiber/v2/middleware/recover"

	httpHandler "ganapatih-url-shortener-backend/internal/handler/http"
)

func New(app *fiber.App, h *httpHandler.Handler) {
	app.Use(fibermwrecover.New())
	app.Use(fibermwlogger.New())

	app.Get("/healthz", func(c *fiber.Ctx) error { return c.SendString("ok") })

	api := app.Group("/api/v1")
	api.Post("/shorten", h.Shorten)
	api.Get("/stats/:token", h.Stats)

	// Catch-all for redirect should be last
	app.Get("/:token", h.Redirect)
}
