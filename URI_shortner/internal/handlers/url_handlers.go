package handlers

import (
	"net/http"

	"go-url-shortener/internal/config"
	"go-url-shortener/internal/services"
	"go-url-shortener/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type URLHandlers struct {
	cfg     config.Config
	service services.URLService
}

func NewURLHandlers(cfg config.Config, svc services.URLService) *URLHandlers {
	return &URLHandlers{cfg: cfg, service: svc}
}

type shortenRequest struct {
	OriginalURL string `json:"originalUrl" binding:"required"`
}

type shortenResponse struct {
	ID          uuid.UUID `json:"id"`
	OriginalURL string    `json:"originalUrl"`
	ShortCode  string    `json:"shortCode"`
	ClickCount uint64    `json:"clickCount"`
	ShortURL   string    `json:"shortUrl"`
}

type listResponse struct {
	URLs []shortenResponse `json:"urls"`
}

type errorStringBody struct {
	Error string `json:"error"`
}

func toShortenResponse(cfg config.Config, u any) shortenResponse {
	// not used
	return shortenResponse{}
}

func (h *URLHandlers) CreateShortURL(c *gin.Context) {
	var req shortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SetError(c, utils.ErrBadRequest)
		return
	}

	u, err := h.service.CreateShortURL(req.OriginalURL)
	if err != nil {
		utils.SetError(c, err)
		return
	}

	c.JSON(http.StatusCreated, shortenResponse{
		ID:           u.ID,
		OriginalURL: u.OriginalURL,
		ShortCode:   u.ShortCode,
		ClickCount:  u.ClickCount,
		ShortURL:    h.cfg.BaseURL + "/" + u.ShortCode,
	})
}

func (h *URLHandlers) Redirect(c *gin.Context) {
	code := c.Param("shortCode")
	if code == "" {
		utils.SetError(c, utils.ErrBadRequest)
		return
	}

	u, err := h.service.GetByShortCode(code)
	if err != nil {
		utils.SetError(c, err)
		return
	}

	_ = h.service.IncrementClickCount(u.ID)
	c.Redirect(http.StatusFound, u.OriginalURL)
}

func (h *URLHandlers) ListAll(c *gin.Context) {
	urls, err := h.service.ListAll()
	if err != nil {
		utils.SetError(c, err)
		return
	}

	resp := listResponse{URLs: make([]shortenResponse, 0, len(urls))}
	for _, u := range urls {
		resp.URLs = append(resp.URLs, shortenResponse{
			ID:           u.ID,
			OriginalURL: u.OriginalURL,
			ShortCode:   u.ShortCode,
			ClickCount:  u.ClickCount,
			ShortURL:    h.cfg.BaseURL + "/" + u.ShortCode,
		})
	}
	c.JSON(http.StatusOK, resp)
}

type updateRequest struct {
	OriginalURL string `json:"originalUrl"`
	ShortCode   string `json:"shortCode"`
}

type updateResponse = shortenResponse

func (h *URLHandlers) UpdateURL(c *gin.Context) {
	idStr := c.Param("id")
	id, err := utils.ParseUUID(idStr)
	if err != nil {
		utils.SetError(c, utils.ErrBadRequest)
		return
	}

	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SetError(c, utils.ErrBadRequest)
		return
	}

	u, err := h.service.UpdateURL(id, req.OriginalURL, req.ShortCode)
	if err != nil {
		utils.SetError(c, err)
		return
	}

	c.JSON(http.StatusOK, updateResponse{
		ID:           u.ID,
		OriginalURL: u.OriginalURL,
		ShortCode:   u.ShortCode,
		ClickCount:  u.ClickCount,
		ShortURL:    h.cfg.BaseURL + "/" + u.ShortCode,
	})
}

func (h *URLHandlers) DeleteURL(c *gin.Context) {
	idStr := c.Param("id")
	id, err := utils.ParseUUID(idStr)
	if err != nil {
		utils.SetError(c, utils.ErrBadRequest)
		return
	}

	if err := h.service.DeleteURL(id); err != nil {
		utils.SetError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

