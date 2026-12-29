package handlers

import (
	"net/http"

	"pix2prompt-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct{}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{}
}

func (h *AdminHandler) Verify(c *gin.Context) {
	utils.RespondData(c, http.StatusOK, gin.H{
		"authenticated": true,
	})
}
