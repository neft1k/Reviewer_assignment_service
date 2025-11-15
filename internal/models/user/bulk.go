package user

type BulkDeactivateRequestDTO struct {
	TeamName string   `json:"team_name"`
	UserIDs  []string `json:"user_ids"`
}

type BulkDeactivateResponseDTO struct {
	TeamName string              `json:"team_name"`
	Users    []UserDTO           `json:"users"`
	PRs      []BulkReassignPRDTO `json:"reassigned_prs"`
}

type BulkReassignPRDTO struct {
	PullRequestID string   `json:"pull_request_id"`
	Reviewers     []string `json:"assigned_reviewers"`
}
