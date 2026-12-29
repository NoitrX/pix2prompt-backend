package handlers

import (
	"net/http"

	"pix2prompt-backend/internal/middleware"
	"pix2prompt-backend/internal/models"
	"pix2prompt-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TagHandler struct {
	db       *gorm.DB
	adminKey string
}

func NewTagHandler(db *gorm.DB, adminKey string) *TagHandler {
	return &TagHandler{db: db, adminKey: adminKey}
}

func (h *TagHandler) List(c *gin.Context) {
	isAdmin := middleware.IsValidAdminRequest(c, h.adminKey) && c.Query("include_drafts") == "true"

	type tagRow struct {
		models.Tag
		UsageCount int64 `json:"usage_count"`
	}

	var rows []tagRow
	sql := `
		SELECT t.id, t.name, t.slug, t.created_at, COUNT(DISTINCT i.id) AS usage_count
		FROM tags t
		LEFT JOIN inspiration_tags it ON it.tag_id = t.id
		LEFT JOIN inspirations i ON i.id = it.inspiration_id
	`
	if !isAdmin {
		sql += ` WHERE i.status = 'published' `
	}
	sql += ` GROUP BY t.id, t.name, t.slug, t.created_at ORDER BY t.name ASC `

	if err := h.db.Raw(sql).Scan(&rows).Error; err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Failed to load tags.")
		return
	}

	tags := make([]models.Tag, 0, len(rows))
	for _, r := range rows {
		t := r.Tag
		t.UsageCount = r.UsageCount
		tags = append(tags, t)
	}

	utils.RespondData(c, http.StatusOK, tags)
}
