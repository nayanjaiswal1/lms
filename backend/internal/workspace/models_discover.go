package workspace

import "time"

type DiscoverProject struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	Summary          string     `json:"summary"`
	Skills           []string   `json:"skills"`
	TeamSizeMin      int        `json:"team_size_min"`
	TeamSizeMax      int        `json:"team_size_max"`
	InterestDeadline *time.Time `json:"interest_deadline"`
	HasApplied       bool       `json:"has_applied"`
	CreatedAt        time.Time  `json:"created_at"`
}

type MyInterest struct {
	ID             string    `json:"id"`
	WorkspaceID    string    `json:"workspace_id"`
	WorkspaceTitle string    `json:"workspace_title"`
	WorkspaceState string    `json:"workspace_status"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

const DiscoverSummaryLen = 300

const MyInterestsMax = 200
