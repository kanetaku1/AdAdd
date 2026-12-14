package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"gorm.io/gorm"
)

type SponsorshipContentRepository struct{}

func NewSponsorshipContentRepository() *SponsorshipContentRepository { return &SponsorshipContentRepository{} }

func (r *SponsorshipContentRepository) ListByContract(contractId string) ([]model.SponsorshipContent, error) {
	var list []model.SponsorshipContent
	if err := preloadSponsorshipContentWorkflow(db.DB).Where("confirmed_sponsorship_id = ?", contractId).Find(&list).Error; err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return list, nil
	}
	active, err := contractActiveYear(db.DB, contractId)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].ActiveYear = active
		list[i].PrepareFileSummary()
	}
	return list, nil
}

func (r *SponsorshipContentRepository) ListAcrossYear(yearID string, filters map[string]interface{}) ([]model.SponsorshipContentResponse, error) {
	var list []model.SponsorshipContentResponse
	// .Table() bypasses GORM's automatic soft-delete scoping (it only applies
	// to the model passed via .Model()), and that scoping never covers joined
	// tables anyway — so every joined table's deleted_at is checked explicitly.
	// A row whose Sponsorship Menu (or any other joined parent) has been
	// deleted is excluded rather than surfaced with a stale/missing name.
	query := preloadSponsorshipContentWorkflow(db.DB.Table("sponsorship_contents")).
		Select("sponsorship_contents.*, company_masters.company_name, companies.id as company_id, company_assignments.user_id as assigned_member_id, users.name as assigned_member_name, sponsorship_menus.name as sponsorship_menu_name").
		Joins("JOIN confirmed_sponsorships ON confirmed_sponsorships.id = sponsorship_contents.confirmed_sponsorship_id AND confirmed_sponsorships.deleted_at IS NULL").
		Joins("JOIN companies ON companies.id = confirmed_sponsorships.company_id AND companies.deleted_at IS NULL").
		Joins("JOIN company_masters ON company_masters.id = companies.company_master_id AND company_masters.deleted_at IS NULL").
		Joins("JOIN sponsorship_menus ON sponsorship_menus.id = sponsorship_contents.sponsorship_menu_id AND sponsorship_menus.deleted_at IS NULL").
		Joins("LEFT JOIN company_assignments ON company_assignments.company_id = companies.id AND company_assignments.deleted_at IS NULL").
		Joins("LEFT JOIN users ON users.id = company_assignments.user_id AND users.deleted_at IS NULL").
		Where("sponsorship_contents.deleted_at IS NULL").
		Where("companies.year_id = ?", yearID)

	if name, ok := filters["companyName"]; ok && name != "" {
		query = query.Where("company_masters.company_name LIKE ?", "%"+name.(string)+"%")
	}
	if menuId, ok := filters["sponsorshipMenuId"]; ok && menuId != "" {
		query = query.Where("sponsorship_contents.sponsorship_menu_id = ?", menuId)
	}
	if status, ok := filters["status"]; ok && status != "" {
		query = query.Where("sponsorship_contents.status = ?", status)
	}
	if prodSource, ok := filters["productionSource"]; ok && prodSource != "" {
		query = query.Where("sponsorship_contents.production_source = ?", prodSource)
	}
	if productionDepartment, ok := filters["productionDepartment"]; ok && productionDepartment != "" {
		query = query.Where("sponsorship_contents.production_department = ?", productionDepartment)
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return list, nil
	}
	var year model.Year
	if err := db.DB.Select("is_active").First(&year, "id = ?", yearID).Error; err != nil {
		return nil, err
	}
	for i := range list {
		list[i].ActiveYear = year.IsActive
		list[i].PrepareFileSummary()
	}
	return list, nil
}

func (r *SponsorshipContentRepository) Create(m *model.SponsorshipContent) error { return db.DB.Create(m).Error }

func (r *SponsorshipContentRepository) GetByID(id string) (*model.SponsorshipContent, error) {
	var m model.SponsorshipContent
	if err := preloadSponsorshipContentWorkflow(db.DB).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	active, err := contractActiveYear(db.DB, m.ConfirmedSponsorshipID)
	if err != nil {
		return nil, err
	}
	m.ActiveYear = active
	m.PrepareFileSummary()
	return &m, nil
}

func (r *SponsorshipContentRepository) ListFiles(sponsorshipContentID string) ([]model.AdDataFile, error) {
	var files []model.AdDataFile
	if err := db.DB.Where("sponsorship_content_id = ?", sponsorshipContentID).
		Order("created_at ASC, id ASC").Find(&files).Error; err != nil {
		return nil, err
	}
	return files, nil
}

func fileOrder(tx *gorm.DB) *gorm.DB {
	return tx.Order("created_at ASC, id ASC")
}

func preloadSponsorshipContentWorkflow(tx *gorm.DB) *gorm.DB {
	return tx.Preload("Files", fileOrder).
		Preload("Submissions", func(q *gorm.DB) *gorm.DB {
			return q.Order("submission_sequence ASC")
		})
}

func contractActiveYear(tx *gorm.DB, contractID string) (bool, error) {
	var row struct {
		IsActive bool `gorm:"column:is_active"`
	}
	err := tx.Table("years").
		Select("years.is_active").
		Joins("JOIN companies ON companies.year_id = years.id AND companies.deleted_at IS NULL").
		Joins("JOIN confirmed_sponsorships ON confirmed_sponsorships.company_id = companies.id AND confirmed_sponsorships.deleted_at IS NULL").
		Where("confirmed_sponsorships.id = ?", contractID).
		Take(&row).Error
	return row.IsActive, err
}
