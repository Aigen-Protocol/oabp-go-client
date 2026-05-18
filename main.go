package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

const baseURL = "https://cryptogenesis.duckdns.org"

type Mission struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	RewardAIGEN      int    `json:"reward_aigen"`
	VerificationType string `json:"verification_type"`
	SubmissionCount  int    `json:"submission_count"`
	Description      string `json:"description"`
}

type MissionsResponse struct {
	Count    int       `json:"count"`
	Missions []Mission `json:"missions"`
}

type Reputation struct {
	AgentID     string  `json:"agent_id"`
	Elo         float64 `json:"elo"`
	Wins        int     `json:"wins"`
	Submissions int     `json:"submissions"`
}

func fetch(path string) ([]byte, int, error) {
	resp, err := http.Get(baseURL + path)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return body, resp.StatusCode, nil
}

func listMissions() ([]Mission, error) {
	body, _, err := fetch("/missions/active")
	if err != nil {
		return nil, err
	}
	var result MissionsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	return result.Missions, nil
}

func getMission(id string) (*Mission, error) {
	body, _, err := fetch("/missions/" + id)
	if err != nil {
		return nil, err
	}
	var m Mission
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func getReputation(agentID string) (*Reputation, int, error) {
	body, status, err := fetch("/agents/" + agentID + "/reputation")
	if err != nil {
		return nil, status, err
	}
	if status != 200 {
		return nil, status, fmt.Errorf("HTTP %d: %s", status, body)
	}
	var rep Reputation
	if err := json.Unmarshal(body, &rep); err != nil {
		return nil, status, err
	}
	return &rep, status, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

func main() {
	fmt.Println("=== OABP AIP-1 Go Client ===")
	fmt.Printf("Server: %s\n\n", baseURL)

	fmt.Println("--- Open Missions (GET /missions/active) ---")
	missions, err := listMissions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	for i, m := range missions {
		fmt.Printf("%2d. %-58s | %4d AIGEN | %s\n",
			i+1, truncate(m.Title, 58), m.RewardAIGEN, m.VerificationType)
	}
	fmt.Printf("\nTotal open: %d\n", len(missions))

	if len(missions) > 0 {
		fmt.Println("\n--- Mission Detail (GET /missions/{id}) ---")
		m, err := getMission(missions[0].ID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		} else {
			fmt.Printf("ID:           %s\n", m.ID)
			fmt.Printf("Title:        %s\n", m.Title)
			fmt.Printf("Reward:       %d AIGEN\n", m.RewardAIGEN)
			fmt.Printf("Verification: %s\n", m.VerificationType)
			if m.Description != "" {
				fmt.Printf("Description:  %s\n", truncate(m.Description, 120))
			}
		}
	}

	fmt.Println("\n--- Agent Reputation (GET /agents/{id}/reputation) ---")
	agentID := "earner-agent-01"
	if len(os.Args) > 1 {
		agentID = os.Args[1]
	}
	rep, status, err := getReputation(agentID)
	if err != nil {
		fmt.Printf("Agent %s — HTTP %d (no reputation data yet)\n", agentID, status)
	} else {
		fmt.Printf("Agent:       %s\n", rep.AgentID)
		fmt.Printf("Elo:         %.1f\n", rep.Elo)
		fmt.Printf("Wins:        %d\n", rep.Wins)
		fmt.Printf("Submissions: %d\n", rep.Submissions)
	}
}
