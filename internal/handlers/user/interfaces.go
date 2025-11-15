package user

import (
	"context"

	prmodel "Reviewer_assignment_service/internal/models/pr"
	usermodel "Reviewer_assignment_service/internal/models/user"
)

type UserService interface {
	SetIsActive(ctx context.Context, req usermodel.SetIsActiveServiceRequest) (*usermodel.UserService, error)
	GetUser(ctx context.Context, id string) (*usermodel.UserService, error)
}

type PullRequestService interface {
	ListByReviewer(ctx context.Context, reviewerID string) ([]prmodel.PullRequestShortService, error)
}
