package http

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"ganapatih-url-shortener-backend/internal/service"
	"ganapatih-url-shortener-backend/internal/util"
)

type Handler struct{ svc service.URLService }

func NewHandler(svc service.URLService) *Handler { return &Handler{svc: svc} }

// POST /api/v1/shorten
func (h *Handler) Shorten(c *fiber.Ctx) error {
	var req struct {
		URL string `json:"url"`
	}
	if err := c.BodyParser(&req); err != nil || util.IsEmpty(req.URL) {
		return c.Status(http.StatusBadRequest).JSON(util.Err("MISSING_URL", "URL is required"))
	}
	token, shortURL, err := h.svc.Shorten(c.Context(), req.URL)
	if err != nil {
		if errors.Is(err, util.ErrInvalidURL) {
			return c.Status(http.StatusUnprocessableEntity).JSON(util.Err("INVALID_URL", "URL format is invalid"))
		}
		return c.Status(http.StatusInternalServerError).JSON(util.Err("INTERNAL", err.Error()))
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"token": token, "shortUrl": shortURL})
}

// GET /:token
func (h *Handler) Redirect(c *fiber.Ctx) error {
	token := c.Params("token")
	longURL, err := h.svc.ResolveAndTrack(
		c.Context(), token,
		c.Get("User-Agent"), c.Get("Referer"), c.IP(),
	)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(http.StatusNotFound).JSON(util.Err("NOT_FOUND", "Unknown token"))
		}
		return c.Status(http.StatusInternalServerError).JSON(util.Err("INTERNAL", err.Error()))
	}
	return c.Redirect(longURL, http.StatusFound)
}

// GET /api/v1/stats/:token
func (h *Handler) Stats(c *fiber.Ctx) error {
	token := c.Params("token")
	resp, err := h.svc.Stats(c.Context(), token)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(http.StatusNotFound).JSON(util.Err("NOT_FOUND", "Unknown token"))
		}
		return c.Status(http.StatusInternalServerError).JSON(util.Err("INTERNAL", err.Error()))
	}
	return c.JSON(resp)
}
