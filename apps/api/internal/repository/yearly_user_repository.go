package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

type YearlyUserRepository struct{}

func NewYearlyUserRepository() *YearlyUserRepository {
	return &YearlyUserRepository{}
}

func (r *YearlyUserRepository) ListByYear(yearID string) ([]model.YearlyUser, error) {
	var list []model.YearlyUser
	if err := db.DB.Where("year_id = ?", yearID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *YearlyUserRepository) GetByID(id string) (*model.YearlyUser, error) {
	var m model.YearlyUser
	if err := db.DB.First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *YearlyUserRepository) GetByYearAndMaster(yearID, userMasterID string) (*model.YearlyUser, error) {
	var m model.YearlyUser
	if err := db.DB.Where("year_id = ? AND user_master_id = ?", yearID, userMasterID).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *YearlyUserRepository) Create(m *model.YearlyUser) error {
	return db.DB.Create(m).Error
}

func (r *YearlyUserRepository) Update(m *model.YearlyUser) error {
	var existing model.YearlyUser
	if err := db.DB.First(&existing, "id = ?", m.ID).Error; err != nil {
		return err
	}
	m.CreatedAt = existing.CreatedAt
	return db.DB.Model(m).Select("Name", "Email", "SlackID", "IsActive").Updates(m).Error
}

func (r *YearlyUserRepository) GetRoles(yearlyUserID string) ([]string, error) {
	var codes []string
	err := db.DB.Model(&model.YearlyUserRole{}).
		Select("roles.code").
		Joins("JOIN roles ON roles.id = yearly_user_roles.role_id").
		Where("yearly_user_roles.yearly_user_id = ?", yearlyUserID).
		Pluck("roles.code", &codes).Error
	return codes, err
}

func (r *YearlyUserRepository) SetRoles(yearlyUserID string, roleIDs []string) error {
	tx := db.DB.Begin()
	if err := tx.Where("yearly_user_id = ?", yearlyUserID).Delete(&model.YearlyUserRole{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	for _, roleID := range roleIDs {
		role := model.YearlyUserRole{YearlyUserID: yearlyUserID, RoleID: roleID}
		if err := tx.Create(&role).Error; err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}
