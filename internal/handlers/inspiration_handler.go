package handlers

import (
	"fmt"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"pix2prompt-backend/internal/middleware"
	"pix2prompt-backend/internal/models"
	"pix2prompt-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InspirationHandler struct {
	db        *gorm.DB
	adminKey  string
	uploadDir string
}

func NewInspirationHandler(db *gorm.DB, adminKey, uploadDir string) *InspirationHandler {
	return &InspirationHandler{
		db:        db,
		adminKey:  adminKey,
		uploadDir: uploadDir,
	}
}

type imageInput struct {
	FilePath  string `json:"file_path"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	FileSize  int64  `json:"file_size"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	SortOrder int    `json:"sort_order"`
	IsCover   bool   `json:"is_cover"`
}

type promptInput struct {
	Title      string `json:"title"`
	PromptText string `json:"prompt_text"`
	TargetTool string `json:"target_tool"`
	IsPrimary  bool   `json:"is_primary"`
	SortOrder  int    `json:"sort_order"`
}

type inspirationPayload struct {
	CategoryID  uint          `json:"category_id"`
	Title       string        `json:"title"`
	Slug        string        `json:"slug"`
	Description string        `json:"description"`
	SourceURL   string        `json:"source_url"`
	Status      string        `json:"status"`
	Tags        []string      `json:"tags"`
	Images      []imageInput  `json:"images"`
	Prompts     []promptInput `json:"prompts"`
}

func (h *InspirationHandler) List(c *gin.Context) {
	isAdmin := middleware.IsValidAdminRequest(c, h.adminKey)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit < 1 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	query := h.db.Model(&models.Inspiration{})

	statusParam := strings.ToLower(strings.TrimSpace(c.DefaultQuery("status", "published")))
	if isAdmin {
		switch statusParam {
		case "draft":
			query = query.Where("inspirations.status = ?", "draft")
		case "all":
			// Admin requested all statuses
		default:
			query = query.Where("inspirations.status = ?", "published")
		}
	} else {
		query = query.Where("inspirations.status = ?", "published")
	}

	if catSlug := strings.TrimSpace(c.Query("category")); catSlug != "" {
		query = query.Joins("JOIN categories ON categories.id = inspirations.category_id").
			Where("categories.slug = ?", catSlug)
		if !isAdmin {
			query = query.Where("categories.is_active = ?", true)
		}
	} else if !isAdmin {
		query = query.Joins("JOIN categories ON categories.id = inspirations.category_id").
			Where("categories.is_active = ?", true)
	}

	if q := strings.TrimSpace(c.Query("q")); q != "" {
		like := "%" + q + "%"
		query = query.Where("(inspirations.title LIKE ? OR inspirations.description LIKE ?)", like, like)
	}

	if slugsRaw := strings.TrimSpace(c.Query("slugs")); slugsRaw != "" {
		slugList := parseCSVSlugs(slugsRaw)
		if len(slugList) == 0 {
			utils.RespondList(c, http.StatusOK, []models.Inspiration{}, gin.H{
				"page":        page,
				"limit":       limit,
				"total":       0,
				"total_pages": 0,
			})
			return
		}
		query = query.Where("inspirations.slug IN ?", slugList)
	}

	if tagRaw := strings.TrimSpace(c.Query("tag")); tagRaw != "" {
		tagSlugs := parseCSVSlugs(tagRaw)
		if len(tagSlugs) > 0 {
			subQuery := h.db.Table("inspiration_tags").
				Select("inspiration_tags.inspiration_id").
				Joins("JOIN tags ON tags.id = inspiration_tags.tag_id").
				Where("tags.slug IN ?", tagSlugs).
				Group("inspiration_tags.inspiration_id").
				Having("COUNT(DISTINCT tags.slug) = ?", len(tagSlugs))
			query = query.Where("inspirations.id IN (?)", subQuery)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Failed to count inspirations.")
		return
	}

	var inspirations []models.Inspiration
	offset := (page - 1) * limit
	err := query.
		Preload("Category").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("is_cover DESC, sort_order ASC, id ASC")
		}).
		Preload("Prompts", func(db *gorm.DB) *gorm.DB {
			return db.Order("is_primary DESC, sort_order ASC, id ASC")
		}).
		Preload("Tags", func(db *gorm.DB) *gorm.DB {
			return db.Order("name ASC")
		}).
		Order("inspirations.created_at DESC, inspirations.id DESC").
		Limit(limit).
		Offset(offset).
		Find(&inspirations).Error
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Failed to fetch inspirations.")
		return
	}

	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}

	utils.RespondList(c, http.StatusOK, inspirations, gin.H{
		"page":        page,
		"limit":       limit,
		"total":       total,
		"total_pages": totalPages,
	})
}

