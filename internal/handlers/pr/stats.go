package pr

import (
	"encoding/json"
	"net/http"

	prmodel "Reviewer_assignment_service/internal/models/pr"
)

func (h *prHandler) ReviewerStats(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}

	req := prmodel.ReviewerStatsRequest{Status: statusPtr}

	stats, err := h.service.ReviewerStats(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	dto := make([]prmodel.ReviewerStatDTO, 0, len(stats))
	for _, s := range stats {
		dto = append(dto, prmodel.ReviewerStatDTO{
			UserID:        s.UserID,
			AssignedCount: s.AssignedCount,
		})
		if statusPtr == nil && s.StatusFilter != nil {
			statusPtr = s.StatusFilter
		}
	}

	resp := prmodel.ReviewerStatsResponse{
		StatusFilter: statusPtr,
		Items:        dto,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
