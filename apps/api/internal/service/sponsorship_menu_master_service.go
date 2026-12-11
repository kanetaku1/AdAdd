package service

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/repository"
)

type SponsorshipMenuMasterService struct {
	repo *repository.SponsorshipMenuMasterRepository
}

func NewSponsorshipMenuMasterService() *SponsorshipMenuMasterService {
	return &SponsorshipMenuMasterService{repo: repository.NewSponsorshipMenuMasterRepository()}
}

func (s *SponsorshipMenuMasterService) List() ([]model.SponsorshipMenuMaster, error) {
	return s.repo.List()
}

func (s *SponsorshipMenuMasterService) GetByID(id string) (*model.SponsorshipMenuMaster, error) {
	return s.repo.GetByID(id)
}

func (s *SponsorshipMenuMasterService) Create(m *model.SponsorshipMenuMaster) error {
	return s.repo.Create(m)
}

func (s *SponsorshipMenuMasterService) Update(m *model.SponsorshipMenuMaster) error {
	return s.repo.Update(m)
}

func (s *SponsorshipMenuMasterService) Delete(id string) error {
	return s.repo.Delete(id)
}