func (h *InspirationHandler) GetBySlug(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	isAdmin := middleware.IsValidAdminRequest(c, h.adminKey)

	var inspiration models.Inspiration
	query := h.db.
		Preload("Category").
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Order("is_cover DESC, sort_order ASC, id ASC")
		}).
		Preload("Prompts", func(db *gorm.DB) *gorm.DB {
			return db.Order("is_primary DESC, sort_order ASC, id ASC")
		}).
		Preload("Tags", func(db *gorm.DB) *gorm.DB {
			return db.Order("name ASC")
		}).
		Where("slug = ?", slug)

	if !isAdmin {
		query = query.Where("status = ?", "published")
	}

	if err := query.First(&inspiration).Error; err != nil {
		utils.RespondError(c, http.StatusNotFound, "INSPIRATION_NOT_FOUND", "Inspiration reference was not found.")
		return
	}

	if !isAdmin && !inspiration.Category.IsActive {
		utils.RespondError(c, http.StatusNotFound, "INSPIRATION_NOT_FOUND", "Inspiration belongs to an inactive category.")
		return
	}

	utils.RespondData(c, http.StatusOK, inspiration)
}

func (h *InspirationHandler) Create(c *gin.Context) {
	var req inspirationPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Invalid inspiration JSON payload.")
		return
	}

	validated, code, msg := h.validatePayload(req, 0)
	if code != "" {
		status := http.StatusBadRequest
		if code == "DUPLICATE_SLUG" {
			status = http.StatusConflict
		}
		utils.RespondError(c, status, code, msg)
		return
	}

	var created models.Inspiration
	err := h.db.Transaction(func(tx *gorm.DB) error {
		tags, err := resolveTags(tx, validated.Tags)
		if err != nil {
			return err
		}

		ins := models.Inspiration{
			CategoryID:  validated.CategoryID,
			Title:       validated.Title,
			Slug:        validated.Slug,
			Description: validated.Description,
			SourceURL:   validated.SourceURL,
			Status:      validated.Status,
			Images:      buildImageModels(validated.Images),
			Prompts:     buildPromptModels(validated.Prompts),
			Tags:        tags,
		}
		if err := tx.Create(&ins).Error; err != nil {
			return err
		}
		created = ins
		return nil
	})
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Failed to create inspiration.")
		return
	}

	_ = h.db.
		Preload("Category").
		Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("is_cover DESC, sort_order ASC, id ASC") }).
		Preload("Prompts", func(db *gorm.DB) *gorm.DB { return db.Order("is_primary DESC, sort_order ASC, id ASC") }).
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("name ASC") }).
		First(&created, created.ID).Error

	utils.RespondData(c, http.StatusCreated, created)
}

func (h *InspirationHandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	var existing models.Inspiration
	if err := h.db.Preload("Images").Preload("Prompts").Preload("Tags").First(&existing, idParam).Error; err != nil {
		utils.RespondError(c, http.StatusNotFound, "INSPIRATION_NOT_FOUND", "Inspiration not found.")
		return
	}

	var req inspirationPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Invalid inspiration JSON payload.")
		return
	}
	if strings.TrimSpace(req.Slug) == "" {
		req.Slug = existing.Slug
	}

	validated, code, msg := h.validatePayload(req, existing.ID)
	if code != "" {
		status := http.StatusBadRequest
		if code == "DUPLICATE_SLUG" {
			status = http.StatusConflict
		}
		utils.RespondError(c, status, code, msg)
		return
	}

	newPaths := make(map[string]bool, len(validated.Images))
	for _, img := range validated.Images {
		newPaths[img.FilePath] = true
	}
	var removedPaths []string
	for _, oldImg := range existing.Images {
		if !newPaths[oldImg.FilePath] {
			removedPaths = append(removedPaths, oldImg.FilePath)
		}
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		tags, err := resolveTags(tx, validated.Tags)
		if err != nil {
			return err
		}

		existing.CategoryID = validated.CategoryID
		existing.Title = validated.Title
		existing.Slug = validated.Slug
		existing.Description = validated.Description
		existing.SourceURL = validated.SourceURL
		existing.Status = validated.Status

		if err := tx.Save(&existing).Error; err != nil {
			return err
		}

		if err := tx.Model(&existing).Association("Tags").Replace(tags); err != nil {
			return err
		}

		if err := tx.Where("inspiration_id = ?", existing.ID).Delete(&models.InspirationImage{}).Error; err != nil {
			return err
		}
		imgs := buildImageModels(validated.Images)
		for i := range imgs {
			imgs[i].InspirationID = existing.ID
		}
		if len(imgs) > 0 {
			if err := tx.Create(&imgs).Error; err != nil {
				return err
			}
		}

		if err := tx.Where("inspiration_id = ?", existing.ID).Delete(&models.Prompt{}).Error; err != nil {
			return err
		}
		prompts := buildPromptModels(validated.Prompts)
		for i := range prompts {
			prompts[i].InspirationID = existing.ID
		}
		if len(prompts) > 0 {
			if err := tx.Create(&prompts).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Failed to update inspiration.")
		return
	}

	h.removeUnreferencedDiskFiles(removedPaths)

	var updated models.Inspiration
	_ = h.db.
		Preload("Category").
		Preload("Images", func(db *gorm.DB) *gorm.DB { return db.Order("is_cover DESC, sort_order ASC, id ASC") }).
		Preload("Prompts", func(db *gorm.DB) *gorm.DB { return db.Order("is_primary DESC, sort_order ASC, id ASC") }).
		Preload("Tags", func(db *gorm.DB) *gorm.DB { return db.Order("name ASC") }).
		First(&updated, existing.ID).Error

	utils.RespondData(c, http.StatusOK, updated)
}

