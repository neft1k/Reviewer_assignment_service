package user

import (
	"encoding/json"
	"errors"
	"net/http"

	model "Reviewer_assignment_service/internal/models/user"
	serviceErr "Reviewer_assignment_service/internal/service/user"
)

type setIsActiveResponse struct {
	User model.UserDTO `json:"user"`
}

func (h *userHandler) SetIsActive(w http.ResponseWriter, r *http.Request) {
	var req model.SetIsActiveRequestDTO

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if req.UserID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	srvReq := model.SetIsActiveServiceRequest{
		UserID:   req.UserID,
		IsActive: req.IsActive,
	}

	result, err := h.service.SetIsActive(r.Context(), srvReq)
	if err != nil {
		switch {
		case errors.Is(err, serviceErr.ErrBadInput):
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		case errors.Is(err, serviceErr.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	resp := setIsActiveResponse{
		User: model.UserDTO{
			UserID:   result.UserID,
			Username: result.Username,
			TeamName: result.TeamName,
			IsActive: result.IsActive,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
