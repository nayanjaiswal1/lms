package mcpconnect

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/habit"
)

func TestActionLogKeepsArgumentsForRevert(t *testing.T) {
	f := newPermFixture(t)
	ctx := context.Background()
	f.rt.habitSvc = habit.NewService(habit.NewRepo(f.pool))
	id := allScopesIdentity(f.orgID, f.users["member"])
	id.ConnectionID = uuid.NewString()

	h, err := f.rt.habitSvc.Create(ctx, id.UserID, habit.CreateRequest{Name: "Read", Cadence: "daily"})
	if err != nil {
		t.Fatalf("create habit: %v", err)
	}
	period := time.Now().UTC().Format("2006-01-02")
	check := map[string]any{"op": "habit_check", "args": map[string]any{"habit_id": h.ID, "period": period}}
	if _, err := f.rt.callTool(ctx, id, "apply", map[string]any{"ops": []any{check, check}}); err != nil {
		t.Fatalf("check habit: %v", err)
	}

	listed, err := f.rt.repo.ListActionLog(ctx, id.UserID, time.Time{}, "", 10)
	if err != nil || len(listed) != 1 {
		t.Fatalf("action log = %v, %v", listed, err)
	}
	entry, err := f.rt.repo.GetActionLogEntry(ctx, id.UserID, listed[0].ID)
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	if got, _ := entryArgString(entry, "habit_id"); got != h.ID {
		t.Fatalf("logged args = %v, want habit_id %s", entry.Args, h.ID)
	}
	tool, _ := findTool(entry.ToolName)
	if err := tool.Revert(ctx, f.rt, id, entry); err != nil {
		t.Fatalf("revert %s: %v", entry.ToolName, err)
	}
	if _, err := f.rt.habitSvc.GetCompletion(ctx, id.UserID, h.ID, period); !errors.Is(err, habit.ErrNotFound) {
		t.Errorf("completion after revert: err = %v, want ErrNotFound", err)
	}
}
