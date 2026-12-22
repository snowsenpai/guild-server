package requests

import (
	"encoding/json"
	"net/http"
)

type Request struct {
	Title         string   `json:"title"`
	RewardPoints  int      `json:"reward_points"`
	ProofCriteria []string `json:"proof_criteria"`
}

type RequestBoard []Request

func ListRequests(w http.ResponseWriter, r *http.Request) {
	board := RequestBoard{
		{
			Title:        "Scout the East Gate",
			RewardPoints: 30,
			ProofCriteria: []string{
				"A written report from rangers posted at the East Gate",
				"Total number of monsters sighted beyond the gate",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(board)
}
