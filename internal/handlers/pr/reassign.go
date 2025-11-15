package pr

import (
	"encoding/json"
	"errors"
	"net/http"

	model "Reviewer_assignment_service/internal/models/pr"
	serviceErr "Reviewer_assignment_service/internal/service/pr"
)

type reassignResponse struct {
	PR          model.PullRequestDTO `json:"pr"`
	ReplacedBy  string               `json:"replaced_by"`
}

func (h *prHandler) Reassign(w http.ResponseWriter, r *http.Request) {
	var req model.ReassignPullRequestRequestDTO

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if req.PullRequestID == "" || req.OldUserID == "" {
		http.Error(w, "pull_request_id and old_user_id are required", http.StatusBadRequest)
		return
	}

	srvReq := model.ReassignPullRequestServiceRequest{
		PullRequestID: req.PullRequestID,
		OldUserID:     req.OldUserID,
	}

	result, replacedBy, err := h.service.Reassign(r.Context(), srvReq)
	if err != nil {
		switch {
		case errors.Is(err, serviceErr.ErrBadInput):
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, serviceErr.ErrPullRequestNotFound), errors.Is(err, serviceErr.ErrReviewerNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		case errors.Is(err, serviceErr.ErrPullRequestMerged),
			errors.Is(err, serviceErr.ErrReviewerNotAssigned),
			errors.Is(err, serviceErr.ErrNoCandidate):
			http.Error(w, err.Error(), http.StatusConflict)
			return
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	resp := reassignResponse{
		PR:         toDTO(result),
		ReplacedBy: replacedBy,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
