package service

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/repository"
)

type YearlyUserService struct {
	repo *repository.YearlyUserRepository
}

func NewYearlyUserService() *YearlyUserService {
	return &YearlyUserService{repo: repository.NewYearlyUserRepository()}
}

func (s *YearlyUserService) ListByYear(yearID string) ([]model.YearlyUserResponse, error) {
	users, err := s.repo.ListByYear(yearID)
	if err != nil {
		return nil, err
	}
	var result []model.YearlyUserResponse
	for _, u := range users {
		roles, err := s.repo.GetRoles(u.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, model.YearlyUserResponse{YearlyUser: u, Roles: roles})
	}
	return result, nil
}

func (s *YearlyUserService) GetByID(id string) (*model.YearlyUserResponse, error) {
	u, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	roles, err := s.repo.GetRoles(u.ID)
	if err != nil {
		return nil, err
	}
	return &model.YearlyUserResponse{YearlyUser: *u, Roles: roles}, nil
}

func (s *YearlyUserService) Create(m *model.YearlyUser) error {
	return s.repo.Create(m)
}

func (s *YearlyUserService) Update(m *model.YearlyUser) error {
	return s.repo.Update(m)
}

func (s *YearlyUserService) SetRoles(yearlyUserID string, roleIDs []string) error {
	return s.repo.SetRoles(yearlyUserID, roleIDs)
}
