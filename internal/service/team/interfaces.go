package team

import (
	model "Reviewer_assignment_service/internal/models/team"
	"context"
)

type TeamRepository interface {
	CreateTeam(ctx context.Context, t model.TeamDB) error
	UpsertUser(ctx context.Context, u model.UserDB) error
	GetTeamWithMembers(ctx context.Context, name string) ([]model.UserDB, error)
	TeamExists(ctx context.Context, name string) (bool, error)
}
