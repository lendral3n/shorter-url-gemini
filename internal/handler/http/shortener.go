package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"shorter-url/internal/service"
)

type ShortenerHandler struct {
	service *service.ShortenerService
}

func NewShortenerHandler(s *service.ShortenerService) *ShortenerHandler {
	return &ShortenerHandler{service: s}
}

type ShortenRequest struct {
	URL      string    `json:"url" binding:"required"`
	Alias    string    `json:"alias,omitempty"`
	ExpireAt *time.Time `json:"expireAt,omitempty"`
}

func (h *ShortenerHandler) ShortenURL(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	url, err := h.service.CreateShortLink(req.URL, req.Alias, req.ExpireAt)
	if err != nil {
		if err == service.ErrInvalidURL {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else if err == service.ErrAliasExists {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create short link"})
		}
		return
	}

	c.JSON(http.StatusCreated, url)
}

func (h *ShortenerHandler) Redirect(c *gin.Context) {
	code := c.Param("code")
	target, err := h.service.GetTargetURL(code)
	if err != nil {
		if err == service.ErrLinkNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else if err == service.ErrLinkExpired {
			c.JSON(http.StatusGone, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to redirect"})
		}
		return
	}

	c.Redirect(http.StatusMovedPermanently, target)
}

func (h *ShortenerHandler) GetStats(c *gin.Context) {
	code := c.Param("code")
	stats, err := h.service.GetStats(code)
	if err != nil {
		if err == service.ErrLinkNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		}
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *ShortenerHandler) DeleteLink(c *gin.Context) {
	code := c.Param("code")
	err := h.service.DeleteLink(code)
	if err != nil {
		if err == service.ErrLinkNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete link"})
		}
		return
	}

	c.Status(http.StatusNoContent)
}
