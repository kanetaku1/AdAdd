package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// SponsorshipMenuMaster is a cross-year sponsorship menu template
// (spec/model.md#SponsorshipMenuMaster).
type SponsorshipMenuMaster struct {
	ID                 string          `gorm:"type:char(36);primaryKey" json:"id"`
	Name               string          `gorm:"size:255;not null" json:"name"`
	DefaultPrice       decimal.Decimal `json:"defaultPrice"`
	RequiresSubmission bool            `gorm:"not null;default:false" json:"requiresSubmission"`
	MaxQuantity        *int            `json:"maxQuantity"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
	DeletedAt          gorm.DeletedAt  `gorm:"index" json:"-"`
}

func (m *SponsorshipMenuMaster) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	return nil
}

// YearlyUser is the year-scoped snapshot of a UserMaster
// (spec/model.md#User — year-scoped).
// Table: yearly_users.
type YearlyUser struct {
	ID           string         `gorm:"type:char(36);primaryKey" json:"id"`
	YearID       string         `gorm:"type:char(36);not null;index" json:"yearId"`
	UserMasterID string         `gorm:"type:char(36);not null;index" json:"userMasterId"`
	Name         string         `gorm:"size:255;not null" json:"name"`
	Email        string         `gorm:"size:255;not null" json:"email"`
	SlackID      string         `gorm:"size:255" json:"slackId"`
	IsActive     bool           `gorm:"not null;default:true" json:"isActive"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (YearlyUser) TableName() string { return "yearly_users" }

func (u *YearlyUser) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}

// YearlyUserRole grants one Role to one YearlyUser within a Year.
type YearlyUserRole struct {
	ID           string    `gorm:"type:char(36);primaryKey" json:"id"`
	YearlyUserID string    `gorm:"type:char(36);not null;uniqueIndex:ux_yearly_user_role" json:"yearlyUserId"`
	RoleID       string    `gorm:"type:char(36);not null;uniqueIndex:ux_yearly_user_role" json:"roleId"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (r *YearlyUserRole) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	return nil
}

// YearlyUserResponse is the DTO for YearlyUser list/detail endpoints.
type YearlyUserResponse struct {
	YearlyUser
	Roles []string `json:"roles"`
}

// ProductionDepartment is a year-scoped choice list entry
// (spec/model.md#ProductionDepartment).
type ProductionDepartment struct {
	ID        string         `gorm:"type:char(36);primaryKey" json:"id"`
	YearID    string         `gorm:"type:char(36);not null;index" json:"yearId"`
	Name      string         `gorm:"size:255;not null" json:"name"`
	IsActive  bool           `gorm:"not null;default:true" json:"isActive"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (d *ProductionDepartment) BeforeCreate(tx *gorm.DB) error {
	if d.ID == "" {
		d.ID = uuid.NewString()
	}
	return nil
}

// AdDataChecklist is a year-scoped review checklist item
// (spec/model.md#AdDataChecklist).
type AdDataChecklist struct {
	ID          string         `gorm:"type:char(36);primaryKey" json:"id"`
	YearID      string         `gorm:"type:char(36);not null;index" json:"yearId"`
	Code        string         `gorm:"size:64;not null" json:"code"`
	Label       string         `gorm:"size:255;not null" json:"label"`
	Description string         `gorm:"type:text" json:"description"`
	IsActive    bool           `gorm:"not null;default:true" json:"isActive"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (c *AdDataChecklist) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	return nil
}

// AdData manages submission/review lifecycle for one SponsorshipContent
// (spec/model.md#AdData). Separated from the contract_menus table.
type AdData struct {
	ID             string         `gorm:"type:char(36);primaryKey" json:"id"`
	SponsorshipContentID string         `gorm:"type:char(36);not null;uniqueIndex" json:"sponsorshipContentId"`
	DriveFolderID  string         `gorm:"size:512" json:"driveFolderId"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (a *AdData) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}
