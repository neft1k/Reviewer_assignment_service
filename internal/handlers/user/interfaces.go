package user

import (
	"context"

	model "Reviewer_assignment_service/internal/models/user"
)

type UserService interface {
	SetIsActive(ctx context.Context, req model.SetIsActiveServiceRequest) (*model.UserService, error)
}
