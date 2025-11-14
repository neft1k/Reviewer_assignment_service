package team

import (
	"encoding/json"
	"errors"
	"net/http"

	teamModel "Reviewer_assignment_service/internal/models/team"
	serviceErr "Reviewer_assignment_service/internal/service/team"
)

func (h *teamHandler) AddTeam(w http.ResponseWriter, r *http.Request) {
	var req teamModel.TeamDTO

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if req.TeamName == "" {
		http.Error(w, "team_name is required", http.StatusBadRequest)
		return
	}

	for _, m := range req.Members {
		if m.UserID == "" || m.Username == "" {
			http.Error(w, "each member must have user_id and username", http.StatusBadRequest)
			return
		}
	}

	srvObj := teamModel.TeamService{
		TeamName: req.TeamName,
	}
	for _, m := range req.Members {
		srvObj.Members = append(srvObj.Members, teamModel.TeamMemberService{
			UserID:   m.UserID,
			Username: m.Username,
			IsActive: m.IsActive,
		})
	}

	result, err := h.service.AddTeam(r.Context(), srvObj)
	if err != nil {

		if errors.Is(err, serviceErr.ErrBadInput) {
			http.Error(w, err.Error(), http.StatusBadRequest)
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

	_ = json.NewEncoder(w).Encode(resp)
}
