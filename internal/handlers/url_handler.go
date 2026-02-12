package handlers

import (
	"net/http"
	"url-shortener/internal/services"

	"github.com/gofiber/fiber/v2"
)

type URLHandler struct {
	service services.URLService
}

func NewURLHandler(service services.URLService) *URLHandler {
	return &URLHandler{service: service}
}

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	OriginalURL string `json:"original_url"`
	ShortCode   string `json:"short_code"`
	ShortURL    string `json:"short_url"`
}

func (h *URLHandler) Shorten(c *fiber.Ctx) error {
	var req ShortenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.URL == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "URL is required"})
	}

	url, err := h.service.ShortenURL(req.URL)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to shorten URL"})
	}

	response := ShortenResponse{
		OriginalURL: url.OriginalURL,
		ShortCode:   url.ShortCode,
		ShortURL:    c.BaseURL() + "/" + url.ShortCode,
	}

	return c.Status(http.StatusCreated).JSON(response)
}

func (h *URLHandler) Redirect(c *fiber.Ctx) error {
	code := c.Params("code")

	originalURL, err := h.service.GetOriginalURL(code)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "URL not found"})
	}

	return c.Redirect(originalURL, http.StatusMovedPermanently)
}
