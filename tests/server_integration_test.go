package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	pr_handler "Reviewer_assignment_service/internal/handlers/pr"
	team_handler "Reviewer_assignment_service/internal/handlers/team"
	user_handler "Reviewer_assignment_service/internal/handlers/user"
	prdb "Reviewer_assignment_service/internal/models/pr"
	teamdb "Reviewer_assignment_service/internal/models/team"
	userdb "Reviewer_assignment_service/internal/models/user"
	pr_repository "Reviewer_assignment_service/internal/repository/pr"
	user_repository "Reviewer_assignment_service/internal/repository/user"
	pr_service "Reviewer_assignment_service/internal/service/pr"
	team_service "Reviewer_assignment_service/internal/service/team"
	user_service "Reviewer_assignment_service/internal/service/user"

	"github.com/go-chi/chi/v5"
)

func TestIntegrationBulkDeactivateFlow(t *testing.T) {
	store := newMemoryStore()

	teamRepo := store.teamRepository()
	userRepo := store.userRepository()
	prRepo := store.prRepository()

	teamSrv := team_service.NewTeamService(teamRepo)
	userSrv := user_service.NewUserService(userRepo)
	prSrv := pr_service.NewPRService(prRepo, userSrv)

	teamH := team_handler.NewTeamHandler(teamSrv)
	userH := user_handler.NewUserHandler(userSrv, prSrv)
	prH := pr_handler.NewPRHandler(prSrv)

	router := chi.NewRouter()
	router.Post("/team/add", teamH.AddTeam)
	router.Get("/team/get", teamH.GetTeam)
	router.Post("/pullRequest/create", prH.Create)
	router.Post("/users/bulkDeactivate", userH.BulkDeactivate)

	server := httptest.NewServer(router)
	defer server.Close()

	client := server.Client()

	doJSONRequest(t, client, "POST", server.URL+"/team/add", map[string]interface{}{
		"team_name": "backend",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
			{"user_id": "u3", "username": "Carol", "is_active": true},
			{"user_id": "u4", "username": "Dave", "is_active": true},
		},
	}, http.StatusOK)

	doJSONRequest(t, client, "POST", server.URL+"/pullRequest/create", map[string]interface{}{
		"pull_request_id":   "pr-1",
		"pull_request_name": "Add feature",
		"author_id":         "u1",
	}, http.StatusCreated)

	respBody := doJSONRequest(t, client, "POST", server.URL+"/users/bulkDeactivate", map[string]interface{}{
		"team_name": "backend",
		"user_ids":  []string{"u2", "u3"},
	}, http.StatusOK)

	var resp struct {
		TeamName string `json:"team_name"`
		Users    []struct {
			UserID   string `json:"user_id"`
			IsActive bool   `json:"is_active"`
		} `json:"users"`
		PRs []struct {
			ID        string   `json:"pull_request_id"`
			Reviewers []string `json:"assigned_reviewers"`
		} `json:"reassigned_prs"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.TeamName != "backend" {
		t.Fatalf("expected team backend, got %s", resp.TeamName)
	}
	for _, u := range resp.Users {
		if u.UserID == "u2" || u.UserID == "u3" {
			if u.IsActive {
				t.Fatalf("user %s should be deactivated", u.UserID)
			}
		}
	}
	if len(resp.PRs) == 0 {
		t.Fatalf("expected reassigned PRs")
	}
	for _, pr := range resp.PRs {
		for _, reviewer := range pr.Reviewers {
			if reviewer == "u2" || reviewer == "u3" {
				t.Fatalf("deactivated reviewer %s still assigned", reviewer)
			}
		}
	}
}

func doJSONRequest(t *testing.T, client *http.Client, method, url string, payload interface{}, expectedStatus int) []byte {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if resp.StatusCode != expectedStatus {
		t.Fatalf("expected status %d, got %d, body: %s", expectedStatus, resp.StatusCode, string(respBody))
	}
	return respBody
}

type memoryStore struct {
	mu         sync.Mutex
	teams      map[string]struct{}
	users      map[string]map[string]userdb.UserDB
	prs        map[string]prdb.PullRequestDB
	reviewers  map[string][]string
	reviewerPR map[string]map[string]struct{}
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		teams:      make(map[string]struct{}),
		users:      make(map[string]map[string]userdb.UserDB),
		prs:        make(map[string]prdb.PullRequestDB),
		reviewers:  make(map[string][]string),
		reviewerPR: make(map[string]map[string]struct{}),
	}
}

func (s *memoryStore) teamRepository() team_service.TeamRepository {
	return &teamRepoMem{store: s}
}

func (s *memoryStore) userRepository() user_service.UserRepository {
	return &userRepoMem{store: s}
}

func (s *memoryStore) prRepository() pr_service.PRRepository {
	return &prRepoMem{store: s}
}

type teamRepoMem struct {
	store *memoryStore
}

func (t *teamRepoMem) CreateTeam(_ context.Context, team teamdb.TeamDB) error {
	t.store.mu.Lock()
	defer t.store.mu.Unlock()
	t.store.teams[team.Name] = struct{}{}
	if _, ok := t.store.users[team.Name]; !ok {
		t.store.users[team.Name] = make(map[string]userdb.UserDB)
	}
	return nil
}

func (t *teamRepoMem) UpsertUser(_ context.Context, u teamdb.UserDB) error {
	t.store.mu.Lock()
	defer t.store.mu.Unlock()
	if _, ok := t.store.users[u.TeamName]; !ok {
		t.store.users[u.TeamName] = make(map[string]userdb.UserDB)
	}
	t.store.users[u.TeamName][u.ID] = userdb.UserDB{
		ID:       u.ID,
		Username: u.Username,
		TeamName: u.TeamName,
		IsActive: u.IsActive,
	}
	return nil
}

func (t *teamRepoMem) GetTeamWithMembers(_ context.Context, name string) ([]teamdb.UserDB, error) {
	t.store.mu.Lock()
	defer t.store.mu.Unlock()
	var result []teamdb.UserDB
	for _, u := range t.store.users[name] {
		result = append(result, teamdb.UserDB{ID: u.ID, Username: u.Username, TeamName: u.TeamName, IsActive: u.IsActive})
	}
	return result, nil
}

func (t *teamRepoMem) TeamExists(_ context.Context, name string) (bool, error) {
	t.store.mu.Lock()
	defer t.store.mu.Unlock()
	_, ok := t.store.teams[name]
	return ok, nil
}

type userRepoMem struct {
	store *memoryStore
}

func (u *userRepoMem) SetIsActive(ctx context.Context, id string, isActive bool) (userdb.UserDB, error) {
	user, err := u.GetByID(ctx, id)
	if err != nil {
		return userdb.UserDB{}, err
	}
	u.store.mu.Lock()
	defer u.store.mu.Unlock()
	user.IsActive = isActive
	u.store.users[user.TeamName][user.ID] = user
	return user, nil
}

func (u *userRepoMem) GetByID(_ context.Context, id string) (userdb.UserDB, error) {
	u.store.mu.Lock()
	defer u.store.mu.Unlock()
	for _, members := range u.store.users {
		if user, ok := members[id]; ok {
			return user, nil
		}
	}
	return userdb.UserDB{}, user_repository.ErrUserNotFound
}

func (u *userRepoMem) ListByTeam(_ context.Context, teamName string) ([]userdb.UserDB, error) {
	u.store.mu.Lock()
	defer u.store.mu.Unlock()
	var result []userdb.UserDB
	for _, user := range u.store.users[teamName] {
		result = append(result, user)
	}
	return result, nil
}

func (u *userRepoMem) BulkDeactivate(_ context.Context, teamName string, userIDs []string) error {
	u.store.mu.Lock()
	defer u.store.mu.Unlock()
	for _, id := range userIDs {
		if user, ok := u.store.users[teamName][id]; ok {
			user.IsActive = false
			u.store.users[teamName][id] = user
		}
	}
	return nil
}

type prRepoMem struct {
	store *memoryStore
}

func (p *prRepoMem) Create(_ context.Context, pr prdb.PullRequestDB, reviewers []string) (prdb.PullRequestDB, []string, error) {
	p.store.mu.Lock()
	defer p.store.mu.Unlock()
	if _, exists := p.store.prs[pr.ID]; exists {
		return prdb.PullRequestDB{}, nil, pr_repository.ErrPRAlreadyExists
	}
	if pr.CreatedAt.IsZero() {
		pr.CreatedAt = time.Now()
	}
	p.store.prs[pr.ID] = pr
	p.store.reviewers[pr.ID] = append([]string{}, reviewers...)
	for _, r := range reviewers {
		if _, ok := p.store.reviewerPR[r]; !ok {
			p.store.reviewerPR[r] = make(map[string]struct{})
		}
		p.store.reviewerPR[r][pr.ID] = struct{}{}
	}
	return pr, reviewers, nil
}

func (p *prRepoMem) GetByID(_ context.Context, id string) (prdb.PullRequestDB, []string, error) {
	p.store.mu.Lock()
	defer p.store.mu.Unlock()
	pr, ok := p.store.prs[id]
	if !ok {
		return prdb.PullRequestDB{}, nil, pr_repository.ErrPRNotFound
	}
	revs := append([]string{}, p.store.reviewers[id]...)
	return pr, revs, nil
}

func (p *prRepoMem) Update(_ context.Context, pr prdb.PullRequestDB, reviewerIDs []string) (prdb.PullRequestDB, []string, error) {
	p.store.mu.Lock()
	defer p.store.mu.Unlock()
	if _, ok := p.store.prs[pr.ID]; !ok {
		return prdb.PullRequestDB{}, nil, pr_repository.ErrPRNotFound
	}
	existing := p.store.prs[pr.ID]
	if !pr.CreatedAt.IsZero() {
		existing.CreatedAt = pr.CreatedAt
	}
	if pr.MergedAt != nil {
		existing.MergedAt = pr.MergedAt
	}
	if pr.Status != "" {
		existing.Status = pr.Status
	}
	p.store.prs[pr.ID] = existing
	p.store.reviewers[pr.ID] = append([]string{}, reviewerIDs...)
	for reviewer, prs := range p.store.reviewerPR {
		delete(prs, pr.ID)
		if len(prs) == 0 {
			delete(p.store.reviewerPR, reviewer)
		}
	}
	for _, r := range reviewerIDs {
		if _, ok := p.store.reviewerPR[r]; !ok {
			p.store.reviewerPR[r] = make(map[string]struct{})
		}
		p.store.reviewerPR[r][pr.ID] = struct{}{}
	}
	return existing, reviewerIDs, nil
}

func (p *prRepoMem) ListByReviewer(_ context.Context, reviewerID string) ([]prdb.PullRequestDB, error) {
	p.store.mu.Lock()
	defer p.store.mu.Unlock()
	var result []prdb.PullRequestDB
	for prID := range p.store.reviewerPR[reviewerID] {
		result = append(result, p.store.prs[prID])
	}
	return result, nil
}

func (p *prRepoMem) ListReviewerStats(_ context.Context, status *string) ([]prdb.ReviewerStatDB, error) {
	p.store.mu.Lock()
	defer p.store.mu.Unlock()
	counts := make(map[string]int64)
	for id, revs := range p.store.reviewers {
		pr := p.store.prs[id]
		if status != nil && pr.Status != *status {
			continue
		}
		for _, r := range revs {
			counts[r]++
		}
	}
	var result []prdb.ReviewerStatDB
	for user, count := range counts {
		result = append(result, prdb.ReviewerStatDB{UserID: user, AssignedCount: count})
	}
	return result, nil
}

func (p *prRepoMem) ListOpenPRsByReviewers(_ context.Context, reviewerIDs []string) ([]prdb.PullRequestWithReviewers, error) {
	p.store.mu.Lock()
	defer p.store.mu.Unlock()
	set := make(map[string]struct{}, len(reviewerIDs))
	for _, id := range reviewerIDs {
		set[id] = struct{}{}
	}
	var result []prdb.PullRequestWithReviewers
	for id, pr := range p.store.prs {
		if pr.Status != pr_service.StatusOpen {
			continue
		}
		revs := p.store.reviewers[id]
		include := false
		for _, r := range revs {
			if _, ok := set[r]; ok {
				include = true
				break
			}
		}
		if include {
			result = append(result, prdb.PullRequestWithReviewers{
				ID:        pr.ID,
				Name:      pr.Name,
				AuthorID:  pr.AuthorID,
				Status:    pr.Status,
				Reviewers: append([]string{}, revs...),
			})
		}
	}
	return result, nil
}
