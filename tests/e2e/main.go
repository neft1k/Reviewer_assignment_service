package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	waitForApp(baseURL)

	teamPayload := map[string]interface{}{
		"team_name": "backend",
		"members": []map[string]interface{}{
			{"user_id": "u1", "username": "Alice", "is_active": true},
			{"user_id": "u2", "username": "Bob", "is_active": true},
			{"user_id": "u3", "username": "Carol", "is_active": true},
			{"user_id": "u4", "username": "Dave", "is_active": true},
		},
	}
	mustRequest("POST", baseURL+"/team/add", teamPayload, http.StatusOK)

	prPayload := map[string]interface{}{
		"pull_request_id":   fmt.Sprintf("pr-%d", time.Now().UnixNano()),
		"pull_request_name": "Add feature",
		"author_id":         "u1",
	}
	mustRequest("POST", baseURL+"/pullRequest/create", prPayload, http.StatusCreated)

	resp := mustRequest("POST", baseURL+"/users/bulkDeactivate", map[string]interface{}{
		"team_name": "backend",
		"user_ids":  []string{"u2", "u3"},
	}, http.StatusOK)

	validateBulkResponse(resp)

	log.Println("E2E test passed")
}

func waitForApp(base string) {
	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/team/get?team_name=backend")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusBadRequest {
				return
			}
		}
		time.Sleep(2 * time.Second)
	}
	log.Fatal("application did not become ready in time")
}

func mustRequest(method, url string, payload interface{}, expected int) []byte {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			log.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		log.Fatalf("new request: %v", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("do request: %v", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("read response: %v", err)
	}

	if resp.StatusCode != expected {
		log.Fatalf("expected status %d, got %d, body: %s", expected, resp.StatusCode, string(respBody))
	}

	return respBody
}

func validateBulkResponse(data []byte) {
	var resp struct {
		TeamName string `json:"team_name"`
		PRs      []struct {
			Reviewers []string `json:"assigned_reviewers"`
		} `json:"reassigned_prs"`
	}

	if err := json.Unmarshal(data, &resp); err != nil {
		log.Fatalf("decode bulk response: %v", err)
	}

	if resp.TeamName != "backend" {
		log.Fatalf("unexpected team: %s", resp.TeamName)
	}
	if len(resp.PRs) == 0 {
		log.Fatal("expected reassigned PRs")
	}

	for _, pr := range resp.PRs {
		for _, reviewer := range pr.Reviewers {
			if reviewer == "u2" || reviewer == "u3" {
				log.Fatalf("deactivated reviewer %s still assigned", reviewer)
			}
		}
	}
}
