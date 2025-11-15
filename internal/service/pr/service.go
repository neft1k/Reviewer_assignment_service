package pr

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	model "Reviewer_assignment_service/internal/models/pr"
	random "Reviewer_assignment_service/internal/random"
	prrepo "Reviewer_assignment_service/internal/repository/pr"
	userservice "Reviewer_assignment_service/internal/service/user"
)

const (
	StatusOpen   = "OPEN"
	StatusMerged = "MERGED"
)

var (
	ErrBadInput            = errors.New("bad input")
	ErrAuthorNotFound      = errors.New("author not found")
	ErrTeamNotFound        = errors.New("team not found")
	ErrPullRequestExists   = errors.New("pull request already exists")
	ErrPullRequestNotFound = errors.New("pull request not found")
	ErrPullRequestMerged   = errors.New("pull request already merged")
	ErrReviewerNotFound    = errors.New("reviewer not found")
	ErrReviewerNotAssigned = errors.New("reviewer is not assigned to this pull request")
	ErrNoCandidate         = errors.New("no candidate available")
)

type prService struct {
	prRepository PRRepository
	userService  UserService
}

func NewPRService(prRepository PRRepository, userService UserService) *prService {
	return &prService{
		prRepository: prRepository,
		userService:  userService,
	}
}

func (s *prService) Create(ctx context.Context, req model.CreatePullRequestServiceRequest) (*model.PullRequestService, error) {
	if req.PullRequestID == "" || req.PullRequestName == "" || req.AuthorID == "" {
		return nil, ErrBadInput
	}

	author, err := s.userService.GetUser(ctx, req.AuthorID)
	if err != nil {
		if errors.Is(err, userservice.ErrNotFound) {
			return nil, ErrAuthorNotFound
		}
		if errors.Is(err, userservice.ErrBadInput) {
			return nil, ErrBadInput
		}
		log.Printf("[service][pr] GetByID(author) failed: %v", err)
		return nil, err
	}

	if author.TeamName == "" {
		return nil, ErrTeamNotFound
	}

	teamMembers, err := s.userService.ListTeamMembers(ctx, author.TeamName)
	if err != nil {
		log.Printf("[service][pr] ListByTeam failed: %v", err)
		return nil, err
	}

	var reviewerCandidates []string
	for _, member := range teamMembers {
		if !member.IsActive || member.UserID == author.UserID {
			continue
		}
		reviewerCandidates = append(reviewerCandidates, member.UserID)
	}

	if len(reviewerCandidates) > 1 {
		random.Shuffle(reviewerCandidates)
	}

	if len(reviewerCandidates) > 2 {
		reviewerCandidates = reviewerCandidates[:2]
	}

	now := time.Now().UTC()
	newPR := model.PullRequestDB{
		ID:        req.PullRequestID,
		Name:      req.PullRequestName,
		AuthorID:  req.AuthorID,
		Status:    StatusOpen,
		CreatedAt: now,
	}

	created, reviewers, err := s.prRepository.Create(ctx, newPR, reviewerCandidates)
	if err != nil {
		if errors.Is(err, prrepo.ErrPRAlreadyExists) {
			return nil, ErrPullRequestExists
		}
		log.Printf("[service][pr] Create failed: %v", err)
		return nil, err
	}

	return toServiceModel(created, reviewers), nil
}

func (s *prService) Merge(ctx context.Context, req model.MergePullRequestServiceRequest) (*model.PullRequestService, error) {
	if req.PullRequestID == "" {
		return nil, ErrBadInput
	}

	prItem, reviewers, err := s.prRepository.GetByID(ctx, req.PullRequestID)
	if err != nil {
		if errors.Is(err, prrepo.ErrPRNotFound) {
			return nil, ErrPullRequestNotFound
		}
		log.Printf("[service][pr] GetByID(merge) failed: %v", err)
		return nil, err
	}

	if prItem.Status == StatusMerged {
		return toServiceModel(prItem, reviewers), nil
	}

	now := time.Now().UTC()
	prItem.Status = StatusMerged
	prItem.MergedAt = &now

	updated, updatedReviewers, err := s.prRepository.Update(ctx, prItem, reviewers)
	if err != nil {
		if errors.Is(err, prrepo.ErrPRNotFound) {
			return nil, ErrPullRequestNotFound
		}
		log.Printf("[service][pr] Update(merge) failed: %v", err)
		return nil, err
	}

	return toServiceModel(updated, updatedReviewers), nil
}