func (h *InspirationHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	var existing models.Inspiration
	if err := h.db.Preload("Images").First(&existing, idParam).Error; err != nil {
		utils.RespondError(c, http.StatusNotFound, "INSPIRATION_NOT_FOUND", "Inspiration not found.")
		return
	}

	filePaths := make([]string, 0, len(existing.Images))
	for _, img := range existing.Images {
		filePaths = append(filePaths, img.FilePath)
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&existing).Association("Tags").Clear(); err != nil {
			return err
		}
		if err := tx.Where("inspiration_id = ?", existing.ID).Delete(&models.InspirationImage{}).Error; err != nil {
			return err
		}
		if err := tx.Where("inspiration_id = ?", existing.ID).Delete(&models.Prompt{}).Error; err != nil {
			return err
		}
		return tx.Delete(&existing).Error
	})
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "DB_ERROR", "Failed to delete inspiration.")
		return
	}

	h.removeUnreferencedDiskFiles(filePaths)

	utils.RespondData(c, http.StatusOK, gin.H{"deleted_id": existing.ID})
}

func (h *InspirationHandler) validatePayload(req inspirationPayload, excludeID uint) (inspirationPayload, string, string) {
	title := strings.TrimSpace(req.Title)
	titleLen := utf8.RuneCountInString(title)
	if titleLen < 3 || titleLen > 150 {
		return req, "VALIDATION_ERROR", "Title must be between 3 and 150 characters."
	}
	req.Title = title

	var cat models.Category
	if err := h.db.First(&cat, req.CategoryID).Error; err != nil {
		return req, "VALIDATION_ERROR", "Select a valid active category."
	}
	if !cat.IsActive {
		return req, "INACTIVE_CATEGORY", "Inspirations must belong to an active category."
	}

	slug := utils.Slugify(req.Slug)
	if slug == "" {
		baseSlug := utils.Slugify(title)
		slug = h.generateUniqueSlug(baseSlug, excludeID)
	} else {
		var dupCount int64
		dupQuery := h.db.Model(&models.Inspiration{}).Where("slug = ?", slug)
		if excludeID > 0 {
			dupQuery = dupQuery.Where("id <> ?", excludeID)
		}
		dupQuery.Count(&dupCount)
		if dupCount > 0 {
			return req, "DUPLICATE_SLUG", "Another inspiration already uses this slug."
		}
	}
	if slug == "" {
		return req, "VALIDATION_ERROR", "Unable to derive a URL-safe slug from the title."
	}
	req.Slug = slug

	req.Description = strings.TrimSpace(req.Description)

	srcURL := strings.TrimSpace(req.SourceURL)
	if srcURL != "" {
		parsed, err := url.ParseRequestURI(srcURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return req, "INVALID_SOURCE_URL", "Source URL must be a valid http:// or https:// address."
		}
	}
	req.SourceURL = srcURL

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = "published"
	}
	if status != "draft" && status != "published" {
		return req, "VALIDATION_ERROR", "Status must be either 'draft' or 'published'."
	}
	req.Status = status

	var cleanImages []imageInput
	for i, img := range req.Images {
		fp := strings.TrimSpace(img.FilePath)
		if fp == "" {
			continue
		}
		img.FilePath = fp
		if img.Width <= 0 {
			img.Width = 1280
		}
		if img.Height <= 0 {
			img.Height = 800
		}
		if strings.TrimSpace(img.MimeType) == "" {
			img.MimeType = "image/png"
		}
		if strings.TrimSpace(img.FileName) == "" {
			img.FileName = filepath.Base(fp)
		}
		img.SortOrder = i
		cleanImages = append(cleanImages, img)
	}
	if len(cleanImages) > 0 {
		hasCover := false
		for _, img := range cleanImages {
			if img.IsCover {
				hasCover = true
				break
			}
		}
		if !hasCover {
			cleanImages[0].IsCover = true
		}
	}
	req.Images = cleanImages

	if status == "published" && len(req.Images) == 0 {
		return req, "IMAGE_REQUIRED", "At least one screenshot must be uploaded before publishing an inspiration."
	}

	seenTagSlugs := make(map[string]bool)
	var cleanTags []string
	for _, rawTag := range req.Tags {
		tName := strings.TrimSpace(rawTag)
		tSlug := utils.Slugify(tName)
		if tSlug == "" || seenTagSlugs[tSlug] {
			continue
		}
		seenTagSlugs[tSlug] = true
		cleanTags = append(cleanTags, tName)
	}
	if len(cleanTags) > 10 {
		return req, "TOO_MANY_TAGS", "An inspiration can have at most 10 tags."
	}
	req.Tags = cleanTags

	primaryCount := 0
	var cleanPrompts []promptInput
	for i, p := range req.Prompts {
		if strings.TrimSpace(p.PromptText) == "" {
			continue
		}
		titleVal := strings.TrimSpace(p.Title)
		if titleVal == "" {
			titleVal = fmt.Sprintf("Prompt %d", len(cleanPrompts)+1)
		}
		if p.IsPrimary {
			primaryCount++
		}
		cleanPrompts = append(cleanPrompts, promptInput{
			Title:      titleVal,
			PromptText: p.PromptText, // Preserved verbatim per BR-PRM-03
			TargetTool: strings.TrimSpace(p.TargetTool),
			IsPrimary:  p.IsPrimary,
			SortOrder:  i,
		})
	}
	if primaryCount > 1 {
		return req, "MULTIPLE_PRIMARY_PROMPTS", "At most one prompt may be marked as primary."
	}
	if len(cleanPrompts) > 0 && primaryCount == 0 {
		cleanPrompts[0].IsPrimary = true
	}
	if status == "published" && len(cleanPrompts) == 0 {
		return req, "PROMPT_REQUIRED", "Attach at least one prompt before publishing an inspiration."
	}
	req.Prompts = cleanPrompts

	return req, "", ""
}

