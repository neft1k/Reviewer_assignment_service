package user

import (
	"encoding/json"
	"errors"
	"net/http"

	prmodel "Reviewer_assignment_service/internal/models/pr"
	userdto "Reviewer_assignment_service/internal/models/user"
	prservice "Reviewer_assignment_service/internal/service/pr"
	userservice "Reviewer_assignment_service/internal/service/user"
)

type bulkDeactivateResponse struct {
	TeamName string                     `json:"team_name"`
	Users    []userdto.UserDTO          `json:"users"`
	PRs      []prmodel.PullRequestDTO `json:"reassigned_prs"`
}

func (h *userHandler) BulkDeactivate(w http.ResponseWriter, r *http.Request) {
	var req userdto.BulkDeactivateRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if req.TeamName == "" || len(req.UserIDs) == 0 {
		http.Error(w, "team_name and user_ids are required", http.StatusBadRequest)
		return
	}

	serviceReq := userdto.BulkDeactivateServiceRequest{
		TeamName: req.TeamName,
		UserIDs:  req.UserIDs,
	}

	if err := h.service.BulkDeactivate(r.Context(), serviceReq); err != nil {
		if errors.Is(err, userservice.ErrBadInput) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	reassigned, err := h.prService.ReassignForBulkDeactivate(r.Context(), req.TeamName, req.UserIDs)
	if err != nil {
		if errors.Is(err, prservice.ErrNoCandidate) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	users, err := h.service.ListTeamMembers(r.Context(), req.TeamName)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := bulkDeactivateResponse{
		TeamName: req.TeamName,
		Users:    toUserDTOs(users),
		PRs:      toFullDTOs(reassigned),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func toUserDTOs(users []userdto.UserService) []userdto.UserDTO {
	result := make([]userdto.UserDTO, 0, len(users))
	for _, u := range users {
		result = append(result, userdto.UserDTO{
			UserID:   u.UserID,
			Username: u.Username,
			TeamName: u.TeamName,
			IsActive: u.IsActive,
		})
	}
	return result
}

func toFullDTOs(prs []prmodel.PullRequestService) []prmodel.PullRequestDTO {
	result := make([]prmodel.PullRequestDTO, 0, len(prs))
	for _, pr := range prs {
		result = append(result, prmodel.PullRequestDTO{
			PullRequestID:     pr.PullRequestID,
			PullRequestName:   pr.PullRequestName,
			AuthorID:          pr.AuthorID,
			Status:            pr.Status,
			AssignedReviewers: pr.AssignedReviewers,
			CreatedAt:         pr.CreatedAt,
			MergedAt:          pr.MergedAt,
		})
	}
	return result
}
