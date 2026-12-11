package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

type AdDataRepository struct{}

func NewAdDataRepository() *AdDataRepository { return &AdDataRepository{} }

func (r *AdDataRepository) GetByContractMenuID(contractMenuID string) (*model.AdData, error) {
	var m model.AdData
	if err := db.DB.Where("contract_menu_id = ?", contractMenuID).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *AdDataRepository) Create(m *model.AdData) error {
	return db.DB.Create(m).Error
}
