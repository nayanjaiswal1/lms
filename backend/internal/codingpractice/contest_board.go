package codingpractice

import (
	"cmp"
	"slices"
	"time"
)

const (
	scoringICPC   = "icpc"
	scoringPoints = "points"

	wrongAttemptPenaltyMinutes = 20
)

type boardAttempt struct {
	userID, problemID, status string
	at                        time.Time
}

type boardUser struct{ id, name string }

type BoardCell struct {
	ProblemID string `json:"problem_id"`
	Solved    bool   `json:"solved"`
	Attempts  int    `json:"attempts"`
	Minute    *int   `json:"minute,omitempty"`
}

type BoardRow struct {
	Rank           int         `json:"rank"`
	UserID         string      `json:"user_id"`
	Name           string      `json:"name"`
	Solved         int         `json:"solved"`
	Score          int         `json:"score"`
	PenaltyMinutes int         `json:"penalty_minutes"`
	LastAcceptedAt *time.Time  `json:"last_accepted_at,omitempty"`
	Cells          []BoardCell `json:"cells"`
}

func buildBoard(startsAt time.Time, scoring string, problemIDs []string, points map[string]int, users []boardUser, attempts []boardAttempt) []BoardRow {
	slices.SortStableFunc(attempts, func(a, b boardAttempt) int { return a.at.Compare(b.at) })
	type cellState struct {
		wrong    int
		solvedAt *time.Time
	}
	state := map[[2]string]*cellState{}
	for _, a := range attempts {
		key := [2]string{a.userID, a.problemID}
		st := state[key]
		if st == nil {
			st = &cellState{}
			state[key] = st
		}
		switch {
		case st.solvedAt != nil, a.status == statusCompileError:
		case a.status == statusAccepted:
			at := a.at
			st.solvedAt = &at
		default:
			st.wrong++
		}
	}

	rows := make([]BoardRow, 0, len(users))
	for _, u := range users {
		row := BoardRow{UserID: u.id, Name: u.name, Cells: make([]BoardCell, 0, len(problemIDs))}
		for _, pid := range problemIDs {
			cell := BoardCell{ProblemID: pid}
			if st := state[[2]string{u.id, pid}]; st != nil {
				cell.Attempts = st.wrong
				if st.solvedAt != nil {
					minute := max(int(st.solvedAt.Sub(startsAt)/time.Minute), 0)
					cell.Solved, cell.Minute, cell.Attempts = true, &minute, st.wrong+1
					row.Solved++
					row.Score += points[pid]
					row.PenaltyMinutes += minute + wrongAttemptPenaltyMinutes*st.wrong
					if row.LastAcceptedAt == nil || st.solvedAt.After(*row.LastAcceptedAt) {
						row.LastAcceptedAt = st.solvedAt
					}
				}
			}
			row.Cells = append(row.Cells, cell)
		}
		rows = append(rows, row)
	}

	tie := func(a, b BoardRow) int {
		if scoring == scoringPoints {
			return cmp.Or(cmp.Compare(b.Score, a.Score), compareLastAccepted(a.LastAcceptedAt, b.LastAcceptedAt))
		}
		return cmp.Or(cmp.Compare(b.Solved, a.Solved), cmp.Compare(a.PenaltyMinutes, b.PenaltyMinutes))
	}
	slices.SortStableFunc(rows, func(a, b BoardRow) int {
		return cmp.Or(tie(a, b), cmp.Compare(a.Name, b.Name), cmp.Compare(a.UserID, b.UserID))
	})
	for i := range rows {
		if i > 0 && tie(rows[i-1], rows[i]) == 0 {
			rows[i].Rank = rows[i-1].Rank
		} else {
			rows[i].Rank = i + 1
		}
	}
	return rows
}

func compareLastAccepted(a, b *time.Time) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	default:
		return a.Compare(*b)
	}
}
