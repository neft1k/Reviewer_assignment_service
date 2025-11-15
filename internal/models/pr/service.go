package pr

import "time"

type PullRequestService struct {
	PullRequestID     string
	PullRequestName   string
	AuthorID          string
	Status            string
	AssignedReviewers []string
	CreatedAt         time.Time
	MergedAt          *time.Time
}

type PullRequestShortService struct {
	PullRequestID   string
	PullRequestName string
	AuthorID        string
	Status          string
}

type ReviewerStatService struct {
	UserID        string
	AssignedCount int64
	StatusFilter  *string
}

type CreatePullRequestServiceRequest struct {
	PullRequestID   string
	PullRequestName string
	AuthorID        string
}

type MergePullRequestServiceRequest struct {
	PullRequestID string
}

type ReassignPullRequestServiceRequest struct {
	PullRequestID string
	OldUserID     string
}

type ReviewerStatsRequest struct {
	Status *string
}
