package pr

import (
	"context"
	"errors"

	prdb "Reviewer_assignment_service/internal/models/pr"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	PgUniqueViolation = "23505"
	statusOpen        = "OPEN"
)

var (
	ErrPRNotFound      = errors.New("pull request not found")
	ErrPRAlreadyExists = errors.New("pull request with this id already exists")
)

type prRepository struct {
	pool *pgxpool.Pool
}

func NewPRRepo(pool *pgxpool.Pool) *prRepository {
	return &prRepository{pool: pool}
}

func (r *prRepository) Create(ctx context.Context, pr prdb.PullRequestDB, reviewerIDs []string) (prdb.PullRequestDB, []string, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return prdb.PullRequestDB{}, nil, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	query, args, err := sq.
		Insert("pull_requests").
		Columns("id", "name", "author_id", "status", "created_at", "merged_at").
		Values(pr.ID, pr.Name, pr.AuthorID, pr.Status, pr.CreatedAt, pr.MergedAt).
		Suffix("RETURNING id, name, author_id, status, created_at, merged_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return prdb.PullRequestDB{}, nil, err
	}

	var created prdb.PullRequestDB
	row := tx.QueryRow(ctx, query, args...)
	if err := row.Scan(&created.ID, &created.Name, &created.AuthorID, &created.Status, &created.CreatedAt, &created.MergedAt); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == PgUniqueViolation {
			return prdb.PullRequestDB{}, nil, ErrPRAlreadyExists
		}
		return prdb.PullRequestDB{}, nil, err
	}

	if len(reviewerIDs) > 0 {
		b := sq.Insert("pull_request_reviewers").
			Columns("pull_request_id", "user_id").
			PlaceholderFormat(sq.Dollar)

		for _, rid := range reviewerIDs {
			b = b.Values(created.ID, rid)
		}

		sqlStr, args, err := b.ToSql()
		if err != nil {
			return prdb.PullRequestDB{}, nil, err
		}

		if _, err := tx.Exec(ctx, sqlStr, args...); err != nil {
			return prdb.PullRequestDB{}, nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return prdb.PullRequestDB{}, nil, err
	}

	return created, reviewerIDs, nil
}

func (r *prRepository) GetByID(ctx context.Context, id string) (prdb.PullRequestDB, []string, error) {
	var pr prdb.PullRequestDB

	query, args, err := sq.
		Select("id", "name", "author_id", "status", "created_at", "merged_at").
		From("pull_requests").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return pr, nil, err
	}

	row := r.pool.QueryRow(ctx, query, args...)
	err = row.Scan(&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &pr.MergedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pr, nil, ErrPRNotFound
		}
		return pr, nil, err
	}

	revQuery, revArgs, err := sq.
		Select("user_id").
		From("pull_request_reviewers").
		Where(sq.Eq{"pull_request_id": id}).
		OrderBy("user_id ASC").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return pr, nil, err
	}

	rows, err := r.pool.Query(ctx, revQuery, revArgs...)
	if err != nil {
		return pr, nil, err
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return pr, nil, err
		}
		reviewers = append(reviewers, uid)
	}

	return pr, reviewers, nil
}

