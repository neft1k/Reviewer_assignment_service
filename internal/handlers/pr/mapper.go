package pr

import (
	model "Reviewer_assignment_service/internal/models/pr"
)

func toDTO(pr *model.PullRequestService) model.PullRequestDTO {
	dto := model.PullRequestDTO{
		PullRequestID:     pr.PullRequestID,
		PullRequestName:   pr.PullRequestName,
		AuthorID:          pr.AuthorID,
		Status:            pr.Status,
		AssignedReviewers: pr.AssignedReviewers,
		CreatedAt:         pr.CreatedAt,
		MergedAt:          pr.MergedAt,
	}

	if dto.AssignedReviewers == nil {
		dto.AssignedReviewers = []string{}
	}

	return dto
}
