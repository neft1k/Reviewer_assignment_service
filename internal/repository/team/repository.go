package team

import (
	"context"
	"errors"

	dbteam "Reviewer_assignment_service/internal/models/team"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type teamRepository struct {
	pool *pgxpool.Pool
}

func NewTeamRepo(pool *pgxpool.Pool) *teamRepository {
	return &teamRepository{pool: pool}
}

func (r *teamRepository) CreateTeam(ctx context.Context, t dbteam.TeamDB) error {
	query, args, err := sq.
		Insert("teams").
		Columns("name").
		Values(t.Name).
		Suffix("ON CONFLICT DO NOTHING").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, query, args...)
	return err
}

func (r *teamRepository) UpsertUser(ctx context.Context, u dbteam.UserDB) error {
	query, args, err := sq.
		Insert("users").
		Columns("id", "username", "team_name", "is_active").
		Values(u.ID, u.Username, u.TeamName, u.IsActive).
		Suffix(`
			ON CONFLICT (id) DO UPDATE SET
				username = EXCLUDED.username,
				team_name = EXCLUDED.team_name,
				is_active = EXCLUDED.is_active
		`).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, query, args...)
	return err
}

func (r *teamRepository) GetTeamWithMembers(ctx context.Context, name string) ([]dbteam.UserDB, error) {
	query, args, err := sq.
		Select("id", "username", "team_name", "is_active").
		From("users").
		Where(sq.Eq{"team_name": name}).
		OrderBy("username ASC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []dbteam.UserDB

	for rows.Next() {
		var u dbteam.UserDB
		if err := rows.Scan(&u.ID, &u.Username, &u.TeamName, &u.IsActive); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

func (r *teamRepository) TeamExists(ctx context.Context, name string) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("teams").
		Where(sq.Eq{"name": name}).
		Limit(1).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return false, err
	}

	row := r.pool.QueryRow(ctx, query, args...)
	var dummy int
	if err := row.Scan(&dummy); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}
