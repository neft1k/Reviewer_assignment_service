package team

import (
	"encoding/json"
	"errors"
	"net/http"

	teamModel "Reviewer_assignment_service/internal/models/team"
	serviceErr "Reviewer_assignment_service/internal/service/team"
)

func (h *teamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		http.Error(w, "team_name is required", http.StatusBadRequest)
		return
	}

	srvReq := teamModel.TeamGetService{TeamName: teamName}

	result, err := h.service.GetTeam(r.Context(), srvReq)
	if err != nil {
		if errors.Is(err, serviceErr.ErrBadInput) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

			if errors.Is(err, serviceErr.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := teamModel.TeamDTO{
		TeamName: result.TeamName,
	}

	for _, m := range result.Members {
		resp.Members = append(resp.Members, teamModel.TeamMemberDTO{
			UserID:   m.UserID,
			Username: m.Username,
			IsActive: m.IsActive,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
