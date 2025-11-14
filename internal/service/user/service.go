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

	result := model.UserService{
		UserID:   user.ID,
		Username: user.Username,
		TeamName: user.TeamName,
		IsActive: user.IsActive,
	}

	return &result, nil
}
