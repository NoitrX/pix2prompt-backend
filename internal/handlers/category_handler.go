package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"pix2prompt-backend/internal/middleware"
	"pix2prompt-backend/internal/models"
	"pix2prompt-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CategoryHandler struct {
	db       *gorm.DB
	adminKey string
}

func NewCategoryHandler(db *gorm.DB, adminKey string) *CategoryHandler {
	return &CategoryHandler{db: db, adminKey: adminKey}
}

type categoryPayload struct {
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	Description    string `json:"description"`
	PortalGeometry string `json:"portal_geometry"`
	CoordinateCode string `json:"coordinate_code"`
	OrbitIndex     *int   `json:"orbit_index"`
	IsActive       *bool  `json:"is_active"`
}

func (h *CategoryHandler) List(c *gin.Context) {
	isAdmin := middleware.IsValidAdminRequest(c, h.adminKey)
	includeInactive := isAdmin && c.Query("include_inactive") == "true"

	var categories []models.Category
	query := h.db.Model(&models.Category{}).Order("orbit_index ASC, id ASC")
	if !includeInactive {
		query = query.Where("is_active = ?", true)
	}
	if err := query.Find(&categories).Error; err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Unable to load categories.")
		return
	}

	type countRow struct {
		CategoryID uint
		Total      int64
	}
	var counts []countRow
	countQuery := h.db.Model(&models.Inspiration{}).Select("category_id, COUNT(*) as total")
	if !includeInactive {
		countQuery = countQuery.Where("status = ?", "published")
	}
	_ = countQuery.Group("category_id").Scan(&counts).Error

	countMap := make(map[uint]int64, len(counts))
	for _, row := range counts {
		countMap[row.CategoryID] = row.Total
	}
	for i := range categories {
		categories[i].InspirationCount = countMap[categories[i].ID]
	}

	utils.RespondData(c, http.StatusOK, categories)
}

func (h *CategoryHandler) GetBySlug(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	isAdmin := middleware.IsValidAdminRequest(c, h.adminKey)

	var category models.Category
	query := h.db.Where("slug = ?", slug)
	if !isAdmin {
		query = query.Where("is_active = ?", true)
	}
	if err := query.First(&category).Error; err != nil {
		utils.RespondError(c, http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category portal was not found.")
		return
	}

	countQuery := h.db.Model(&models.Inspiration{}).Where("category_id = ?", category.ID)
	if !isAdmin {
		countQuery = countQuery.Where("status = ?", "published")
	}
	_ = countQuery.Count(&category.InspirationCount).Error

	utils.RespondData(c, http.StatusOK, category)
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var req categoryPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Invalid category JSON payload.")
		return
	}

	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 100 {
		utils.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Category name must be between 2 and 100 characters.")
		return
	}

	slug := utils.Slugify(req.Slug)
	if slug == "" {
		slug = utils.Slugify(name)
	}
	if slug == "" {
		utils.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Category slug must contain alphanumeric characters.")
		return
	}

	var duplicateCount int64
	h.db.Model(&models.Category{}).
		Where("LOWER(name) = ? OR slug = ?", strings.ToLower(name), slug).
		Count(&duplicateCount)
	if duplicateCount > 0 {
		utils.RespondError(c, http.StatusConflict, "DUPLICATE_CATEGORY", "A category with this name or slug already exists.")
		return
	}

	var totalCount int64
	h.db.Model(&models.Category{}).Count(&totalCount)

	orbitIdx := int(totalCount)
	if req.OrbitIndex != nil {
		orbitIdx = *req.OrbitIndex
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	geometry := strings.TrimSpace(req.PortalGeometry)
	if geometry == "" {
		geometry = "torus"
	}
	coord := strings.TrimSpace(req.CoordinateCode)
	if coord == "" {
		coord = fmt.Sprintf("ORB-%02d", totalCount+1)
	}

	category := models.Category{
		Name:           name,
		Slug:           slug,
		Description:    strings.TrimSpace(req.Description),
		PortalGeometry: geometry,
		CoordinateCode: coord,
		OrbitIndex:     orbitIdx,
		IsActive:       isActive,
	}

	if err := h.db.Create(&category).Error; err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Failed to save category.")
		return
	}

	utils.RespondData(c, http.StatusCreated, category)
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var category models.Category
	if err := h.db.First(&category, id).Error; err != nil {
		utils.RespondError(c, http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found.")
		return
	}

	var req categoryPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Invalid category JSON payload.")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = category.Name
	}
	if len(name) < 2 || len(name) > 100 {
		utils.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Category name must be between 2 and 100 characters.")
		return
	}

	slug := category.Slug
	if strings.TrimSpace(req.Slug) != "" {
		slug = utils.Slugify(req.Slug)
	}
	if slug == "" {
		utils.RespondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "Category slug cannot be empty.")
		return
	}

	var duplicateCount int64
	h.db.Model(&models.Category{}).
		Where("id <> ? AND (LOWER(name) = ? OR slug = ?)", category.ID, strings.ToLower(name), slug).
		Count(&duplicateCount)
	if duplicateCount > 0 {
		utils.RespondError(c, http.StatusConflict, "DUPLICATE_CATEGORY", "Another category already uses this name or slug.")
		return
	}

	category.Name = name
	category.Slug = slug
	category.Description = strings.TrimSpace(req.Description)
	if strings.TrimSpace(req.PortalGeometry) != "" {
		category.PortalGeometry = strings.TrimSpace(req.PortalGeometry)
	}
	if strings.TrimSpace(req.CoordinateCode) != "" {
		category.CoordinateCode = strings.TrimSpace(req.CoordinateCode)
	}
	if req.OrbitIndex != nil {
		category.OrbitIndex = *req.OrbitIndex
	}
	if req.IsActive != nil {
		category.IsActive = *req.IsActive
	}

	if err := h.db.Save(&category).Error; err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Failed to update category.")
		return
	}

	utils.RespondData(c, http.StatusOK, category)
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	var category models.Category
	if err := h.db.First(&category, id).Error; err != nil {
		utils.RespondError(c, http.StatusNotFound, "CATEGORY_NOT_FOUND", "Category not found.")
		return
	}

	var assignedCount int64
	h.db.Model(&models.Inspiration{}).Where("category_id = ?", category.ID).Count(&assignedCount)
	if assignedCount > 0 {
		utils.RespondError(
			c,
			http.StatusConflict,
			"CATEGORY_HAS_INSPIRATIONS",
			fmt.Sprintf("Cannot delete category '%s' while %d inspiration(s) are assigned to it.", category.Name, assignedCount),
		)
		return
	}

	if err := h.db.Delete(&category).Error; err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Failed to delete category.")
		return
	}

	utils.RespondData(c, http.StatusOK, gin.H{"deleted_id": category.ID})
}
