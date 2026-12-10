package mcpconnect

import (
	"context"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/calendar"
)

// calendar tools of the AI connector; assembled into tools in tools.go.
var calendarTools = []mcpTool{
	{
		Name:        "list_calendar_events",
		Description: "Events between from and to (RFC3339), each with id, kind, status, company and round; kind keeps one kind.",
		Scope:       ScopeCalendarManage,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"from": map[string]any{"type": "string", "description": "RFC3339 start of range, e.g. 2026-08-01T00:00:00Z"},
				"to":   map[string]any{"type": "string", "description": "RFC3339 end of range, e.g. 2026-08-31T23:59:59Z"},
				"kind": map[string]any{"type": "string", "description": "Optional filter, one of: interview, deadline, study, other."},
			},
			"required": []string{"from", "to"},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			from, err := argTime(args, "from")
			if err != nil {
				return nil, err
			}
			to, err := argTime(args, "to")
			if err != nil {
				return nil, err
			}
			kind := ""
			if v := optString(args, "kind"); v != nil {
				kind = *v
			}
			if kind != "" && !calendar.IsValidKind(kind) {
				return nil, fmt.Errorf("kind must be one of interview, deadline, study, other")
			}
			events, err := rt.calendarSvc.ListRange(ctx, id.OrgID, id.UserID, from, to)
			if err != nil || kind == "" {
				return events, err
			}
			kept := make([]calendar.Event, 0, len(events))
			for _, e := range events {
				if e.Kind == kind {
					kept = append(kept, e)
				}
			}
			return kept, nil
		},
	},
	{
		Name:        "get_timeline",
		Description: "Compact daily feed of interviews, deadlines and study events (with status), due revisions and recent notebook/attempt activity, oldest first and token-capped. Defaults to the last 7 and next 14 days; kind keeps one kind of calendar event.",
		Scope:       ScopeCalendarManage,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"from": map[string]any{"type": "string", "description": "Optional RFC3339 start, e.g. 2026-08-01T00:00:00Z"},
				"to":   map[string]any{"type": "string", "description": "Optional RFC3339 end"},
				"kind": map[string]any{"type": "string", "description": "Optional calendar-event kind: interview, deadline, study, other."},
			},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			var from, to time.Time
			var err error
			if optString(args, "from") != nil {
				if from, err = argTime(args, "from"); err != nil {
					return nil, err
				}
			}
			if optString(args, "to") != nil {
				if to, err = argTime(args, "to"); err != nil {
					return nil, err
				}
			}
			kind := ""
			if v := optString(args, "kind"); v != nil {
				kind = *v
			}
			return rt.timeline.Get(ctx, id.OrgID, id.UserID, from, to, kind)
		},
	},
	{
		Name:        "save_calendar_event",
		Description: "Create or update an event on the student's calendar (e.g. a study reminder, deadline or interview). Without event_id a new event is created; with event_id that existing event the student owns or can edit is updated (for a recurring event, the whole series; event_type is ignored on update).",
		Scope:       ScopeCalendarManage,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"event_id":   map[string]any{"type": "string", "description": "Omit to create; set to update that event."},
				"title":      map[string]any{"type": "string"},
				"starts_at":  map[string]any{"type": "string", "description": "RFC3339 timestamp"},
				"ends_at":    map[string]any{"type": "string", "description": "Optional RFC3339 timestamp"},
				"notes":      map[string]any{"type": "string"},
				"event_type": map[string]any{"type": "string", "description": "Create only. One of: custom, task, deadline. Defaults to custom."},
				"priority":   map[string]any{"type": "string", "description": "Task priority, one of: low, medium, high, urgent. Only meaningful when event_type is task."},
				"kind":       map[string]any{"type": "string", "description": "One of: interview, deadline, study, other. Defaults to other."},
				"status":     map[string]any{"type": "string", "description": "One of: scheduled, done, passed, rejected, offer, cancelled. Defaults to scheduled; set the outcome after an interview. Cancel with the delete tool; a recurring event cannot take an outcome."},
				"company":    map[string]any{"type": "string", "description": "Company or organisation, max 120 characters (interviews)."},
				"round":      map[string]any{"type": "string", "description": "Interview round, e.g. 'phone screen' or 'system design', max 120 characters."},
			},
			"required": []string{"title", "starts_at"},
		},
		TargetType: "calendar_event",

		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			eventID := optString(args, "event_id")
			if eventID == nil || *eventID == "" {
				return nil, nil
			}
			current, _, _, err := rt.calendarSvc.GetEvent(ctx, id.OrgID, *eventID, id.UserID)
			return current, err
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			title, err := argString(args, "title")
			if err != nil {
				return nil, err
			}
			startsAt, err := argTime(args, "starts_at")
			if err != nil {
				return nil, err
			}
			endsAt, err := optTime(args, "ends_at")
			if err != nil {
				return nil, err
			}
			if eventID := optString(args, "event_id"); eventID != nil && *eventID != "" {
				current, _, _, err := rt.calendarSvc.GetEvent(ctx, id.OrgID, *eventID, id.UserID)
				if err != nil {
					return nil, err
				}
				patch := current
				patch.Title = title
				patch.StartsAt = startsAt
				patch.EndsAt = endsAt
				if notes := optString(args, "notes"); notes != nil {
					patch.Notes = notes
				}
				if priority := optString(args, "priority"); priority != nil {
					patch.Priority = priority
				}
				applyTimelineFields(&patch, args)
				return rt.calendarSvc.UpdateEvent(ctx, id.OrgID, *eventID, id.UserID, calendar.ScopeSeries, nil, patch)
			}
			eventType := calendar.EventTypeCustom
			if v, ok := args["event_type"].(string); ok && v != "" {
				eventType = v
			}
			created := calendar.Event{
				OrgID:     id.OrgID,
				CreatedBy: id.UserID,
				EventType: eventType,
				Title:     title,
				Notes:     optString(args, "notes"),
				StartsAt:  startsAt,
				EndsAt:    endsAt,
				Priority:  optString(args, "priority"),
			}
			applyTimelineFields(&created, args)
			return rt.calendarSvc.CreateEvent(ctx, created, nil)
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if entry.BeforeState == nil {
				return rt.calendarSvc.DeleteEvent(ctx, id.OrgID, entry.TargetID, id.UserID, calendar.ScopeSeries, nil)
			}
			var before calendar.Event
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.calendarSvc.UpdateEvent(ctx, id.OrgID, entry.TargetID, id.UserID, calendar.ScopeSeries, nil, before)
			return err
		},
	},
	{
		Name:        "delete_calendar_event",
		Destructive: true,
		Description: "A calendar event the student owns or can edit; for a recurring event the whole series.",
		Scope:       ScopeCalendarManage,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"event_id": map[string]any{"type": "string"}},
			"required":   []string{"event_id"},
		},
		TargetType: "calendar_event",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			eventID, err := argString(args, "event_id")
			if err != nil {
				return nil, err
			}
			current, _, _, err := rt.calendarSvc.GetEvent(ctx, id.OrgID, eventID, id.UserID)
			return current, err
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			eventID, err := argString(args, "event_id")
			if err != nil {
				return nil, err
			}
			if err := rt.calendarSvc.DeleteEvent(ctx, id.OrgID, eventID, id.UserID, calendar.ScopeSeries, nil); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": true}, nil
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			_, err := rt.calendarSvc.RestoreEvent(ctx, id.OrgID, entry.TargetID, id.UserID)
			return err
		},
	},
}
