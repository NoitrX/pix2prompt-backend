package models

import "time"

type Category struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	Name             string    `gorm:"size:100;uniqueIndex;not null" json:"name"`
	Slug             string    `gorm:"size:120;uniqueIndex;not null" json:"slug"`
	Description      string    `gorm:"type:text" json:"description"`
	PortalGeometry   string    `gorm:"size:40;not null;default:'torus'" json:"portal_geometry"`
	CoordinateCode   string    `gorm:"size:24;not null;default:'SEC-01'" json:"coordinate_code"`
	OrbitIndex       int       `gorm:"not null;default:0" json:"orbit_index"`
	IsActive         bool      `gorm:"not null;default:true" json:"is_active"`
	InspirationCount int64     `gorm:"-" json:"inspiration_count"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Inspiration struct {
	ID          uint               `gorm:"primaryKey" json:"id"`
	CategoryID  uint               `gorm:"not null;index" json:"category_id"`
	Category    Category           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"category"`
	Title       string             `gorm:"size:150;not null" json:"title"`
	Slug        string             `gorm:"size:180;uniqueIndex;not null" json:"slug"`
	Description string             `gorm:"type:text" json:"description"`
	SourceURL   string             `gorm:"size:500" json:"source_url"`
	Status      string             `gorm:"size:20;not null;default:'draft';index" json:"status"`
	Images      []InspirationImage `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"images"`
	Prompts     []Prompt           `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"prompts"`
	Tags        []Tag              `gorm:"many2many:inspiration_tags;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"tags"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

type InspirationImage struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	InspirationID uint      `gorm:"not null;index" json:"inspiration_id"`
	FilePath      string    `gorm:"size:255;not null" json:"file_path"`
	FileName      string    `gorm:"size:255;not null" json:"file_name"`
	MimeType      string    `gorm:"size:64;not null" json:"mime_type"`
	FileSize      int64     `gorm:"not null;default:0" json:"file_size"`
	Width         int       `gorm:"not null;default:1280" json:"width"`
	Height        int       `gorm:"not null;default:800" json:"height"`
	SortOrder     int       `gorm:"not null;default:0" json:"sort_order"`
	IsCover       bool      `gorm:"not null;default:false" json:"is_cover"`
	CreatedAt     time.Time `json:"created_at"`
}

type Prompt struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	InspirationID uint      `gorm:"not null;index" json:"inspiration_id"`
	Title         string    `gorm:"size:120;not null" json:"title"`
	PromptText    string    `gorm:"type:longtext;not null" json:"prompt_text"`
	TargetTool    string    `gorm:"size:80" json:"target_tool"`
	IsPrimary     bool      `gorm:"not null;default:false" json:"is_primary"`
	SortOrder     int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Tag struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"size:60;not null" json:"name"`
	Slug       string    `gorm:"size:70;uniqueIndex;not null" json:"slug"`
	UsageCount int64     `gorm:"-" json:"usage_count"`
	CreatedAt  time.Time `json:"created_at"`
}
