package user

import (
	"context"

	prmodel "Reviewer_assignment_service/internal/models/pr"
	usermodel "Reviewer_assignment_service/internal/models/user"
)

type UserService interface {
	SetIsActive(ctx context.Context, req usermodel.SetIsActiveServiceRequest) (*usermodel.UserService, error)
	GetUser(ctx context.Context, id string) (*usermodel.UserService, error)
	ListTeamMembers(ctx context.Context, teamName string) ([]usermodel.UserService, error)
	BulkDeactivate(ctx context.Context, req usermodel.BulkDeactivateServiceRequest) error
}

type PullRequestService interface {
	ListByReviewer(ctx context.Context, reviewerID string) ([]prmodel.PullRequestShortService, error)
	ReassignForBulkDeactivate(ctx context.Context, teamName string, userIDs []string) ([]prmodel.PullRequestService, error)
}
