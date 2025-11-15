package user

import (
	"context"

	model "Reviewer_assignment_service/internal/models/user"
)

type UserRepository interface {
	SetIsActive(ctx context.Context, id string, isActive bool) (model.UserDB, error)
	GetByID(ctx context.Context, id string) (model.UserDB, error)
	ListByTeam(ctx context.Context, teamName string) ([]model.UserDB, error)
	BulkDeactivate(ctx context.Context, teamName string, userIDs []string) error
}

type Reader interface {
	GetUser(ctx context.Context, id string) (*model.UserService, error)
	ListTeamMembers(ctx context.Context, teamName string) ([]model.UserService, error)
}
