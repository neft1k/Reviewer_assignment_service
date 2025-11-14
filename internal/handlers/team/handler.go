package team

type teamHandler struct {
	service TeamService
}

func NewTeamHandler(service TeamService) *teamHandler {
	return &teamHandler{service: service}
}
