package user

import (
	"context"

	model "Reviewer_assignment_service/internal/models/user"
)

type UserRepository interface {
	SetIsActive(ctx context.Context, id string, isActive bool) (model.UserDB, error)
}
