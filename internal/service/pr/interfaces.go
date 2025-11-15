package pr

import (
	"context"

	prmodel "Reviewer_assignment_service/internal/models/pr"
	usermodel "Reviewer_assignment_service/internal/models/user"
)

type PRRepository interface {
	Create(ctx context.Context, pr prmodel.PullRequestDB, reviewerIDs []string) (prmodel.PullRequestDB, []string, error)
	GetByID(ctx context.Context, id string) (prmodel.PullRequestDB, []string, error)
	Update(ctx context.Context, pr prmodel.PullRequestDB, reviewerIDs []string) (prmodel.PullRequestDB, []string, error)
	ListByReviewer(ctx context.Context, reviewerID string) ([]prmodel.PullRequestDB, error)
	ListReviewerStats(ctx context.Context, status *string) ([]prmodel.ReviewerStatDB, error)
	ListOpenPRsByReviewers(ctx context.Context, reviewerIDs []string) ([]prmodel.PullRequestWithReviewers, error)
}

type UserService interface {
	GetUser(ctx context.Context, id string) (*usermodel.UserService, error)
	ListTeamMembers(ctx context.Context, teamName string) ([]usermodel.UserService, error)
}