func (s *prService) Reassign(ctx context.Context, req model.ReassignPullRequestServiceRequest) (*model.PullRequestService, string, error) {
	if req.PullRequestID == "" || req.OldUserID == "" {
		return nil, "", ErrBadInput
	}

	prItem, reviewers, err := s.prRepository.GetByID(ctx, req.PullRequestID)
	if err != nil {
		if errors.Is(err, prrepo.ErrPRNotFound) {
			return nil, "", ErrPullRequestNotFound
		}
		log.Printf("[service][pr] GetByID(reassign) failed: %v", err)
		return nil, "", err
	}

	if prItem.Status == StatusMerged {
		return nil, "", ErrPullRequestMerged
	}

	reviewerIdx := -1
	for i, rid := range reviewers {
		if rid == req.OldUserID {
			reviewerIdx = i
			break
		}
	}

	if reviewerIdx == -1 {
		return nil, "", ErrReviewerNotAssigned
	}

	reviewerUser, err := s.userService.GetUser(ctx, req.OldUserID)
	if err != nil {
		if errors.Is(err, userservice.ErrNotFound) {
			return nil, "", ErrReviewerNotFound
		}
		if errors.Is(err, userservice.ErrBadInput) {
			return nil, "", ErrBadInput
		}
		log.Printf("[service][pr] GetByID(reviewer) failed: %v", err)
		return nil, "", err
	}

	if reviewerUser.TeamName == "" {
		return nil, "", ErrNoCandidate
	}

	teamMembers, err := s.userService.ListTeamMembers(ctx, reviewerUser.TeamName)
	if err != nil {
		log.Printf("[service][pr] ListByTeam(reassign) failed: %v", err)
		return nil, "", err
	}

	assigned := make(map[string]struct{}, len(reviewers))
	for _, rid := range reviewers {
		assigned[rid] = struct{}{}
	}
	assigned[prItem.AuthorID] = struct{}{}

	var candidates []string
	for _, member := range teamMembers {
		if !member.IsActive || member.UserID == reviewerUser.UserID {
			continue
		}
		if _, exists := assigned[member.UserID]; exists {
			continue
		}
		candidates = append(candidates, member.UserID)
	}

	if len(candidates) == 0 {
		return nil, "", ErrNoCandidate
	}

	if len(candidates) > 1 {
		random.Shuffle(candidates)
	}

	replacement := candidates[0]

	nextReviewers := make([]string, len(reviewers))
	copy(nextReviewers, reviewers)
	nextReviewers[reviewerIdx] = replacement

	updated, updatedReviewers, err := s.prRepository.Update(ctx, prItem, nextReviewers)
	if err != nil {
		if errors.Is(err, prrepo.ErrPRNotFound) {
			return nil, "", ErrPullRequestNotFound
		}
		log.Printf("[service][pr] Update(reassign) failed: %v", err)
		return nil, "", err
	}

	return toServiceModel(updated, updatedReviewers), replacement, nil
}

func (s *prService) ListByReviewer(ctx context.Context, reviewerID string) ([]model.PullRequestShortService, error) {
	if reviewerID == "" {
		return nil, ErrBadInput
	}

	prs, err := s.prRepository.ListByReviewer(ctx, reviewerID)
	if err != nil {
		log.Printf("[service][pr] ListByReviewer failed: %v", err)
		return nil, err
	}

	result := make([]model.PullRequestShortService, 0, len(prs))
	for _, prItem := range prs {
		result = append(result, model.PullRequestShortService{
			PullRequestID:   prItem.ID,
			PullRequestName: prItem.Name,
			AuthorID:        prItem.AuthorID,
			Status:          prItem.Status,
		})
	}

	return result, nil
}

