package tasks

import "testing"

func TestApplyPatchScheduledStart(t *testing.T) {
	var task Task

	iso := "2026-07-09T09:00:00Z"
	applyPatch(&task, TaskPatch{ScheduledStart: &iso})
	if task.scheduledStart == nil {
		t.Fatal("expected scheduledStart to be set")
	}
	if got := task.scheduledStart.Format("2006-01-02T15:04:05Z"); got != iso {
		t.Fatalf("expected scheduledStart %q, got %q", iso, got)
	}

	if task.ScheduledStart != iso {
		t.Fatalf("expected exported ScheduledStart %q, got %q", iso, task.ScheduledStart)
	}

	applyPatch(&task, TaskPatch{})
	if task.scheduledStart == nil {
		t.Fatal("expected nil patch field to leave scheduledStart unchanged")
	}

	empty := ""
	applyPatch(&task, TaskPatch{ScheduledStart: &empty})
	if task.scheduledStart != nil {
		t.Fatal("expected scheduledStart to be cleared")
	}
	if task.ScheduledStart != "" {
		t.Fatal("expected exported ScheduledStart to be cleared")
	}
}
