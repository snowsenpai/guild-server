package requests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListShowsPostedRequests(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/requests", nil)
	rec := httptest.NewRecorder()

	ListRequests(rec, req)

	var board []struct {
		Title         string   `json:"title"`
		RewardPoints  int      `json:"reward_points"`
		ProofCriteria []string `json:"proof_criteria"`
	}

	if err := json.NewDecoder(rec.Body).Decode(&board); err != nil {
		t.Fatalf("decode request board: %v (body %q)", err, rec.Body.String())
	}
	if len(board) != 1 {
		t.Fatalf("got %d requests, want 1", len(board))
	}
	if got, want := board[0].Title, "Scout the East Gate"; got != want {
		t.Errorf("got title %q, want %q", got, want)
	}
	if got, want := board[0].RewardPoints, 30; got != want {
		t.Errorf("got reward points %d, want %d", got, want)
	}
	if len(board[0].ProofCriteria) < 2 {
		t.Fatalf("got %d proof criteria, want at least 2", len(board[0].ProofCriteria))
	}
	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("got Content-Type %q, want %q", rec.Header().Get("Content-Type"), "application/json")
	}
}
