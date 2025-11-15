package pr

type ReviewerStatsResponse struct {
	StatusFilter *string           `json:"status,omitempty"`
	Items        []ReviewerStatDTO `json:"items"`
}
