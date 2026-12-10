package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

type ActivityLogRepository struct{}

func NewActivityLogRepository() *ActivityLogRepository { return &ActivityLogRepository{} }

func (r *ActivityLogRepository) Create(al *model.ActivityLog) error { return db.DB.Create(al).Error }

func (r *ActivityLogRepository) ListByYearlyCompany(yearlyCompanyId string) ([]model.ActivityLogResponse, error) {
	var list []model.ActivityLogResponse
	if err := db.DB.Table("activity_logs").
		Select("activity_logs.id, activity_logs.yearly_company_id, activity_logs.action, activity_logs.description, activity_logs.contact_method, activity_logs.next_contact_date, activity_logs.created_at, activity_logs.updated_at, activity_logs.user_id, users.name as created_by_name").
		Joins("LEFT JOIN users ON users.id = activity_logs.user_id").
		Where("activity_logs.yearly_company_id = ? AND activity_logs.deleted_at IS NULL", yearlyCompanyId).
		Order("activity_logs.created_at desc").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ActivityLogRepository) FindByID(id string) (*model.ActivityLog, error) {
	var al model.ActivityLog
	if err := db.DB.Where("id = ? AND deleted_at IS NULL", id).First(&al).Error; err != nil {
		return nil, err
	}
	return &al, nil
}

func (r *ActivityLogRepository) Update(al *model.ActivityLog) error {
	return db.DB.Save(al).Error
}

func (r *ActivityLogRepository) SoftDelete(al *model.ActivityLog) error {
	return db.DB.Delete(al).Error
}
