package handler

import (
	"net/http"

	interfaces "url-shortener/internal/interface"

	"github.com/gin-gonic/gin"
)

type URLHandler struct {
	service interfaces.URLService
}

type CreateURLRequest struct {
	URL string `json:"url"`
}

func NewURLHandler(s interfaces.URLService) *URLHandler {
	return &URLHandler{service: s}
}

func (h *URLHandler) CreateShortURL(c *gin.Context) {
	var req CreateURLRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if req.URL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url is required"})
		return
	}

	short, err := h.service.CreateShortURL(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"short_url": short,
	})
}

func (h *URLHandler) Redirect(c *gin.Context) {
	shortCode := c.Param("shortCode")
	original, err := h.service.GetOriginalURL(shortCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed"})
		return
	}
	if original.OriginalURL == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "url not found"})
		return
	}

	c.Redirect(http.StatusMovedPermanently, original.OriginalURL)
}

func (h *URLHandler) RegisterRoutes(router *gin.Engine) {
	router.POST("/shorten", h.CreateShortURL)
	router.GET("/:shortCode", h.Redirect)
}