func (s *prService) ReviewerStats(ctx context.Context, req model.ReviewerStatsRequest) ([]model.ReviewerStatService, error) {
	var normalizedStatus *string
	if req.Status != nil && *req.Status != "" {
		status := strings.ToUpper(*req.Status)
		if status != StatusOpen && status != StatusMerged {
			return nil, ErrBadInput
		}
		normalizedStatus = &status
	}

	stats, err := s.prRepository.ListReviewerStats(ctx, normalizedStatus)
	if err != nil {
		log.Printf("[service][pr] ListReviewerStats failed: %v", err)
		return nil, err
	}

	result := make([]model.ReviewerStatService, 0, len(stats))
	for _, stat := range stats {
		result = append(result, model.ReviewerStatService{
			UserID:        stat.UserID,
			AssignedCount: stat.AssignedCount,
			StatusFilter:  normalizedStatus,
		})
	}

	return result, nil
}

func (s *prService) ReassignForBulkDeactivate(ctx context.Context, teamName string, userIDs []string) ([]model.PullRequestService, error) {
	if teamName == "" || len(userIDs) == 0 {
		return nil, ErrBadInput
	}

	prs, err := s.prRepository.ListOpenPRsByReviewers(ctx, userIDs)
	if err != nil {
		log.Printf("[service][pr] ListOpenPRsByReviewers failed: %v", err)
		return nil, err
	}

	if len(prs) == 0 {
		return nil, nil
	}

	teamMembers, err := s.userService.ListTeamMembers(ctx, teamName)
	if err != nil {
		log.Printf("[service][pr] ListTeamMembers for bulk deactivate failed: %v", err)
		return nil, err
	}

	activeCandidates := make([]string, 0, len(teamMembers))
	for _, member := range teamMembers {
		if !member.IsActive {
			continue
		}
		activeCandidates = append(activeCandidates, member.UserID)
	}

	if len(activeCandidates) == 0 {
		return nil, ErrNoCandidate
	}

	reviewerSet := make(map[string]struct{}, len(userIDs))
	for _, id := range userIDs {
		reviewerSet[id] = struct{}{}
	}

	var result []model.PullRequestService
	for _, prItem := range prs {
		current := make([]string, 0, len(prItem.Reviewers))
		for _, reviewer := range prItem.Reviewers {
			if _, banned := reviewerSet[reviewer]; !banned {
				current = append(current, reviewer)
			}
		}

		if len(current) >= 2 {
			continue
		}

		needed := 2 - len(current)
		candidates := make([]string, 0, len(activeCandidates))
		assigned := make(map[string]struct{}, len(current))
		for _, r := range current {
			assigned[r] = struct{}{}
		}

		for _, candidate := range activeCandidates {
			if _, banned := reviewerSet[candidate]; banned {
				continue
			}
			if _, already := assigned[candidate]; already {
				continue
			}
			candidates = append(candidates, candidate)
		}

		if len(candidates) == 0 {
			return nil, ErrNoCandidate
		}

		random.Shuffle(candidates)
		if len(candidates) < needed {
			needed = len(candidates)
		}
		current = append(current, candidates[:needed]...)

		prDB := model.PullRequestDB{
			ID:       prItem.ID,
			Name:     prItem.Name,
			AuthorID: prItem.AuthorID,
			Status:   prItem.Status,
		}

		updated, reviewers, err := s.prRepository.Update(ctx, prDB, current)
		if err != nil {
			return nil, err
		}

		result = append(result, *toServiceModel(updated, reviewers))
	}

	return result, nil
}

func toServiceModel(prItem model.PullRequestDB, reviewers []string) *model.PullRequestService {
	var assigned []string
	if len(reviewers) > 0 {
		assigned = append(assigned, reviewers...)
	} else {
		assigned = []string{}
	}

	return &model.PullRequestService{
		PullRequestID:     prItem.ID,
		PullRequestName:   prItem.Name,
		AuthorID:          prItem.AuthorID,
		Status:            prItem.Status,
		AssignedReviewers: assigned,
		CreatedAt:         prItem.CreatedAt,
		MergedAt:          prItem.MergedAt,
	}
}
