package team

import (
	model "Reviewer_assignment_service/internal/models/team"
	"context"
)

type TeamService interface {
	AddTeam(ctx context.Context, t model.TeamService) (*model.TeamService, error)
	GetTeam(ctx context.Context, req model.TeamGetService) (*model.TeamService, error)
}