func (h *InspirationHandler) generateUniqueSlug(base string, excludeID uint) string {
	if base == "" {
		return ""
	}
	candidate := base
	for suffix := 2; suffix < 200; suffix++ {
		var count int64
		q := h.db.Model(&models.Inspiration{}).Where("slug = ?", candidate)
		if excludeID > 0 {
			q = q.Where("id <> ?", excludeID)
		}
		q.Count(&count)
		if count == 0 {
			return candidate
		}
		candidate = fmt.Sprintf("%s-%d", base, suffix)
	}
	return fmt.Sprintf("%s-%d", base, excludeID)
}

func (h *InspirationHandler) removeUnreferencedDiskFiles(filePaths []string) {
	for _, fp := range filePaths {
		if !strings.HasPrefix(fp, "/uploads/") {
			continue
		}
		var stillUsed int64
		h.db.Model(&models.InspirationImage{}).Where("file_path = ?", fp).Count(&stillUsed)
		if stillUsed > 0 {
			continue
		}
		baseName := filepath.Base(fp)
		if baseName == "." || baseName == "/" || baseName == "" {
			continue
		}
		_ = os.Remove(filepath.Join(h.uploadDir, baseName))
	}
}

func resolveTags(tx *gorm.DB, tagNames []string) ([]models.Tag, error) {
	tags := make([]models.Tag, 0, len(tagNames))
	for _, name := range tagNames {
		slug := utils.Slugify(name)
		if slug == "" {
			continue
		}
		var tag models.Tag
		err := tx.Where("slug = ?", slug).First(&tag).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				tag = models.Tag{
					Name: strings.TrimSpace(name),
					Slug: slug,
				}
				if createErr := tx.Create(&tag).Error; createErr != nil {
					return nil, createErr
				}
			} else {
				return nil, err
			}
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

func buildImageModels(inputs []imageInput) []models.InspirationImage {
	res := make([]models.InspirationImage, 0, len(inputs))
	for _, in := range inputs {
		res = append(res, models.InspirationImage{
			FilePath:  in.FilePath,
			FileName:  in.FileName,
			MimeType:  in.MimeType,
			FileSize:  in.FileSize,
			Width:     in.Width,
			Height:    in.Height,
			SortOrder: in.SortOrder,
			IsCover:   in.IsCover,
		})
	}
	return res
}

func buildPromptModels(inputs []promptInput) []models.Prompt {
	res := make([]models.Prompt, 0, len(inputs))
	for _, in := range inputs {
		res = append(res, models.Prompt{
			Title:      in.Title,
			PromptText: in.PromptText,
			TargetTool: in.TargetTool,
			IsPrimary:  in.IsPrimary,
			SortOrder:  in.SortOrder,
		})
	}
	return res
}

func parseCSVSlugs(raw string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, part := range strings.Split(raw, ",") {
		s := utils.Slugify(part)
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
