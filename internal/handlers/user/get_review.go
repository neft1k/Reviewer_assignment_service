package user

import (
	"encoding/json"
	"errors"
	"net/http"

	prmodel "Reviewer_assignment_service/internal/models/pr"
	prservice "Reviewer_assignment_service/internal/service/pr"
	userservice "Reviewer_assignment_service/internal/service/user"
)

type getReviewResponse struct {
	UserID        string                       `json:"user_id"`
	PullRequests  []prmodel.PullRequestShortDTO `json:"pull_requests"`
}

func (h *userHandler) GetReview(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	if _, err := h.service.GetUser(r.Context(), userID); err != nil {
		switch {
		case errors.Is(err, userservice.ErrBadInput):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, userservice.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	prs, err := h.prService.ListByReviewer(r.Context(), userID)
	if err != nil {
		if errors.Is(err, prservice.ErrBadInput) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := getReviewResponse{
		UserID:       userID,
		PullRequests: toShortDTOs(prs),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func toShortDTOs(items []prmodel.PullRequestShortService) []prmodel.PullRequestShortDTO {
	result := make([]prmodel.PullRequestShortDTO, 0, len(items))
	for _, pr := range items {
		result = append(result, prmodel.PullRequestShortDTO{
			PullRequestID:   pr.PullRequestID,
			PullRequestName: pr.PullRequestName,
			AuthorID:        pr.AuthorID,
			Status:          pr.Status,
		})
	}
	return result
}
