package pr

import (
	"encoding/json"
	"errors"
	"net/http"

	model "Reviewer_assignment_service/internal/models/pr"
	serviceErr "Reviewer_assignment_service/internal/service/pr"
)

func (h *prHandler) Merge(w http.ResponseWriter, r *http.Request) {
	var req model.MergePullRequestRequestDTO

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if req.PullRequestID == "" {
		http.Error(w, "pull_request_id is required", http.StatusBadRequest)
		return
	}

	srvReq := model.MergePullRequestServiceRequest{PullRequestID: req.PullRequestID}

	result, err := h.service.Merge(r.Context(), srvReq)
	if err != nil {
		switch {
		case errors.Is(err, serviceErr.ErrBadInput):
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, serviceErr.ErrPullRequestNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	resp := prEnvelope{PR: toDTO(result)}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