func (r *prRepository) Update(ctx context.Context, pr prdb.PullRequestDB, reviewerIDs []string) (prdb.PullRequestDB, []string, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return prdb.PullRequestDB{}, nil, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	query, args, err := sq.
		Update("pull_requests").
		Set("name", pr.Name).
		Set("author_id", pr.AuthorID).
		Set("status", pr.Status).
		Set("created_at", pr.CreatedAt).
		Set("merged_at", pr.MergedAt).
		Where(sq.Eq{"id": pr.ID}).
		Suffix("RETURNING id, name, author_id, status, created_at, merged_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return prdb.PullRequestDB{}, nil, err
	}

	var updated prdb.PullRequestDB
	row := tx.QueryRow(ctx, query, args...)
	err = row.Scan(&updated.ID, &updated.Name, &updated.AuthorID, &updated.Status, &updated.CreatedAt, &updated.MergedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return prdb.PullRequestDB{}, nil, ErrPRNotFound
		}
		return prdb.PullRequestDB{}, nil, err
	}

	delQuery, delArgs, err := sq.
		Delete("pull_request_reviewers").
		Where(sq.Eq{"pull_request_id": pr.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return prdb.PullRequestDB{}, nil, err
	}
	if _, err := tx.Exec(ctx, delQuery, delArgs...); err != nil {
		return prdb.PullRequestDB{}, nil, err
	}

	if len(reviewerIDs) > 0 {
		b := sq.Insert("pull_request_reviewers").
			Columns("pull_request_id", "user_id").
			PlaceholderFormat(sq.Dollar)

		for _, rid := range reviewerIDs {
			b = b.Values(pr.ID, rid)
		}

		sqlStr, args, err := b.ToSql()
		if err != nil {
			return prdb.PullRequestDB{}, nil, err
		}

		if _, err := tx.Exec(ctx, sqlStr, args...); err != nil {
			return prdb.PullRequestDB{}, nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return prdb.PullRequestDB{}, nil, err
	}

	return updated, reviewerIDs, nil
}

func (r *prRepository) ListByReviewer(ctx context.Context, reviewerID string) ([]prdb.PullRequestDB, error) {
	query, args, err := sq.
		Select("pr.id", "pr.name", "pr.author_id", "pr.status", "pr.created_at", "pr.merged_at").
		From("pull_requests pr").
		Join("pull_request_reviewers r ON pr.id = r.pull_request_id").
		Where(sq.Eq{"r.user_id": reviewerID}).
		OrderBy("pr.created_at DESC").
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

	var result []prdb.PullRequestDB
	for rows.Next() {
		var pr prdb.PullRequestDB
		if err := rows.Scan(&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &pr.MergedAt); err != nil {
			return nil, err
		}
		result = append(result, pr)
	}

	return result, nil
}

func (r *prRepository) ListReviewerStats(ctx context.Context, status *string) ([]prdb.ReviewerStatDB, error) {
	builder := sq.
		Select("r.user_id", "COUNT(*) AS assigned_count").
		From("pull_request_reviewers r").
		Join("pull_requests pr ON pr.id = r.pull_request_id").
		GroupBy("r.user_id").
		OrderBy("assigned_count DESC").
		PlaceholderFormat(sq.Dollar)

	if status != nil && *status != "" {
		builder = builder.Where(sq.Eq{"pr.status": *status})
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []prdb.ReviewerStatDB
	for rows.Next() {
		var stat prdb.ReviewerStatDB
		if err := rows.Scan(&stat.UserID, &stat.AssignedCount); err != nil {
			return nil, err
		}
		result = append(result, stat)
	}

	return result, nil
}

func (r *prRepository) ListOpenPRsByReviewers(ctx context.Context, reviewerIDs []string) ([]prdb.PullRequestWithReviewers, error) {
	if len(reviewerIDs) == 0 {
		return nil, nil
	}

	query, args, err := sq.
		Select("pr.id", "pr.name", "pr.author_id", "pr.status", "array_agg(r.user_id) AS reviewers").
		From("pull_requests pr").
		Join("pull_request_reviewers r ON pr.id = r.pull_request_id").
		Where(sq.Eq{"pr.status": statusOpen}).
		Where(sq.Eq{"r.user_id": reviewerIDs}).
		GroupBy("pr.id", "pr.name", "pr.author_id", "pr.status").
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

	var result []prdb.PullRequestWithReviewers
	for rows.Next() {
		var pr prdb.PullRequestWithReviewers
		if err := rows.Scan(&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status, &pr.Reviewers); err != nil {
			return nil, err
		}
		result = append(result, pr)
	}

	return result, nil
}
