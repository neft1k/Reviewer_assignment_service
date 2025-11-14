package team

import (
	"context"
	"errors"
	"log"

	teamModel "Reviewer_assignment_service/internal/models/team"
)

var (
	ErrBadInput = errors.New("bad input")
	ErrNotFound = errors.New("team not found")
)

type teamService struct {
	repository TeamRepository
}

func NewTeamService(repository TeamRepository) *teamService {
	return &teamService{repository: repository}
}

func (s *teamService) AddTeam(ctx context.Context, t teamModel.TeamService) (*teamModel.TeamService, error) {
	if t.TeamName == "" {
		return nil, ErrBadInput
	}

	for _, m := range t.Members {
		if m.UserID == "" || m.Username == "" {
			return nil, ErrBadInput
		}
	}

	if err := s.repository.CreateTeam(ctx, teamModel.TeamDB{Name: t.TeamName}); err != nil {
		log.Printf("[service][team] CreateTeam failed: %v", err)
		return nil, err
	}

	for _, m := range t.Members {
		err := s.repository.UpsertUser(ctx, teamModel.UserDB{
			ID:       m.UserID,
			Username: m.Username,
			TeamName: t.TeamName,
			IsActive: m.IsActive,
		})
		if err != nil {
			log.Printf("[service][team] UpsertUser failed: %v", err)
			return nil, err
		}
	}

	return &t, nil
}

func (s *teamService) GetTeam(ctx context.Context, req teamModel.TeamGetService) (*teamModel.TeamService, error) {
	if req.TeamName == "" {
		return nil, ErrBadInput
	}

	exists, err := s.repository.TeamExists(ctx, req.TeamName)
	if err != nil {
		log.Printf("[service][team] TeamExists failed: %v", err)
		return nil, err
	}

		if !exists {
			return nil, ErrNotFound
		}

	membersDB, err := s.repository.GetTeamWithMembers(ctx, req.TeamName)
	if err != nil {
		log.Printf("[service][team] GetTeamWithMembers failed: %v", err)
		return nil, err
	}

	result := teamModel.TeamService{
		TeamName: req.TeamName,
	}

	for _, m := range membersDB {
		result.Members = append(result.Members, teamModel.TeamMemberService{
			UserID:   m.ID,
			Username: m.Username,
			IsActive: m.IsActive,
		})
	}

	return &result, nil
}
