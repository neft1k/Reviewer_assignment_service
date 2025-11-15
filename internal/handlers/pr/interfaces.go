package pr

import (
	"context"

	model "Reviewer_assignment_service/internal/models/pr"
)

type PRService interface {
	Create(ctx context.Context, req model.CreatePullRequestServiceRequest) (*model.PullRequestService, error)
	Merge(ctx context.Context, req model.MergePullRequestServiceRequest) (*model.PullRequestService, error)
	Reassign(ctx context.Context, req model.ReassignPullRequestServiceRequest) (*model.PullRequestService, string, error)
	ReviewerStats(ctx context.Context, req model.ReviewerStatsRequest) ([]model.ReviewerStatService, error)
}
