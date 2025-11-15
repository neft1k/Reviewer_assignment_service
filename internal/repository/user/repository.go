package user

import (
	"context"
	"errors"

	userdb "Reviewer_assignment_service/internal/models/user"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type userRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *userRepository {
	return &userRepository{pool: pool}
}

func (r *userRepository) Upsert(ctx context.Context, u userdb.UserDB) (userdb.UserDB, error) {
	query, args, err := sq.
		Insert("users").
		Columns("id", "username", "team_name", "is_active").
		Values(u.ID, u.Username, u.TeamName, u.IsActive).
		Suffix(`
			ON CONFLICT (id) DO UPDATE
			SET username = EXCLUDED.username,
			    team_name = EXCLUDED.team_name,
			    is_active = EXCLUDED.is_active
			RETURNING id, username, team_name, is_active
		`).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return userdb.UserDB{}, err
	}

	var res userdb.UserDB
	row := r.pool.QueryRow(ctx, query, args...)
	if err := row.Scan(&res.ID, &res.Username, &res.TeamName, &res.IsActive); err != nil {
		return userdb.UserDB{}, err
	}

	return res, nil
}

func (r *userRepository) GetByID(ctx context.Context, id string) (userdb.UserDB, error) {
	var u userdb.UserDB

	query, args, err := sq.
		Select("id", "username", "team_name", "is_active").
		From("users").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return u, err
	}

	row := r.pool.QueryRow(ctx, query, args...)
	err = row.Scan(&u.ID, &u.Username, &u.TeamName, &u.IsActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return u, ErrUserNotFound
		}
		return u, err
	}

	return u, nil
}

func (r *userRepository) SetIsActive(ctx context.Context, id string, isActive bool) (userdb.UserDB, error) {
	query, args, err := sq.
		Update("users").
		Set("is_active", isActive).
		Where(sq.Eq{"id": id}).
		Suffix("RETURNING id, username, team_name, is_active").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return userdb.UserDB{}, err
	}

	var u userdb.UserDB
	row := r.pool.QueryRow(ctx, query, args...)
	err = row.Scan(&u.ID, &u.Username, &u.TeamName, &u.IsActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return userdb.UserDB{}, ErrUserNotFound
		}
		return userdb.UserDB{}, err
	}

	return u, nil
}

func (r *userRepository) ListByTeam(ctx context.Context, teamName string) ([]userdb.UserDB, error) {
	query, args, err := sq.
		Select("id", "username", "team_name", "is_active").
		From("users").
		Where(sq.Eq{"team_name": teamName}).
		OrderBy("id ASC").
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

	var users []userdb.UserDB
	for rows.Next() {
		var u userdb.UserDB
		if err := rows.Scan(&u.ID, &u.Username, &u.TeamName, &u.IsActive); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

func (r *userRepository) BulkDeactivate(ctx context.Context, teamName string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}

	query, args, err := sq.
		Update("users").
		Set("is_active", false).
		Where(sq.Eq{"team_name": teamName}).
		Where(sq.Eq{"id": userIDs}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, query, args...)
	return err
}
