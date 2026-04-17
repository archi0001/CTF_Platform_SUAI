package service

import (
	"context"

	"github.com/archi0001/CTF_Platform_New_Front/internal/models"
	"github.com/archi0001/CTF_Platform_New_Front/internal/repository"
	pkgErrors "github.com/archi0001/CTF_Platform_New_Front/pkg/errors"
)

type TeamService struct {
	teamRepo *repository.TeamRepository
	userRepo *repository.UserRepository
}

func NewTeamService(teamRepo *repository.TeamRepository, userRepo *repository.UserRepository) *TeamService {
	return &TeamService{
		teamRepo: teamRepo,
		userRepo: userRepo,
	}
}

// GetByID получает команду по ID
func (s *TeamService) GetByID(ctx context.Context, id uint) (*models.Team, error) {
	team, err := s.teamRepo.GetByID(ctx, id)
	if err != nil {
		return nil, pkgErrors.Wrap(err, "failed to get team")
	}
	return team, nil
}
