package pr

import (
	"encoding/json"
	"errors"
	"net/http"

	model "Reviewer_assignment_service/internal/models/pr"
	serviceErr "Reviewer_assignment_service/internal/service/pr"
)

type prEnvelope struct {
	PR model.PullRequestDTO `json:"pr"`
}

func (h *prHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePullRequestRequestDTO

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if req.PullRequestID == "" || req.PullRequestName == "" || req.AuthorID == "" {
		http.Error(w, "pull_request_id, pull_request_name and author_id are required", http.StatusBadRequest)
		return
	}

	srvReq := model.CreatePullRequestServiceRequest{
		PullRequestID:   req.PullRequestID,
		PullRequestName: req.PullRequestName,
		AuthorID:        req.AuthorID,
	}

	result, err := h.service.Create(r.Context(), srvReq)
	if err != nil {
		switch {
		case errors.Is(err, serviceErr.ErrBadInput):
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, serviceErr.ErrAuthorNotFound), errors.Is(err, serviceErr.ErrTeamNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		case errors.Is(err, serviceErr.ErrPullRequestExists):
			http.Error(w, err.Error(), http.StatusConflict)
			return
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	resp := prEnvelope{PR: toDTO(result)}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}
