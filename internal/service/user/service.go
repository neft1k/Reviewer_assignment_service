package user

import (
	"context"
	"errors"
	"log"

	model "Reviewer_assignment_service/internal/models/user"
	repoErrors "Reviewer_assignment_service/internal/repository/user"
)

var (
	ErrBadInput = errors.New("bad input")
	ErrNotFound = errors.New("user not found")
)

type userService struct {
	repository UserRepository
}

func NewUserService(repository UserRepository) *userService {
	return &userService{repository: repository}
}

func (s *userService) GetUser(ctx context.Context, id string) (*model.UserService, error) {
	if id == "" {
		return nil, ErrBadInput
	}

	user, err := s.repository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repoErrors.ErrUserNotFound) {
			return nil, ErrNotFound
		}
		log.Printf("[service][user] GetUser failed: %v", err)
		return nil, err
	}

	result := toServiceUser(user)
	return &result, nil
}

func (s *userService) ListTeamMembers(ctx context.Context, teamName string) ([]model.UserService, error) {
	if teamName == "" {
		return nil, ErrBadInput
	}

	users, err := s.repository.ListByTeam(ctx, teamName)
	if err != nil {
		log.Printf("[service][user] ListTeamMembers failed: %v", err)
		return nil, err
	}

	result := make([]model.UserService, 0, len(users))
	for _, u := range users {
		result = append(result, toServiceUser(u))
	}

	return result, nil
}

func (s *userService) SetIsActive(ctx context.Context, req model.SetIsActiveServiceRequest) (*model.UserService, error) {
	if req.UserID == "" {
		return nil, ErrBadInput
	}

	user, err := s.repository.SetIsActive(ctx, req.UserID, req.IsActive)
	if err != nil {
		if errors.Is(err, repoErrors.ErrUserNotFound) {
			return nil, ErrNotFound
		}

		log.Printf("[service][user] SetIsActive failed: %v", err)
		return nil, err
	}

	result := toServiceUser(user)
	return &result, nil
}

func (s *userService) BulkDeactivate(ctx context.Context, req model.BulkDeactivateServiceRequest) error {
	if req.TeamName == "" || len(req.UserIDs) == 0 {
		return ErrBadInput
	}
	return s.repository.BulkDeactivate(ctx, req.TeamName, req.UserIDs)
}

func toServiceUser(u model.UserDB) model.UserService {
	return model.UserService{
		UserID:   u.ID,
		Username: u.Username,
		TeamName: u.TeamName,
		IsActive: u.IsActive,
	}
}
