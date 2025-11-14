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
