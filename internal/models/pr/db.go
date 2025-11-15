package pr

import "time"

type PullRequestDB struct {
	ID        string
	Name      string
	AuthorID  string
	Status    string
	CreatedAt time.Time
	MergedAt  *time.Time
}

type ReviewerStatDB struct {
	UserID        string
	AssignedCount int64
}

type PullRequestWithReviewers struct {
	ID        string
	Name      string
	AuthorID  string
	Status    string
	Reviewers []string
}
