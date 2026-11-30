package mcpconnect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/interviewprep"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/mistakes"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/systemdesign"
	"github.com/mindforge/backend/internal/usertz"
	"github.com/mindforge/backend/internal/wiki"
)

// confirmArg is the boolean argument a caller sets to run a Destructive tool.
const confirmArg = "confirm"

var (
	errMissingScope      = errors.New("mcpconnect: connection is missing a required scope")
	errMissingPermission = errors.New("mcpconnect: your role in this organization does not allow this tool")
	errNotOrgMember      = errors.New("mcpconnect: not an active member of this org")
	errFeatureDisabled   = errors.New("mcpconnect: this feature is turned off for your organization")
	// errConfirmationRequired text is read by the model: it must say what to do next.
	errConfirmationRequired = errors.New("mcpconnect: this tool permanently deletes data. Ask the user to confirm, then call it again with \"confirm\": true")
)

// permActiveMember is the Permission of a tool whose REST equivalent is open
// to every active org member (learner course routes, calendar, habits).
const permActiveMember = "active_member"

// mcpTool bundles a tool's MCP-facing definition with its handler, so
// tools/list and tools/call always agree on name/schema/required-scope in one
// place instead of two definitions drifting apart.
type mcpTool struct {
	Name        string
	Description string
	Scope       string
	// Permission is the permission code the caller must hold in the
	// connection's org — the same code that gates this tool's REST
	// equivalent, so a tool is never reachable over MCP when its REST route
	// would 403. permActiveMember marks tools whose REST equivalent has no
	// permission gate (any active member). An empty value is a registration
	// bug and is denied (see toolPermitted).
	Permission string
	// Feature, when set, is the feature flag gating this tool; otherwise the
	// scope's flag (scopeFeature) applies.
	Feature string
	// Destructive tools delete or clear user data: callTool refuses them until
	// the caller re-sends the call with confirm=true, so a model can't wipe
	// data without surfacing it to the user first.
	Destructive bool
	InputSchema map[string]any
	Call        func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error)
	// TargetType labels the kind of thing this tool acts on, for the action
	// log's display — "" for tools with no single target (list/get-context).
	TargetType string
	// BeforeState captures the pre-call snapshot a Revert will restore. nil
	// for read-only tools (nothing to revert) and create-type tools (nothing
	// existed before).
	BeforeState func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error)
	// Revert undoes a previously-applied call of this tool using its logged
	// before/after snapshots. nil means the tool is not revertible (every
	// read-only tool, plus any mutation whose undo would touch state outside
	// the caller's control — see propose_module_to_org_course once approved).
	Revert func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error
}

func argString(args map[string]any, key string) (string, error) {
	v, ok := args[key].(string)
	if !ok || v == "" {
		return "", fmt.Errorf("missing required argument %q", key)
	}
	return v, nil
}

// optString returns args[key] as a *string, nil if absent/empty — for
// optional patch-style fields (notes, event_type overrides).
func optString(args map[string]any, key string) *string {
	v, ok := args[key].(string)
	if !ok || v == "" {
		return nil
	}
	return &v
}

// applyTimelineFields copies the optional kind/status/company/round args onto
// e; enum validation happens in calendar.Service at the boundary.
func applyTimelineFields(e *calendar.Event, args map[string]any) {
	if v := optString(args, "kind"); v != nil {
		e.Kind = *v
	}
	if v := optString(args, "status"); v != nil {
		e.Status = *v
	}
	if v := optString(args, "company"); v != nil {
		e.Company = v
	}
	if v := optString(args, "round"); v != nil {
		e.Round = v
	}
}

// argTime parses a required RFC3339 timestamp argument (e.g. "2026-08-01T15:00:00Z").
func argTime(args map[string]any, key string) (time.Time, error) {
	raw, err := argString(args, key)
	if err != nil {
		return time.Time{}, fmt.Errorf("mcpconnect.argTime: %w", err)
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("%q must be an RFC3339 timestamp (e.g. 2026-08-01T15:00:00Z): %w", key, err)
	}
	return t, nil
}

// optTime parses an optional RFC3339 timestamp argument, nil if absent/empty.
func optTime(args map[string]any, key string) (*time.Time, error) {
	raw, ok := args[key].(string)
	if !ok || raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, fmt.Errorf("%q must be an RFC3339 timestamp (e.g. 2026-08-01T15:00:00Z): %w", key, err)
	}
	return &t, nil
}

// argScene decodes args[key] (a JSON-RPC object) into a systemdesign.Scene —
// the MCP wire format for a scene arg is already the same shape Scene
// marshals to, so round-tripping through json is simpler than hand-mapping
// each field.
func argScene(args map[string]any, key string) (systemdesign.Scene, error) {
	raw, ok := args[key]
	if !ok {
		return systemdesign.Scene{}, fmt.Errorf("missing required argument %q", key)
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return systemdesign.Scene{}, fmt.Errorf("%q: %w", key, err)
	}
	var scene systemdesign.Scene
	if err := json.Unmarshal(b, &scene); err != nil {
		return systemdesign.Scene{}, fmt.Errorf("%q must be an Excalidraw scene object ({\"elements\": [...], \"appState\": {...}}): %w", key, err)
	}
	return scene, nil
}

// argStringSlice reads args[key] as a []string, skipping non-string/empty
// entries — JSON-RPC array arguments decode as []any, so this is the array
// counterpart to argString (e.g. combine_paths' path_ids/exclude_topic_tags).
func argStringSlice(args map[string]any, key string) []string {
	raw, ok := args[key].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// argInt32Slice reads args[key] as a []int32 — the weekdays counterpart to
// argStringSlice (e.g. save_habit's weekdays, Sunday=0..Saturday=6).
func argInt32Slice(args map[string]any, key string) []int32 {
	raw, ok := args[key].([]any)
	if !ok {
		return nil
	}
	out := make([]int32, 0, len(raw))
	for _, v := range raw {
		if n, ok := v.(float64); ok {
			out = append(out, int32(n))
		}
	}
	return out
}

// argIntSlice reads args[key] as a []int (e.g. update_path_settings' revision_intervals),
// erroring if absent or if any element is not a number.
func argIntSlice(args map[string]any, key string) ([]int, error) {
	raw, ok := args[key].([]any)
	if !ok {
		return nil, fmt.Errorf("missing required argument %q", key)
	}
	out := make([]int, 0, len(raw))
	for _, v := range raw {
		n, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("%q must be a list of whole numbers", key)
		}
		out = append(out, int(n))
	}
	return out, nil
}

// requirePathOwner errors unless userID owns pathID — the same ownership
// check every mutating paths HTTP handler (UpdatePath, DeletePath, AddItem,
// UpdateItem, DeleteItem) makes before writing.
func requirePathOwner(ctx context.Context, rt *Router, userID, pathID string) error {
	isOwner, err := rt.pathsRepo.IsOwner(ctx, userID, pathID)
	if err != nil {
		return fmt.Errorf("mcpconnect.requirePathOwner: %w", err)
	}
	if !isOwner {
		return fmt.Errorf("mcpconnect: you don't own this path")
	}
	return nil
}

// requirePathAccess errors unless userID may read pathID's items — either
// it's system-seeded or userID owns/subscribes to it. Mirrors GetPathItems.
func requirePathAccess(ctx context.Context, rt *Router, userID, pathID string) error {
	hasAccess, err := rt.pathsRepo.UserHasAccess(ctx, userID, pathID)
	if err != nil {
		return fmt.Errorf("mcpconnect.requirePathAccess: %w", err)
	}
	if !hasAccess {
		return fmt.Errorf("mcpconnect: you don't have access to this path")
	}
	return nil
}

// entryArgString reads a string field back out of a logged ActionLogEntry's
// Args — which decodes from jsonb as map[string]any, not the original
// map[string]any the tool call received, so this is a plain type assertion
// rather than a second argString-style validator.
func entryArgString(entry ActionLogEntry, key string) (string, bool) {
	m, ok := entry.Args.(map[string]any)
	if !ok {
		return "", false
	}
	v, ok := m[key].(string)
	return v, ok
}

// maxProgressItems caps update_problem_progress's items array, like log_mistake's.
const maxProgressItems = 20

// progressSnapshot is one item's pre-call progress, kept for the revert.
type progressSnapshot struct {
	TopicTag string          `json:"topic_tag"`
	Before   *paths.PathItem `json:"before"` // nil when the caller never touched the item
}

// progressItems returns update_problem_progress's items array, else the call's
// own top-level fields as the single item.
func progressItems(args map[string]any) ([]map[string]any, error) {
	raw, _ := args["items"].([]any)
	if len(raw) == 0 {
		return []map[string]any{args}, nil
	}
	if len(raw) > maxProgressItems {
		return nil, fmt.Errorf("mcpconnect: items takes at most %d entries", maxProgressItems)
	}
	items := make([]map[string]any, len(raw))
	for i, it := range raw {
		m, ok := it.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("items[%d] must be an object", i)
		}
		items[i] = m
	}
	return items, nil
}

// progressBefore snapshots the caller's progress on every item's topic_tag for
// restoreProgressAndNotes.
func progressBefore(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
	items, err := progressItems(args)
	if err != nil {
		return nil, err
	}
	snaps := make([]progressSnapshot, 0, len(items))
	for i, m := range items {
		topicTag, err := argString(m, "topic_tag")
		if err != nil {
			return nil, fmt.Errorf("items[%d]: %w", i, err)
		}
		snap := progressSnapshot{TopicTag: topicTag}
		it, err := rt.pathsRepo.GetProgress(ctx, id.UserID, topicTag)
		switch {
		case errors.Is(err, paths.ErrNotFound):
		case err != nil:
			return nil, err
		default:
			snap.Before = &it
		}
		snaps = append(snaps, snap)
	}
	return snaps, nil
}

// decodeProgressBefore reads the snapshots back; rows logged before batching
// hold the bare item (or nothing) and take their topic_tag from TargetID.
func decodeProgressBefore(entry ActionLogEntry) ([]progressSnapshot, error) {
	if entry.BeforeState == nil {
		return []progressSnapshot{{TopicTag: entry.TargetID}}, nil
	}
	var snaps []progressSnapshot
	if err := decodeBeforeState(entry, &snaps); err == nil {
		return snaps, nil
	}
	var legacy paths.PathItem
	if err := decodeBeforeState(entry, &legacy); err != nil {
		return nil, err
	}
	return []progressSnapshot{{TopicTag: entry.TargetID, Before: &legacy}}, nil
}

// progressPatch parses one update_problem_progress item.
func progressPatch(m map[string]any) (paths.TopicPatch, error) {
	topicTag, err := argString(m, "topic_tag")
	if err != nil {
		return paths.TopicPatch{}, err
	}
	patch := paths.ProgressPatch{}
	if _, ok := m["status"]; ok {
		status, err := argString(m, "status")
		if err != nil {
			return paths.TopicPatch{}, err
		}
		if status != "todo" && status != "done" && status != "revisit" {
			return paths.TopicPatch{}, fmt.Errorf("mcpconnect: status must be one of: todo, done, revisit")
		}
		patch.Status = &status
	}
	if _, ok := m["notes_markdown"]; ok {
		notesMD, err := argString(m, "notes_markdown")
		if err != nil {
			return paths.TopicPatch{}, err
		}
		notes, err := wiki.MarkdownToTipTap(notesMD)
		if err != nil {
			return paths.TopicPatch{}, fmt.Errorf("notes_markdown: %w", err)
		}
		raw := json.RawMessage(notes)
		patch.Notes = &raw
	}
	if _, ok := m["revision_at"]; ok {
		at, err := argTime(m, "revision_at")
		if err != nil {
			return paths.TopicPatch{}, err
		}
		patch.RevisionAt = &at
	}
	if reviewed, _ := m["reviewed"].(bool); reviewed {
		patch.Review = true
		if _, ok := m["reviewed_at"]; ok {
			at, err := argTime(m, "reviewed_at")
			if err != nil {
				return paths.TopicPatch{}, err
			}
			patch.ReviewedAt = &at
		}
	}
	if v, ok := m["starred"].(bool); ok {
		patch.Starred = &v
	}
	if patch.Status == nil && patch.Notes == nil && patch.RevisionAt == nil && !patch.Review && patch.Starred == nil {
		return paths.TopicPatch{}, fmt.Errorf("mcpconnect: pass at least one of status, notes_markdown, revision_at, reviewed, starred")
	}
	if (patch.Status != nil && *patch.Status == "done") || patch.Review {
		if patch.PathID, err = argString(m, "path_id"); err != nil {
			return paths.TopicPatch{}, fmt.Errorf("path_id is required when status is \"done\" or reviewed is true")
		}
	}
	return paths.TopicPatch{TopicTag: topicTag, Patch: patch}, nil
}

// mistakeRequests builds log_mistake's batch: the mistakes array when given,
// else the single top-level mistake. Shared fields apply to every item.
func mistakeRequests(args map[string]any) ([]mistakes.LogRequest, error) {
	shared := mistakes.LogRequest{
		ContextTag:     optString(args, "context_tag"),
		SourceModuleID: optString(args, "source_module_id"),
		PathID:         optString(args, "path_id"),
		Subject:        optString(args, "subject"),
		TopicTag:       optString(args, "topic_tag"),
	}
	items, _ := args["mistakes"].([]any)
	if len(items) == 0 {
		items = []any{args}
	}
	reqs := make([]mistakes.LogRequest, 0, len(items))
	for i, it := range items {
		m, ok := it.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("mistakes[%d] must be an object", i)
		}
		req := shared
		if tag := optString(m, "topic_tag"); tag != nil {
			req.TopicTag = tag // an item's own topic_tag overrides the shared one
		}
		if et := optString(m, "err_type"); et != nil {
			req.ErrType = *et
		}
		for field, dst := range map[string]*string{
			"category": &req.Category, "sub_topic": &req.SubTopic,
			"original_text": &req.OriginalText, "corrected_text": &req.CorrectedText,
		} {
			v, err := argString(m, field)
			if err != nil {
				return nil, fmt.Errorf("mistakes[%d]: %w", i, err)
			}
			*dst = v
		}
		reqs = append(reqs, req)
	}
	return reqs, nil
}

// restoreProgressAndNotes reverts update_problem_progress to its snapshots,
// including the notes and star of items that wrote them. ponytail: one
// transaction per item, so a failed revert can leave a batch half restored.
func restoreProgressAndNotes(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
	snaps, err := decodeProgressBefore(entry)
	if err != nil {
		return err
	}
	logged, _ := entry.Args.(map[string]any)
	items, err := progressItems(logged)
	if err != nil {
		return err
	}
	if len(items) != len(snaps) {
		return fmt.Errorf("mcpconnect: revert: %d snapshots for %d items", len(snaps), len(items))
	}
	for i, snap := range snaps {
		if _, err := rt.pathsRepo.RestoreProgress(ctx, id.UserID, snap.TopicTag, snap.Before); err != nil {
			return err
		}
		if _, wroteNotes := items[i]["notes_markdown"]; wroteNotes {
			notes := json.RawMessage(`{}`)
			if snap.Before != nil && len(snap.Before.Notes) > 0 {
				notes = snap.Before.Notes
			}
			if _, err := rt.pathsRepo.UpsertNotes(ctx, id.UserID, snap.TopicTag, notes); err != nil {
				return err
			}
		}
		if _, wroteStar := items[i]["starred"]; wroteStar {
			if _, err := rt.pathsRepo.SetStarred(ctx, id.UserID, snap.TopicTag, snap.Before != nil && snap.Before.IsStarred); err != nil {
				return err
			}
		}
	}
	return nil
}

// completionBefore snapshots the call's habit period for restoreCompletion; nil when unmarked.
func completionBefore(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
	habitID, err := argString(args, "habit_id")
	if err != nil {
		return nil, err
	}
	period, err := argString(args, "period")
	if err != nil {
		return nil, err
	}
	c, err := rt.habitSvc.GetCompletion(ctx, id.UserID, habitID, period)
	if errors.Is(err, habit.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// restoreCompletion reverts set/clear_habit_completion to its completionBefore snapshot.
func restoreCompletion(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
	habitID, okHabit := entryArgString(entry, "habit_id")
	period, okPeriod := entryArgString(entry, "period")
	if !okHabit || !okPeriod {
		return fmt.Errorf("mcpconnect: revert %s: missing habit_id/period in logged args", entry.ToolName)
	}
	var before *habit.Completion
	if entry.BeforeState != nil {
		before = &habit.Completion{}
		if err := decodeBeforeState(entry, before); err != nil {
			return err
		}
	}
	return rt.habitSvc.RestoreCompletion(ctx, id.UserID, habitID, period, before)
}

var tools = []mcpTool{
	{
		Name:        "list_my_courses",
		Description: "List the courses the connected student is enrolled in.",
		Scope:       ScopeCoursesRead,
		Permission:  permActiveMember,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, _ map[string]any) (any, error) {
			return rt.coursesRepo.AllMyEnrollments(ctx, id.UserID, id.OrgID, false)
		},
	},
	{
		Name:        "get_lesson",
		Description: "Read a lesson module's content (title, body, knowledge checks) the student is enrolled to see.",
		Scope:       ScopeCoursesRead,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"module_id": map[string]any{"type": "string"}},
			"required":   []string{"module_id"},
		},
		TargetType: "course_module",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			return rt.coursesSvc.GetModuleContent(ctx, id.OrgID, id.UserID, moduleID)
		},
	},
	{
		Name:        "get_my_lesson_note",
		Description: "Read the student's personal note for a lesson module, if they have one.",
		Scope:       ScopeNotesWrite,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"module_id": map[string]any{"type": "string"}},
			"required":   []string{"module_id"},
		},
		TargetType: "course_module",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			note, err := rt.coursesSvc.GetMyLessonNote(ctx, id.OrgID, id.UserID, moduleID)
			if errors.Is(err, courses.ErrNotFound) {
				return map[string]any{"content": nil}, nil
			}
			return note, err
		},
	},
	{
		Name:        "save_my_lesson_note",
		Description: "Write or replace the student's personal note for a lesson module — use this when the student asks you to save an explanation or summary to their notes.",
		Scope:       ScopeNotesWrite,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"module_id": map[string]any{"type": "string"},
				"content":   map[string]any{"type": "string", "description": "The full note text to save, replacing any previous note for this module."},
			},
			"required": []string{"module_id", "content"},
		},
		TargetType: "course_module",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			note, err := rt.coursesSvc.GetMyLessonNote(ctx, id.OrgID, id.UserID, moduleID)
			if errors.Is(err, courses.ErrNotFound) {
				return nil, nil
			}
			return note, err
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			content, err := argString(args, "content")
			if err != nil {
				return nil, err
			}
			return rt.coursesSvc.SaveLessonNote(ctx, id.OrgID, id.UserID, moduleID, content, "ai")
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if entry.BeforeState == nil {
				return rt.coursesRepo.DeleteLessonNote(ctx, id.OrgID, id.UserID, entry.TargetID)
			}
			var before courses.LessonNote
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.coursesSvc.SaveLessonNote(ctx, id.OrgID, id.UserID, entry.TargetID, before.Content, before.Source)
			return err
		},
	},
	{
		Name:        "log_understanding",
		Description: "Record what the student said they understood or struggled with about a lesson — use this after helping them work through a concept, so MindForge can weight it into their revision plan.",
		Scope:       ScopeSignals,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"module_id": map[string]any{"type": "string"},
				"summary":   map[string]any{"type": "string", "description": "A short summary, in the student's own terms where possible, of what they now understand or where they're still stuck."},
			},
			"required": []string{"module_id", "summary"},
		},
		TargetType: "course_module",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			ref, err := rt.coursesSvc.GetMyReflection(ctx, id.OrgID, id.UserID, moduleID)
			if errors.Is(err, courses.ErrNotFound) {
				return nil, nil
			}
			return ref, err
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			summary, err := argString(args, "summary")
			if err != nil {
				return nil, err
			}
			return rt.coursesSvc.LogUnderstanding(ctx, id.OrgID, id.UserID, moduleID, summary)
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if entry.BeforeState == nil {
				return rt.coursesRepo.DeleteReflection(ctx, id.OrgID, id.UserID, entry.TargetID)
			}
			var before courses.LessonReflection
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.coursesRepo.UpsertReflection(ctx, courses.LessonReflection{
				OrgID: id.OrgID, UserID: id.UserID, ModuleID: entry.TargetID, Response: before.Response, Source: before.Source,
			})
			return err
		},
	},
	{
		Name:        "list_calendar_events",
		Description: "List the student's calendar events within a date range. Each event carries kind, status, company and round; pass kind to keep only one kind.",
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
		Description: "Compact daily feed of the student's interviews, deadlines and study events (with status), due revisions and recent notebook/attempt activity, oldest first, capped to a token budget. Defaults to the last 7 and next 14 days; pass kind to keep only calendar events of that kind.",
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
				"status":     map[string]any{"type": "string", "description": "One of: scheduled, done, passed, rejected, offer, cancelled. Defaults to scheduled; set the outcome after an interview. Cancelling goes through delete_calendar_event, and a recurring event cannot take an outcome."},
				"company":    map[string]any{"type": "string", "description": "Company or organisation, max 120 characters (interviews)."},
				"round":      map[string]any{"type": "string", "description": "Interview round, e.g. 'phone screen' or 'system design', max 120 characters."},
			},
			"required": []string{"title", "starts_at"},
		},
		TargetType: "calendar_event",
		// A create has no before-state (a revert deletes the new event); an update
		// snapshots the current row (a revert restores it).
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
				// UpdateEvent overwrites every column Repo.Update touches (including
				// group_id/course_id/entity_type/entity_id/meeting_url/all_day), so
				// the patch must start from the current row — the same merge the
				// HTTP handler's eventRequest.applyTo does — rather than a bare
				// struct literal, which would silently wipe fields this tool never
				// meant to touch.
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
		Description: "Delete a calendar event the student owns or can edit. For a recurring event this deletes the whole series.",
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
	{
		Name:        "get_next_topic",
		Description: "Suggest what the student should learn next, chosen by rule rather than at random. First the started, unfinished course they touched most recently (reason \"continue\", with progress); then an enrolled course they have not opened yet (reason \"start\"); otherwise a course they haven't enrolled in, ranked by their stated topic interests, then fit to their next difficulty step, then rating. Pass skip_course_ids with courses already suggested to get the next-best one.",
		Scope:       ScopeCoursesRead,
		Permission:  permActiveMember,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"skip_course_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Course ids already suggested; excluded from the result."},
		}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			skip, _ := args["skip_course_ids"].([]any)
			ids := make([]string, 0, len(skip))
			for _, v := range skip {
				if s, ok := v.(string); ok {
					ids = append(ids, s)
				}
			}
			return rt.coursesSvc.GetNextTopic(ctx, id.OrgID, id.UserID, ids)
		},
	},
	{
		Name:        "get_learning_context",
		Description: "Call this FIRST at the start of an open-ended conversation about the student's courses, practice, or progress, in any subject. Skip it when the request is a targeted write (save/update one problem, mistake or note): go straight to the write tools. With knowledge memory on it returns a session plan of 3-5 targets t:[{r,c,p,l,m,e?,s?,ru?}] (r point ref, c concept, p point, l level, m status, e error type, s error signature): teach those first, then record every assessed point with record_knowledge. Pass the returned etag as since; {nc:1} means nothing changed. Optional: topic narrows the concepts and adds topic:{c,sec,lm}: the concept's stored section titles (sec) and last live miss (lm), so you write only what is missing; vet_questions:[{q}] lists questions you plan to ask and vet marks the ones already asked (rep) with lvl_next to ask instead; cursor continues when next is set. mode returning adds cl, a cluster summary. Without it, or for a student with no recorded points and no arguments, it returns their enrolled courses with completion percentages, recent lesson reflections, and today_plan: the current day's items per learning path (paused, paused_since, days_behind when waiting on an unfinished day, and carried-over items). This exists so the student never has to re-explain their level, recent mistakes, or what they were last working on.",
		Scope:       ScopeCoursesRead,
		Permission:  permActiveMember,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"topic":         map[string]any{"type": "string", "description": "Optional concept key or prefix to plan for."},
			"since":         map[string]any{"type": "string", "description": "The etag of your last plan; returns {nc:1} when nothing changed."},
			"cursor":        map[string]any{"type": "integer", "description": "Offset into the ranked list, from a previous next."},
			"vet_questions": map[string]any{"type": "array", "description": "Questions you plan to ask, to check for repeats.", "items": map[string]any{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}, "c": map[string]any{"type": "string"}, "p": map[string]any{"type": "string"}}, "required": []string{"q"}}},
		}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			return rt.sessionContext(ctx, id, args)
		},
	},
	{
		Name:        "record_knowledge",
		Description: "Record what the student showed in this exchange, once per exchange, after you assess it: items:[{c concept, label (the point, max 60 chars), outcome hit|miss|taught, level 0-5, score? 0-100, err_type?, sig? (max 120 chars, the error in your words, never the student's text), q? (the question asked)}], up to 20. idem_key makes a retry safe; undo=true with the same idem_key reverts the call. Also stores notes on one concept: concept, subject? (the course or field, e.g. Django), sections:[{kind explanation|example|gotcha|qa|problem|session, title (max 120), body (max 4000)}], up to 10. The server snaps concept to the student's existing one, stores only sections whose body is new, and returns sections:{c, subject, covered:[titles], added:[titles], skipped_duplicates}: call get_learning_context with topic first and send only what its topic.sec lacks. Sections cannot be undone. Send items, sections or both. Returns res:[{r,l_next,due,m}] for items: ask the next question for that point at l_next. Limited to 30 calls a minute. Mistakes in written work still go through log_mistake.",
		Scope:       ScopeSignals,
		Permission:  srs.PermUse,
		Feature:     featureKnowledge,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"items": map[string]any{
					"type": "array", "maxItems": knowledge.MaxBatchItems,
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"c":        map[string]any{"type": "string", "description": "Concept key, e.g. \"go/concurrency\"."},
							"p":        map[string]any{"type": "string", "description": "Point key hint; used as the label when label is absent."},
							"label":    map[string]any{"type": "string", "description": "The knowledge point, max 60 characters."},
							"outcome":  map[string]any{"type": "string", "enum": []string{"hit", "miss", "taught"}},
							"score":    map[string]any{"type": "integer", "minimum": 0, "maximum": 100},
							"level":    map[string]any{"type": "integer", "minimum": 0, "maximum": knowledge.LevelMax},
							"err_type": map[string]any{"type": "string", "enum": []string{"misconception", "forgot", "confused", "syntax", "edge_case", "other"}},
							"sig":      map[string]any{"type": "string", "description": "Short error signature, max 120 characters."},
							"q":        map[string]any{"type": "string", "description": "The question asked; only a fingerprint is stored."},
						},
						"required": []string{"c", "outcome", "level"},
					},
				},
				"concept": map[string]any{"type": "string", "description": "Concept the sections belong to, e.g. \"django/querysets\"; required with sections."},
				"subject": map[string]any{"type": "string", "description": "Course or field the concept sits in (max 60 characters); defaults to the concept's existing one."},
				"sections": map[string]any{
					"type": "array", "maxItems": knowledge.MaxSections,
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"kind":  map[string]any{"type": "string", "enum": knowledge.SectionKinds},
							"title": map[string]any{"type": "string", "description": "Short title, max 120 characters."},
							"body":  map[string]any{"type": "string", "description": "The note, max 4000 characters."},
						},
						"required": []string{"kind", "title", "body"},
					},
				},
				"idem_key": map[string]any{"type": "string", "description": "Unique per call (max 100 characters); reuse it to retry or undo."},
				"undo":     map[string]any{"type": "boolean", "description": "Revert every item recorded under idem_key."},
			},
			"required": []string{"idem_key"},
		},
		TargetType: "knowledge_points",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			return rt.recordKnowledge(ctx, id, args)
		},
	},
	{
		Name:        "log_mistake",
		Description: "Record a distinct mistake the student made, in any subject (a grammar rule, a wrong concept, a misread problem, a slip in a proof) as a structured, timestamped event. Log every distinct error in ONE call: put them all in the mistakes array (up to 20, logged atomically), or for a single error pass category/sub_topic/original_text/corrected_text directly. topic_tag (from get_today_plan / get_path_items) links the mistakes to the problem or lesson they happened on. Call it after correcting any piece of student writing or work — never explain a mistake in chat and let it disappear, and never create a course module just to store one; this is the only place mistakes are recorded. Before re-explaining a rule, check get_mistake_history first — if the student has seen it 3+ times with no improvement, change the example or analogy instead of repeating the same explanation.",
		Scope:       ScopeSignals,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"category":         map[string]any{"type": "string", "description": "Free-text label for the kind of mistake, up to 60 characters, in whatever language the student uses (e.g. \"tense\", \"off-by-one\", \"unit conversion\")."},
				"sub_topic":        map[string]any{"type": "string", "description": "The specific rule, e.g. \"present perfect vs simple past\"."},
				"err_type":         map[string]any{"type": "string", "enum": []string{"misconception", "forgot", "confused", "syntax", "edge_case", "other"}, "description": "Optional — why it went wrong; feeds the knowledge ledger."},
				"original_text":    map[string]any{"type": "string", "description": "What the student wrote or said."},
				"corrected_text":   map[string]any{"type": "string", "description": "The corrected version."},
				"context_tag":      map[string]any{"type": "string", "description": "Free label grouping the activity, e.g. image-description, presentation-practice, journal-writing, interview-prep."},
				"source_module_id": map[string]any{"type": "string", "description": "Optional — set only if this happened while working through a specific lesson."},
				"path_id":          map[string]any{"type": "string", "description": "Optional — the learning path (from get_today_plan) this mistake belongs to."},
				"subject":          map[string]any{"type": "string", "description": "Optional free-text subject, e.g. \"English\", \"Calculus\", \"Go\"."},
				"topic_tag":        map[string]any{"type": "string", "description": "Optional — the path item (problem/lesson) topic_tag these mistakes belong to; shared by every mistake in the call."},
				"mistakes": map[string]any{
					"type":        "array",
					"description": "Several mistakes in one call, across any number of problems (give each its own topic_tag); the top-level category/sub_topic/original_text/corrected_text are then not needed. context_tag, source_module_id, path_id, subject and topic_tag apply to every item that does not set its own.",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"category":       map[string]any{"type": "string"},
							"sub_topic":      map[string]any{"type": "string"},
							"original_text":  map[string]any{"type": "string"},
							"corrected_text": map[string]any{"type": "string"},
							"topic_tag":      map[string]any{"type": "string", "description": "Optional — overrides the top-level topic_tag for this mistake, so one call can cover several problems."},
							"err_type":       map[string]any{"type": "string", "enum": []string{"misconception", "forgot", "confused", "syntax", "edge_case", "other"}, "description": "Optional — why it went wrong; feeds the knowledge ledger."},
						},
						"required": []string{"category", "sub_topic", "original_text", "corrected_text"},
					},
				},
			},
		},
		TargetType: "mistake_entry",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			reqs, err := mistakeRequests(args)
			if err != nil {
				return nil, err
			}
			return rt.mistakesSvc.LogMistakes(ctx, id.UserID, reqs)
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			// topic_tag in args makes entry.TargetID the tag, not a mistake id,
			// so the created ids come from the logged result.
			var entries []mistakes.Entry
			if err := decodeAfterState(entry, &entries); err != nil {
				var single mistakes.Entry // rows logged before batching hold one Entry
				if err := decodeAfterState(entry, &single); err != nil {
					return err
				}
				entries = []mistakes.Entry{single}
			}
			for _, e := range entries {
				if err := rt.mistakesRepo.Delete(ctx, id.UserID, e.ID); err != nil && !errors.Is(err, mistakes.ErrNotFound) {
					return err
				}
			}
			return nil
		},
	},
	{
		Name:        "get_mistake_history",
		Description: "List the student's past mistakes in chronological order (newest first), optionally filtered by category, context_tag, path_id, topic_tag (one problem/lesson) and/or subject — use this to see the pattern behind a mistake before re-explaining a rule. Each entry has a status (new, recurring, improving, resolved); resolved means the mistake's revision card is mastered (review interval >= 21 days). With summary=true it instead returns per-category mistake counts and trend (worsening/stable/improving) — call that to answer \"what am I actually struggling with\" or to pick a weak area to focus on; it honours the path_id and subject filters only.",
		Scope:       ScopeSignals,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"category":    map[string]any{"type": "string", "description": "Optional — exact category label as logged."},
				"path_id":     map[string]any{"type": "string", "description": "Optional — only mistakes logged against this learning path."},
				"subject":     map[string]any{"type": "string", "description": "Optional — only mistakes logged under this subject."},
				"context_tag": map[string]any{"type": "string", "description": "Optional — filter to one activity, e.g. journal-writing."},
				"topic_tag":   map[string]any{"type": "string", "description": "Optional — only mistakes logged against this path item (problem/lesson)."},
				"summary":     map[string]any{"type": "boolean", "description": "Return per-category counts and trend instead of the entries."},
				"point_ref":   map[string]any{"type": "integer", "description": "Optional — only the mistakes behind this knowledge point (its r from get_learning_context)."},
				"compact":     map[string]any{"type": "boolean", "description": "Short rows {id,c,t,o,s,d} (category, sub_topic, original, status, date) to save tokens."},
				"limit":       map[string]any{"type": "integer", "description": "Max entries, default 20."},
			},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if summary, _ := args["summary"].(bool); summary {
				return rt.mistakesRepo.Summary(ctx, id.UserID, mistakes.ListFilter{PathID: optString(args, "path_id"), Subject: optString(args, "subject")})
			}
			entries, err := rt.mistakesRepo.List(ctx, id.UserID, mistakes.ListFilter{
				Category:   optString(args, "category"),
				ContextTag: optString(args, "context_tag"),
				PathID:     optString(args, "path_id"),
				TopicTag:   optString(args, "topic_tag"),
				Subject:    optString(args, "subject"),
				PointRef:   optIntPtr(args, "point_ref"),
				Limit:      optInt(args, "limit", defaultMistakeLimit),
			})
			if err != nil {
				return nil, err
			}
			if compact, _ := args["compact"].(bool); compact {
				rows := make([]compactMistake, 0, len(entries))
				for _, e := range entries {
					rows = append(rows, compactMistake{ID: e.ID, C: e.Category, T: e.SubTopic, O: e.OriginalText, S: e.Status, D: e.CreatedAt.Format("2006-01-02")})
				}
				return rows, nil
			}
			return entries, nil
		},
	},
	{
		Name:        "get_due_revisions",
		Description: "Get everything due for spaced revision right now: mistake cards (source \"mistake\", answer them with mark_revision_result) and learning-path items (source \"path_item\", re-test with a one-line recall, then call update_problem_progress with reviewed=true). Call this FIRST, before starting any new practice or study session, and surface anything due before jumping into new content. Optionally narrow to one path_id.",
		Scope:       ScopeSignals,
		Permission:  srs.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"path_id": map[string]any{"type": "string", "description": "Optional — only revisions of this learning path (mistake cards are omitted)."}},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID := optString(args, "path_id")
			out := []dueRevision{}
			if pathID == nil {
				cards, err := rt.srsRepo.GetDueCardsBySource(ctx, id.UserID, "mistake")
				if err != nil {
					return nil, err
				}
				for i := range cards {
					out = append(out, dueRevision{Source: "mistake", Card: &cards[i]})
				}
			}
			items, err := rt.pathsRepo.DueRevisions(ctx, id.UserID, pathID, time.Now())
			if err != nil {
				return nil, err
			}
			for i := range items {
				out = append(out, dueRevision{Source: "path_item", Item: &items[i]})
			}
			return out, nil
		},
	},
	{
		Name:        "get_today_plan",
		Description: "Get today's study plan: for each learning path the student follows with a start date, the items of the student's current day (done or not) and any items they moved on from, in the student's own timezone. The day is progress-based: if it is unfinished the path is paused on it (paused, paused_since, days_behind), so a missed day never piles up and there is no streak to break; be gentle, never scold. Each item has topic_tag, title, cue, estimated_minutes, skill (free text) and the student's own notes. Use it to say what to do next, and ask for a one-line recall before marking an item done.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, _ map[string]any) (any, error) {
			return rt.pathsRepo.TodayPlan(ctx, id.OrgID, id.UserID, time.Now())
		},
	},
	{
		Name:        "log_study_day",
		Description: "Write the student's study log for a learning path on a date: creates the path-linked journal entry for that day, or replaces its content if one already exists (one log per path per day). Use it to record what they covered and understood; for notes on a single item pass notes_markdown to update_problem_progress instead.",
		Scope:       ScopeJournal,
		Permission:  entries.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path_id": map[string]any{"type": "string", "description": "A learning path the student follows (from get_today_plan)."},
				"date":    map[string]any{"type": "string", "description": "YYYY-MM-DD, defaults to today in the student's timezone."},
				"title":   map[string]any{"type": "string", "description": "Short title; defaults to the path title."},
				"content": map[string]any{"type": "string", "description": "What was studied and understood."},
			},
			"required": []string{"path_id", "content"},
		},
		TargetType: "journal_entry",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			date, err := rt.studyDate(ctx, id, args)
			if err != nil {
				return nil, err
			}
			e, err := rt.journalRepo.FindPathDayEntry(ctx, id.UserID, pathID, date)
			if errors.Is(err, entries.ErrNotFound) {
				return nil, nil
			}
			if err != nil {
				return nil, err
			}
			return e, nil
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			content, err := argString(args, "content")
			if err != nil {
				return nil, err
			}
			if len(content) > entries.MaxContentLength {
				return nil, fmt.Errorf("mcpconnect: content must be at most %d characters", entries.MaxContentLength)
			}
			date, err := rt.studyDate(ctx, id, args)
			if err != nil {
				return nil, err
			}
			title := optString(args, "title")
			if title != nil && len(*title) > entries.MaxTitleLength {
				return nil, fmt.Errorf("mcpconnect: title must be at most %d characters", entries.MaxTitleLength)
			}
			pathTitle, err := rt.pathsRepo.TrackedPathTitle(ctx, id.UserID, pathID)
			if err != nil {
				return nil, err
			}
			return rt.journalRepo.UpsertPathDayEntry(ctx, id.UserID, pathID, pathTitle, date, title, content)
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if entry.BeforeState == nil {
				return rt.journalRepo.DeleteEntry(ctx, id.UserID, entry.TargetID)
			}
			var before entries.Entry
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.journalRepo.UpdateEntry(ctx, id.UserID, entry.TargetID, entries.UpdateEntryRequest{Title: &before.Title, Content: &before.Content})
			return err
		},
	},
	{
		Name:        "get_buddy_progress",
		Description: "Get the progress of the student's accepted study buddies on one learning path: items done of total, current day, today's planned vs done, a 14-day done-count grid, and the buddy's item notes only if they chose to share them. Returns an empty list when the student has no accepted buddy on the path.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"path_id": map[string]any{"type": "string"}},
			"required":   []string{"path_id"},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			return rt.buddies.Progress(ctx, id.UserID, pathID, time.Now())
		},
	},
	{
		Name:        "mark_revision_result",
		Description: "Record whether the student got a due revision right or wrong just now, and reschedule it — the interval grows on a correct answer and shortens/resets on a wrong one. card_id comes from get_due_revisions. Pass answer_text with what the student actually said or typed (free text is fine, no multiple choice needed) so their answer is saved with the result.",
		Scope:       ScopeSignals,
		Permission:  srs.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"card_id":               map[string]any{"type": "string", "description": "The srs card id from get_due_revisions."},
				"was_correct_this_time": map[string]any{"type": "boolean"},
				"answer_text":           map[string]any{"type": "string", "description": "Optional. The student's own answer in free text, stored with this review."},
			},
			"required": []string{"card_id", "was_correct_this_time"},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			cardID, err := argString(args, "card_id")
			if err != nil {
				return nil, err
			}
			wasCorrect, _ := args["was_correct_this_time"].(bool)
			attempt := srs.Attempt{Mode: srs.ModeFlashcard}
			if answer := optStringOr(args, "answer_text", ""); answer != "" {
				attempt = srs.Attempt{Mode: srs.ModeFreeText, Answer: answer}
			}
			return srs.ReviewCard(ctx, rt.srsRepo, id.UserID, cardID, qualityFromBool(wasCorrect), attempt)
		},
	},
	{
		Name:        "get_interview_prep_plan",
		Description: "Read the student's interview-prep plans (quick practice drills and job-targeted mock tests). Without plan_id it lists every plan, newest first. With plan_id it returns that plan including its rounds (conceptual/behavioral/coding) and their status/score, to check whether a round is ready to take; this does NOT include the question text for a conceptual/behavioral round, so call get_interview_prep_round with that round's practice_session_id for the questions. With plan_id and report=true it returns the aggregate readiness report of a job-targeted plan (readiness score, conceptual/coding scores, strong and weak skills, summary, next steps), only available once both rounds are completed; quick plans never generate one.",
		Scope:       ScopeInterviewPrep,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"plan_id": map[string]any{"type": "string", "description": "Optional; omit to list all plans."},
				"report":  map[string]any{"type": "boolean", "description": "With plan_id: return the readiness report instead of the plan."},
			},
		},
		TargetType: "interview_prep_plan",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			planID := optString(args, "plan_id")
			if planID == nil {
				return rt.interviewPrepSvc.ListPlans(ctx, id.UserID)
			}
			if report, _ := args["report"].(bool); report {
				return rt.interviewPrepSvc.GetReport(ctx, *planID, id.UserID)
			}
			return rt.interviewPrepSvc.GetPlan(ctx, *planID, id.UserID)
		},
	},
	{
		Name:        "create_interview_prep_plan",
		Description: "Start a new interview-prep plan for the student — either a 'quick' practice drill on one technology, or a 'targeted' mock test derived from a job title/description (conceptual + coding rounds, scored readiness report once both are completed). Capped at 5 new plans per day, same as the in-app form.",
		Scope:       ScopeInterviewPrep,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"mode":           map[string]any{"type": "string", "description": "One of: quick, targeted."},
				"technology":     map[string]any{"type": "string", "description": "Quick mode only, required — the technology/topic to practice, e.g. \"Go concurrency\"."},
				"difficulty":     map[string]any{"type": "string", "description": "Quick mode only — one of: beginner, intermediate, advanced. Defaults to intermediate."},
				"category":       map[string]any{"type": "string", "description": "Quick mode only — one of: technical, behavioral. Defaults to technical."},
				"question_count": map[string]any{"type": "integer", "description": "Quick mode only — number of questions, 1-20. Defaults to 5."},
				"job_title":      map[string]any{"type": "string", "description": "Targeted mode only, required — the role to prep for, e.g. \"Senior Backend Engineer\"."},
				"jd_text":        map[string]any{"type": "string", "description": "Targeted mode only, optional — the full job description text, used to extract role/seniority/skills and tailor the rounds. Up to 10,000 characters."},
			},
			"required": []string{"mode"},
		},
		TargetType: "interview_prep_plan",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			mode, err := argString(args, "mode")
			if err != nil {
				return nil, err
			}
			var orgID *string
			if id.OrgID != "" {
				orgID = &id.OrgID
			}
			return rt.interviewPrepSvc.CreatePlan(ctx, id.UserID, orgID, interviewprep.CreatePlanInput{
				Mode:          mode,
				JobTitle:      optStringOr(args, "job_title", ""),
				JDText:        optStringOr(args, "jd_text", ""),
				Technology:    optStringOr(args, "technology", ""),
				Difficulty:    optStringOr(args, "difficulty", ""),
				Category:      optStringOr(args, "category", ""),
				QuestionCount: optInt(args, "question_count", 0),
			})
		},
		// No Revert: creation is capped at interviewprep.MaxPlansPerDay
		// per day via CountRecentPlans; deleting the row on revert would let a
		// connected client bypass that cap by looping create+revert, and the AI
		// cost of generating the plan has already been spent either way.
	},
	{
		Name:        "get_interview_prep_round",
		Description: "Get the actual questions, any answers already given, and AI feedback for an interview-prep plan's conceptual or behavioral round (round_type is 'conceptual' or 'behavioral' on get_interview_prep_plan — every plan has exactly one such round; a targeted technical plan also has a separate coding round, which uses submit_interview_prep_coding_item instead). Pass the round's practice_session_id, not the round_id or plan_id.",
		Scope:       ScopeInterviewPrep,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"session_id": map[string]any{"type": "string", "description": "The round's practice_session_id, from get_interview_prep_plan."}},
			"required":   []string{"session_id"},
		},
		TargetType: "interview_prep_round",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			sessionID, err := argString(args, "session_id")
			if err != nil {
				return nil, err
			}
			return rt.interviewPrepSvc.GetRoundSession(ctx, sessionID, id.UserID)
		},
	},
	{
		Name:        "submit_interview_prep_round_answer",
		Description: "Submit the student's answer to one question of an interview-prep plan's conceptual or behavioral round (from get_interview_prep_round). Grades it with AI feedback (score, strengths, gaps, a suggested answer) the same as the in-app round UI — call get_interview_prep_round again afterward to see it.",
		Scope:       ScopeInterviewPrep,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"session_id":  map[string]any{"type": "string", "description": "The round's practice_session_id, from get_interview_prep_plan."},
				"position":    map[string]any{"type": "integer", "description": "The question's position within the round, from get_interview_prep_round."},
				"answer_text": map[string]any{"type": "string"},
			},
			"required": []string{"session_id", "position", "answer_text"},
		},
		TargetType: "interview_prep_round",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			sessionID, err := argString(args, "session_id")
			if err != nil {
				return nil, err
			}
			answerText, err := argString(args, "answer_text")
			if err != nil {
				return nil, err
			}
			position := optInt(args, "position", -1)
			if position < 0 {
				return nil, fmt.Errorf("missing required argument %q", "position")
			}
			return rt.interviewPrepSvc.SubmitRoundAnswer(ctx, sessionID, id.UserID, position, answerText)
		},
		// No Revert: like submit_interview_prep_coding_item, the AI
		// grading has already run by the time this returns; there's no
		// meaningful undo for an answer that's already been scored.
	},
	{
		Name:        "submit_interview_prep_coding_item",
		Description: "Submit the student's code for one item of an interview-prep plan's coding round — runs it against the item's test cases and grades it, the same as the in-app code editor's submit button.",
		Scope:       ScopeInterviewPrep,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"plan_id":  map[string]any{"type": "string"},
				"round_id": map[string]any{"type": "string"},
				"item_id":  map[string]any{"type": "string"},
				"code":     map[string]any{"type": "string"},
				"language": map[string]any{"type": "string"},
			},
			"required": []string{"plan_id", "round_id", "item_id", "code", "language"},
		},
		TargetType: "interview_prep_coding_item",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			planID, err := argString(args, "plan_id")
			if err != nil {
				return nil, err
			}
			roundID, err := argString(args, "round_id")
			if err != nil {
				return nil, err
			}
			itemID, err := argString(args, "item_id")
			if err != nil {
				return nil, err
			}
			code, err := argString(args, "code")
			if err != nil {
				return nil, err
			}
			language, err := argString(args, "language")
			if err != nil {
				return nil, err
			}
			return rt.interviewPrepSvc.SubmitCodingItem(ctx, planID, roundID, itemID, id.UserID, code, language)
		},
		// No Revert: the code has already run against the test cases
		// by the time this returns; there's no meaningful undo for an executed
		// submission, only for the stored answer text, which isn't worth
		// reverting on its own.
	},
	{
		Name:        "create_system_design_attempt",
		Description: "Start a fresh, blank-canvas attempt at a system-design question. Earlier attempts (and their feedback) are kept, not overwritten — call get_system_design_attempt without attempt_id first if the student may already have one in progress.",
		Scope:       ScopeSystemDesign,
		Permission:  systemdesign.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"module_id": map[string]any{"type": "string"}},
			"required":   []string{"module_id"},
		},
		TargetType: "system_design_attempt",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			return rt.systemDesignSvc.CreateAttempt(ctx, id.OrgID, id.UserID, moduleID)
		},
		// No Revert: systemdesign.Repo has no attempt-delete method
		// (the in-app UI never deletes an attempt either, only supersedes it
		// with a new one), so there's nothing to undo it into.
	},
	{
		Name:        "get_system_design_attempt",
		Description: "Read the student's whiteboard attempts at a system-design question (a course module of type system_design). Without attempt_id it lists the attempts, newest first; use that to see whether they've already started before creating a new one. With attempt_id it returns that attempt's current Excalidraw scene (elements/appState) and any AI feedback already generated for it.",
		Scope:       ScopeSystemDesign,
		Permission:  systemdesign.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"module_id":  map[string]any{"type": "string"},
				"attempt_id": map[string]any{"type": "string", "description": "Optional; omit to list the attempts."},
			},
			"required": []string{"module_id"},
		},
		TargetType: "system_design_attempt",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			attemptID := optString(args, "attempt_id")
			if attemptID == nil {
				return rt.systemDesignSvc.ListAttempts(ctx, id.OrgID, id.UserID, moduleID)
			}
			return rt.systemDesignSvc.GetAttempt(ctx, id.OrgID, id.UserID, moduleID, *attemptID)
		},
	},
	{
		Name:        "save_system_design_scene",
		Description: "Replace an attempt's whole Excalidraw canvas with a new scene — use this to draw or edit the diagram on the student's behalf (e.g. add a component, connect two boxes, label an edge). scene must be the full canvas content, not a partial patch: {\"elements\": [...], \"appState\": {...}}. Call get_system_design_attempt first to see the current scene's exact element shape before editing it, so existing elements aren't dropped.",
		Scope:       ScopeSystemDesign,
		Permission:  systemdesign.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"module_id":  map[string]any{"type": "string"},
				"attempt_id": map[string]any{"type": "string"},
				"scene": map[string]any{
					"type":        "object",
					"description": "Full Excalidraw scene, replacing what's currently on the canvas. Each element needs at least id/type/x/y/width/height (plus type-specific fields like text for a text element, or startBinding/endBinding for an arrow).",
					"properties": map[string]any{
						"elements": map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
						"appState": map[string]any{"type": "object"},
					},
					"required": []string{"elements"},
				},
			},
			"required": []string{"module_id", "attempt_id", "scene"},
		},
		TargetType: "system_design_attempt",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			attemptID, err := argString(args, "attempt_id")
			if err != nil {
				return nil, err
			}
			return rt.systemDesignSvc.GetAttempt(ctx, id.OrgID, id.UserID, moduleID, attemptID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			attemptID, err := argString(args, "attempt_id")
			if err != nil {
				return nil, err
			}
			scene, err := argScene(args, "scene")
			if err != nil {
				return nil, err
			}
			return rt.systemDesignSvc.SaveScene(ctx, id.UserID, moduleID, attemptID, scene)
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			var before systemdesign.Attempt
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			moduleID, ok := entryArgString(entry, "module_id")
			if !ok {
				return fmt.Errorf("mcpconnect: revert save_system_design_scene: missing module_id in logged args")
			}
			_, err := rt.systemDesignSvc.SaveScene(ctx, id.UserID, moduleID, entry.TargetID, before.Scene)
			return err
		},
	},
	{
		Name:        "generate_system_design_feedback",
		Description: "Ask MindForge's AI to critique this attempt's current whiteboard against the question's guidance — reads back any text/labels already on the canvas and returns feedback, which is also saved on the attempt.",
		Scope:       ScopeSystemDesign,
		Permission:  systemdesign.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"module_id":  map[string]any{"type": "string"},
				"attempt_id": map[string]any{"type": "string"},
			},
			"required": []string{"module_id", "attempt_id"},
		},
		TargetType: "system_design_attempt",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			attemptID, err := argString(args, "attempt_id")
			if err != nil {
				return nil, err
			}
			return rt.systemDesignSvc.GenerateFeedback(ctx, id.OrgID, id.UserID, moduleID, attemptID)
		},
		// No Revert: the AI feedback has already been generated (and
		// billed) by the time this returns, same as submit_interview_prep_coding_item;
		// there's no meaningful undo for feedback that was already produced.
	},
	{
		Name:        "list_system_design_chat",
		Description: "List the clarifying-question thread for a system-design question, oldest first.",
		Scope:       ScopeSystemDesign,
		Permission:  systemdesign.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"module_id": map[string]any{"type": "string"}},
			"required":   []string{"module_id"},
		},
		TargetType: "course_module",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			return rt.systemDesignSvc.ListChat(ctx, id.OrgID, id.UserID, moduleID)
		},
	},
	{
		Name:        "send_system_design_chat_message",
		Description: "Ask a clarifying question about a system-design question on the student's behalf — answered with the question's guidance as grounding context plus recent thread history, the same as the in-app chat panel. Returns both the sent message and the AI's reply.",
		Scope:       ScopeSystemDesign,
		Permission:  systemdesign.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"module_id": map[string]any{"type": "string"},
				"content":   map[string]any{"type": "string"},
			},
			"required": []string{"module_id", "content"},
		},
		TargetType: "course_module",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			content, err := argString(args, "content")
			if err != nil {
				return nil, err
			}
			return rt.systemDesignSvc.SendChatMessage(ctx, id.OrgID, id.UserID, moduleID, content)
		},
		// No Revert: like send-message tools elsewhere in this file,
		// the AI reply has already been generated by the time this returns.
	},

	{
		Name:        "list_paths",
		Description: "List problem paths. By default every path the student owns or subscribes to (their tab bar) as a slim row each (slug, name, category, role, item_count, solved_count, paused_since, days_behind); use get_path_preview for a path's description and the rest. Call this before create_path/set_path_subscription if unsure whether the student is already tracking a given path. With public=true it instead lists MindForge's system-seeded catalog (Striver's A2Z, NeetCode 150, Blind 75, Grind 169) a student can subscribe to or fork.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"public": map[string]any{"type": "boolean", "description": "List the system-seeded public catalog instead of the student's own paths."},
		}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if public, _ := args["public"].(bool); public {
				return rt.pathsRepo.ListPublicPaths(ctx)
			}
			list, err := rt.pathsRepo.ListUserPaths(ctx, id.UserID)
			if err != nil {
				return nil, err
			}
			out := make([]mcpPathSummary, len(list))
			for i, p := range list {
				out[i] = mcpPathSummary{
					Slug: p.Slug, Name: p.Name, Category: p.Category, Role: p.Role,
					ItemCount: p.ItemCount, SolvedCount: p.SolvedCount, PausedSince: p.PausedSince, DaysBehind: p.DaysBehind,
				}
			}
			return out, nil
		},
	},
	{
		Name:        "get_path_preview",
		Description: "Look up a path's metadata by slug (name, description, item count, whether the student already tracks it) — use this before subscribing, or to read the path id. Other path tools accept the slug directly as path_slug.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"slug": map[string]any{"type": "string"}},
			"required":   []string{"slug"},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			slug, err := argString(args, "slug")
			if err != nil {
				return nil, err
			}
			return rt.pathsRepo.GetPathPreview(ctx, id.UserID, slug)
		},
	},
	{
		Name:        "get_path_items",
		Description: "Read every item in a path the student has access to (system-seeded, owned, or subscribed), joined with their own solve status/revision schedule/star for each, each row's ref is \"topic_tag|category|difficulty\" (the first segment is the topic_tag the write tools take), plus has_notes (whether a note exists — the note text itself isn't included here since a path can run to hundreds of items; pass notes_markdown to update_problem_progress to write one, or read it in the app). Fails if the student hasn't subscribed to or forked a non-system path yet. A path can be 100KB+: to find one item's topic_tag pass query (case-insensitive match on title or topic_tag) rather than reading them all; the response's path.id is the path_id update_problem_progress needs.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"slug":  map[string]any{"type": "string"},
				"query": map[string]any{"type": "string", "description": "Only return items whose title or topic_tag contains this text, case-insensitive. path.item_count and solved_count still cover the whole path."},
			},
			"required": []string{"slug"},
		},
		TargetType: "path",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			slug, err := argString(args, "slug")
			if err != nil {
				return nil, err
			}
			path, err := rt.pathsRepo.GetPathBySlug(ctx, slug)
			if err != nil {
				return nil, err
			}
			if err := requirePathAccess(ctx, rt, id.UserID, path.ID); err != nil {
				return nil, err
			}
			items, err := rt.pathsRepo.ListItemsWithProgress(ctx, path.ID, id.UserID)
			if err != nil {
				return nil, err
			}
			path.ItemCount = len(items)
			for _, it := range items {
				if it.Status == "done" {
					path.SolvedCount++
				}
			}
			if q := strings.ToLower(optStringOr(args, "query", "")); q != "" {
				matched := make([]paths.PathItem, 0, 4)
				for _, it := range items {
					if strings.Contains(strings.ToLower(it.Title), q) || strings.Contains(strings.ToLower(it.TopicTag), q) {
						matched = append(matched, it)
					}
				}
				items = matched
			}
			return map[string]any{"path": path, "items": mcpPathItems(items)}, nil
		},
	},
	{
		Name:        "create_path",
		Description: "Create a new, empty problem path owned by the student — a private tracker for a custom problem list. Use add_path_items afterward to populate it, or combine_paths to build one from existing paths instead. Call list_paths first: if the student already has a path on this topic, extend it with add_path_items or update_path. If one of their paths has a near-identical name (title similarity >= 0.6), nothing is created: the result has created=false, that existing path, and similar_paths — use it instead. Pass force_new=true only when the student explicitly wants a second, separate path.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":        map[string]any{"type": "string"},
				"description": map[string]any{"type": "string"},
				"category":    map[string]any{"type": "string"},
				"force_new":   map[string]any{"type": "boolean", "description": "Create even if a path with a near-identical name exists. Only when the student explicitly asks for a separate path."},
			},
			"required": []string{"name"},
		},
		TargetType: "path",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			name, err := argString(args, "name")
			if err != nil {
				return nil, err
			}
			forceNew, _ := args["force_new"].(bool)
			return rt.pathsRepo.CreatePathUnique(ctx, id.UserID, paths.CreatePathRequest{
				Name: name, Description: optString(args, "description"), Category: optString(args, "category"),
				ForceNew: forceNew,
			})
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if err := requirePathOwner(ctx, rt, id.UserID, entry.TargetID); err != nil {
				return err
			}
			return rt.pathsRepo.DeletePath(ctx, entry.TargetID)
		},
	},
	{
		Name:        "update_path",
		Description: "Rename, redescribe or set the length (duration_days) of a path the student owns. Only the given fields change.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path_id":       map[string]any{"type": "string"},
				"name":          map[string]any{"type": "string"},
				"description":   map[string]any{"type": "string"},
				"duration_days": map[string]any{"type": "integer", "description": "How many days the path takes (1 to 1095); 0 clears it."},
			},
			"required": []string{"path_id"},
		},
		TargetType: "path",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			if err := requirePathOwner(ctx, rt, id.UserID, pathID); err != nil {
				return nil, err
			}
			return rt.pathsRepo.GetPath(ctx, pathID, id.UserID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			if err := requirePathOwner(ctx, rt, id.UserID, pathID); err != nil {
				return nil, err
			}
			if _, err := rt.pathsRepo.UpdatePath(ctx, pathID, paths.UpdatePathRequest{
				Name: optString(args, "name"), Description: optString(args, "description"), DurationDays: optIntPtr(args, "duration_days"),
			}); err != nil {
				return nil, err
			}
			// Re-read: UpdatePath's row carries no item counts, so its result would show item_count 0.
			return rt.pathsRepo.GetPath(ctx, pathID, id.UserID)
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if err := requirePathOwner(ctx, rt, id.UserID, entry.TargetID); err != nil {
				return err
			}
			var before paths.Path
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			// UpdatePath leaves nil fields alone, so a description that was
			// unset before goes back to empty rather than staying as written.
			desc := ""
			if before.Description != nil {
				desc = *before.Description
			}
			days := 0
			if before.DurationDays != nil {
				days = *before.DurationDays
			}
			_, err := rt.pathsRepo.UpdatePath(ctx, entry.TargetID, paths.UpdatePathRequest{Name: &before.Name, Description: &desc, DurationDays: &days})
			return err
		},
	},
	{
		Name:        "delete_path",
		Destructive: true,
		Description: "Permanently delete a path the student owns, along with its items and everyone's subscriptions to it. Cannot delete a system-seeded path.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"path_id": map[string]any{"type": "string"}},
			"required":   []string{"path_id"},
		},
		TargetType: "path",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			if err := requirePathOwner(ctx, rt, id.UserID, pathID); err != nil {
				return nil, err
			}
			return rt.pathsRepo.SnapshotPath(ctx, pathID)
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			var before paths.PathSnapshot
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			return rt.pathsRepo.RestorePath(ctx, before)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			if err := requirePathOwner(ctx, rt, id.UserID, pathID); err != nil {
				return nil, err
			}
			if err := rt.pathsRepo.DeletePath(ctx, pathID); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": true, "id": pathID}, nil
		},
	},
	{
		Name:        "combine_paths",
		Description: "Create a new owned path whose items are the union of two or more paths the student has access to, deduped by topic_tag (first occurrence wins). A snapshot at combine time — later changes to the source paths don't flow in. exclude_topic_tags optionally drops specific problems from the result.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name":               map[string]any{"type": "string"},
				"path_ids":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				"exclude_topic_tags": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			},
			"required": []string{"name", "path_ids"},
		},
		TargetType: "path",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			name, err := argString(args, "name")
			if err != nil {
				return nil, err
			}
			pathIDs := argStringSlice(args, "path_ids")
			if len(pathIDs) == 0 {
				return nil, fmt.Errorf("missing required argument %q", "path_ids")
			}
			for _, pathID := range pathIDs {
				if err := requirePathAccess(ctx, rt, id.UserID, pathID); err != nil {
					return nil, err
				}
			}
			return rt.pathsRepo.CombinePaths(ctx, id.UserID, paths.Slugify(name), paths.CombinePathsRequest{
				Name: name, PathIDs: pathIDs, ExcludeTopicTags: argStringSlice(args, "exclude_topic_tags"),
			})
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if err := requirePathOwner(ctx, rt, id.UserID, entry.TargetID); err != nil {
				return err
			}
			return rt.pathsRepo.DeletePath(ctx, entry.TargetID)
		},
	},
	addPathItemsTool,
	updatePathItemsTool,
	deletePathItemsTool,
	{
		Name:        "set_path_subscription",
		Description: "Track or stop tracking a path. subscribed=true pins it (typically a system path) to the student's tab bar; subscribed=false removes it. Does not affect paths the student owns.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path_id":    map[string]any{"type": "string"},
				"subscribed": map[string]any{"type": "boolean", "description": "true to subscribe, false to unsubscribe."},
			},
			"required": []string{"path_id", "subscribed"},
		},
		TargetType: "path",
		// Both directions are idempotent, so BeforeState records whether the
		// student already subscribed and a revert restores exactly that state.
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			subscribed, err := rt.pathsRepo.IsSubscribed(ctx, id.UserID, pathID)
			if err != nil {
				return nil, err
			}
			return map[string]any{"subscribed": subscribed}, nil
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			var before struct {
				Subscribed bool `json:"subscribed"`
			}
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			if before.Subscribed {
				return rt.pathsRepo.Subscribe(ctx, id.UserID, entry.TargetID)
			}
			return rt.pathsRepo.Unsubscribe(ctx, id.UserID, entry.TargetID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			subscribed, ok := args["subscribed"].(bool)
			if !ok {
				return nil, fmt.Errorf("mcpconnect: subscribed must be a boolean")
			}
			if subscribed {
				err = rt.pathsRepo.Subscribe(ctx, id.UserID, pathID)
			} else {
				err = rt.pathsRepo.Unsubscribe(ctx, id.UserID, pathID)
			}
			if err != nil {
				return nil, err
			}
			return map[string]any{"subscribed": subscribed, "id": pathID}, nil
		},
	},
	{
		Name:        "get_path_settings",
		Description: "Get the student's revision schedule for one path: revision_intervals, the days to wait after solving (then after each revision) before the next revision, e.g. [1,3,5,7]. Defaults to [1,3,5,7] if never customized.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"path_id": map[string]any{"type": "string"}},
			"required":   []string{"path_id"},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			return rt.pathsRepo.GetPathSettings(ctx, id.UserID, pathID)
		},
	},
	{
		Name:        "update_path_settings",
		Description: "Set the student's revision schedule for one path: revision_intervals is 1-10 steps, each 1-365 days — the wait after solving for the 1st revision, then after each revision for the next (e.g. [1,3,5,7]). The next revision date of every solved problem in the path is re-dated to the new schedule.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path_id":            map[string]any{"type": "string"},
				"revision_intervals": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "Days per revision step, e.g. [1,3,5,7]."},
			},
			"required": []string{"path_id", "revision_intervals"},
		},
		TargetType: "path",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			return rt.pathsRepo.GetPathSettings(ctx, id.UserID, pathID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pathID, err := argString(args, "path_id")
			if err != nil {
				return nil, err
			}
			intervals, err := argIntSlice(args, "revision_intervals")
			if err != nil {
				return nil, err
			}
			if err := paths.ValidateIntervals(intervals); err != nil {
				return nil, fmt.Errorf("mcpconnect: %w", err)
			}
			settings, err := rt.pathsRepo.UpsertPathSettings(ctx, id.UserID, pathID, intervals)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": pathID, "revision_intervals": settings.RevisionIntervals}, nil
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			pathID, ok := entryArgString(entry, "path_id")
			if !ok {
				return fmt.Errorf("mcpconnect: revert update_path_settings: missing path_id in logged args")
			}
			var before paths.UserPathSettings
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.pathsRepo.UpsertPathSettings(ctx, id.UserID, pathID, before.RevisionIntervals)
			return err
		},
	},
	{
		Name:        "update_problem_progress",
		Description: "The ONE tool for a student's progress on an item of any subject (problem, lesson, reading, practice task) by topic_tag — shared across every path containing it. Send every change for every item in a single call (several problems: use the items array, one entry each), all saved atomically; every field except topic_tag is optional: status (todo, done, revisit — path_id is then required when \"done\"), notes_markdown (the note body as plain markdown, replaces the existing note; ask the student for a one-line recall first. The note sits on the item card, which already shows the title, difficulty, category and link: never start with a title heading or repeat the problem name, difficulty, category or a Complexity line unless the student asks; write only their idea, gotchas, code and recall cue), revision_at (RFC3339 — sets the next revision date; with status \"done\" it replaces the computed first date), reviewed (true = the student just revised an already-done item: records a revision dated reviewed_at, default now and never in the future, and dates the next step per the path's schedule; needs path_id), starred (bookmark on/off). Typical finish of a problem: status \"done\" + path_id + notes_markdown in one call.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"topic_tag":      map[string]any{"type": "string"},
				"status":         map[string]any{"type": "string", "description": "One of: todo, done, revisit."},
				"path_id":        map[string]any{"type": "string", "description": "Required when status is \"done\" or reviewed is true."},
				"notes_markdown": map[string]any{"type": "string", "description": "The note body as plain markdown; replaces the item's existing note. Leave out the problem name/title heading, difficulty, category and complexity: the card already shows them."},
				"revision_at":    map[string]any{"type": "string", "description": "RFC3339 date for the next revision."},
				"reviewed":       map[string]any{"type": "boolean", "description": "True to record a revision of an already-done item."},
				"reviewed_at":    map[string]any{"type": "string", "description": "RFC3339 date of that revision; defaults to now."},
				"starred":        map[string]any{"type": "boolean", "description": "Set or clear the bookmark."},
				"items": map[string]any{
					"type":        "array",
					"description": "Several items in one call (up to 20, saved atomically) — the top-level fields are then not needed. Each entry takes topic_tag (required), status, path_id, notes_markdown, revision_at, reviewed, reviewed_at, starred as above.",
					"items":       map[string]any{"type": "object", "required": []string{"topic_tag"}},
				},
			},
		},
		TargetType:  "problem_progress",
		BeforeState: progressBefore,
		Revert:      restoreProgressAndNotes,
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			items, err := progressItems(args)
			if err != nil {
				return nil, err
			}
			patches := make([]paths.TopicPatch, len(items))
			for i, m := range items {
				if patches[i], err = progressPatch(m); err != nil {
					return nil, fmt.Errorf("items[%d]: %w", i, err)
				}
			}
			return rt.pathsRepo.PatchProgressBatch(ctx, id.UserID, patches)
		},
	},
	{
		Name:        "list_journal_entries",
		Description: "List the student's personal learning journal entries, most recent day first, each with its full content. Optionally filter by category, subcategory, or a free-text search over title/content. Pass similar_title instead to check whether a closely-matching title is already logged (call it before save_journal_entry to avoid a near-duplicate); it returns only those matches and ignores the other filters. Defaults to the 20 most recent entries — pass limit for more (up to 1000); don't raise it just to browse, since every entry's full text counts against context.",
		Scope:       ScopeJournal,
		Permission:  entries.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"category":      map[string]any{"type": "string"},
				"subcategory":   map[string]any{"type": "string", "description": "Only meaningful alongside category."},
				"search":        map[string]any{"type": "string"},
				"similar_title": map[string]any{"type": "string", "description": "Return only entries whose title closely matches this."},
				"limit":         map[string]any{"type": "integer", "description": "Max entries to return, newest first. Defaults to 20, capped at 1000."},
			},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if title := optStringOr(args, "similar_title", ""); title != "" {
				return rt.journalRepo.FindSimilarEntries(ctx, id.UserID, title, "")
			}
			return rt.journalRepo.ListEntries(ctx, id.UserID, entries.ListEntriesFilter{
				Category:    optStringOr(args, "category", ""),
				Subcategory: optStringOr(args, "subcategory", ""),
				Search:      optStringOr(args, "search", ""),
				Limit:       optInt(args, "limit", 20),
			})
		},
	},
	{
		Name:        "save_journal_entry",
		Description: "Add a new entry to the student's personal learning journal, or edit an existing one. Without entry_id a new entry is created — what they learned, under a free-typed category -> subcategory path (e.g. \"Backend\" / \"Redis\", \"DSA\" / \"Graphs\", \"English\" / \"Modal Verbs\"); category, subcategory, title and content are then required and entry_date defaults to today. The response includes similar_entries — any of the student's own past entries with a closely-matching title — mention it to the student rather than logging a silent duplicate. It also lists related: look-alike items in the student's paths, enrolled-course lessons and (when semantic matching is on) journal, each with match \"related\" or \"duplicate\". Reference a related item instead of re-explaining it; on a duplicate journal entry, fold the new content into the existing one by calling this tool with that entry_id and delete_journal_entry the new one, and tell the student. With entry_id an entry the student owns is edited and only the given fields change.",
		Scope:       ScopeJournal,
		Permission:  entries.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"entry_id":    map[string]any{"type": "string", "description": "Omit to create; set to edit that entry."},
				"entry_date":  map[string]any{"type": "string", "description": "YYYY-MM-DD, defaults to today on create."},
				"category":    map[string]any{"type": "string"},
				"subcategory": map[string]any{"type": "string"},
				"title":       map[string]any{"type": "string"},
				"content":     map[string]any{"type": "string"},
			},
		},
		TargetType: "journal_entry",
		// A create has no before-state (a revert deletes the new entry); an edit
		// snapshots the current entry (a revert restores it).
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			entryID := optString(args, "entry_id")
			if entryID == nil {
				return nil, nil
			}
			return rt.journalRepo.GetEntry(ctx, id.UserID, *entryID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if entryID := optString(args, "entry_id"); entryID != nil {
				return rt.journalRepo.UpdateEntry(ctx, id.UserID, *entryID, entries.UpdateEntryRequest{
					EntryDate:   optString(args, "entry_date"),
					Category:    optString(args, "category"),
					Subcategory: optString(args, "subcategory"),
					Title:       optString(args, "title"),
					Content:     optString(args, "content"),
				})
			}
			category, err := argString(args, "category")
			if err != nil {
				return nil, err
			}
			subcategory, err := argString(args, "subcategory")
			if err != nil {
				return nil, err
			}
			title, err := argString(args, "title")
			if err != nil {
				return nil, err
			}
			content, err := argString(args, "content")
			if err != nil {
				return nil, err
			}
			entry, err := rt.journalRepo.CreateEntry(ctx, id.UserID, entries.CreateEntryRequest{
				EntryDate: optString(args, "entry_date"), Category: category, Subcategory: subcategory, Title: title, Content: content,
			})
			if err != nil {
				return nil, err
			}
			similar, err := rt.journalRepo.FindSimilarEntries(ctx, id.UserID, entry.Title, entry.ID)
			if err != nil {
				return nil, err
			}
			// similar_entries above already carries the journal's trigram look-alikes; only the embedder adds
			// journal matches worth repeating in related (same meaning, different title).
			skip := relatedJournalEntry
			if rt.embedder != nil {
				skip = ""
			}
			hits, err := relatedContent(ctx, rt, id, []string{entry.Title}, []string{entry.Content}, []string{entry.ID}, skip)
			if err != nil {
				return nil, err
			}
			return journalCreateResult{CreateEntryResponse: entries.CreateEntryResponse{Entry: entry, SimilarEntries: similar}, Related: hits[0]}, nil
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if entry.BeforeState == nil {
				return rt.journalRepo.DeleteEntry(ctx, id.UserID, entry.TargetID)
			}
			var before entries.Entry
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.journalRepo.UpdateEntry(ctx, id.UserID, entry.TargetID, entries.UpdateEntryRequest{
				EntryDate: &before.EntryDate, Category: &before.Category, Subcategory: &before.Subcategory,
				Title: &before.Title, Content: &before.Content,
			})
			return err
		},
	},
	{
		Name:        "delete_journal_entry",
		Destructive: true,
		Description: "Permanently delete a journal entry the student owns.",
		Scope:       ScopeJournal,
		Permission:  entries.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"entry_id": map[string]any{"type": "string"}},
			"required":   []string{"entry_id"},
		},
		TargetType: "journal_entry",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			entryID, err := argString(args, "entry_id")
			if err != nil {
				return nil, err
			}
			return rt.journalRepo.GetEntry(ctx, id.UserID, entryID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			entryID, err := argString(args, "entry_id")
			if err != nil {
				return nil, err
			}
			if err := rt.journalRepo.DeleteEntry(ctx, id.UserID, entryID); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": true, "id": entryID}, nil
		},
		// Revert recreates the entry via CreateEntry, which mints a fresh id —
		// safe here since nothing else in the schema references a journal
		// entry by id (unlike paths' topic_tag orphan risk on delete_path_item).
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			var before entries.Entry
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.journalRepo.CreateEntry(ctx, id.UserID, entries.CreateEntryRequest{
				EntryDate: &before.EntryDate, Category: before.Category, Subcategory: before.Subcategory,
				Title: before.Title, Content: before.Content,
			})
			return err
		},
	},
	{
		Name:        "list_habits",
		Description: "List the student's habits and their check-off history for one calendar month, including the weekly rows that span into the prior month. month defaults to the current month.",
		Scope:       ScopeHabits,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"month": map[string]any{"type": "string", "description": "YYYY-MM, defaults to the current month."}},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			month := optStringOr(args, "month", time.Now().Format("2006-01"))
			return rt.habitSvc.MonthView(ctx, id.UserID, month)
		},
	},
	{
		Name:        "save_habit",
		Description: "Create a habit for the student to track, or change an existing one. Without habit_id a new habit is created: name and cadence (daily, weekly, monthly) are required; for a weekly habit, either set target_count above 1 (\"any N times a week\") or weekdays (specific days, Sunday=0..Saturday=6) — not both. With habit_id only color, icon and/or tags change (the only attributes changeable after creation) and only the given fields change.",
		Scope:       ScopeHabits,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"habit_id":      map[string]any{"type": "string", "description": "Omit to create; set to change that habit's color, icon or tags."},
				"name":          map[string]any{"type": "string", "description": "Create only."},
				"cadence":       map[string]any{"type": "string", "description": "Create only. One of: daily, weekly, monthly."},
				"target_count":  map[string]any{"type": "integer", "description": "Create only, weekly. 1-7. Defaults to 1."},
				"weekdays":      map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "description": "Create only, weekly. Sunday=0..Saturday=6."},
				"type":          map[string]any{"type": "string", "description": "Create only. One of: generic, gym, sleep, reading, custom. Defaults to generic."},
				"custom_fields": map[string]any{"type": "array", "items": map[string]any{"type": "object"}, "description": "Create only. Required when type is custom: [{key, label, kind}], kind one of text/number/textarea."},
				"color":         map[string]any{"type": "string", "description": "Update only. One of: blue, orange, aqua, yellow, magenta, green, violet, red."},
				"icon":          map[string]any{"type": "string"},
				"tags":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			},
		},
		TargetType: "habit",
		// A create has no before-state (a revert deletes the new habit); an update
		// snapshots the current habit (a revert restores its color, icon and tags).
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			habitID := optString(args, "habit_id")
			if habitID == nil {
				return nil, nil
			}
			return rt.habitSvc.Get(ctx, id.UserID, *habitID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if habitID := optString(args, "habit_id"); habitID != nil {
				req := habit.UpdateRequest{Icon: optString(args, "icon")}
				if c := optString(args, "color"); c != nil {
					color := habit.Color(*c)
					req.Color = &color
				}
				if _, ok := args["tags"]; ok {
					tags := argStringSlice(args, "tags")
					req.Tags = &tags
				}
				if err := rt.habitSvc.Update(ctx, id.UserID, *habitID, req); err != nil {
					return nil, err
				}
				return rt.habitSvc.Get(ctx, id.UserID, *habitID)
			}
			name, err := argString(args, "name")
			if err != nil {
				return nil, err
			}
			cadence, err := argString(args, "cadence")
			if err != nil {
				return nil, err
			}
			targetCount := 0
			if v, ok := args["target_count"].(float64); ok {
				targetCount = int(v)
			}
			var customFields []habit.CustomField
			if raw, ok := args["custom_fields"]; ok {
				b, err := json.Marshal(raw)
				if err != nil {
					return nil, fmt.Errorf("%q: %w", "custom_fields", err)
				}
				if err := json.Unmarshal(b, &customFields); err != nil {
					return nil, fmt.Errorf("custom_fields must be an array of {key, label, kind}: %w", err)
				}
			}
			return rt.habitSvc.Create(ctx, id.UserID, habit.CreateRequest{
				Name:         name,
				Cadence:      habit.Cadence(cadence),
				TargetCount:  targetCount,
				Weekdays:     argInt32Slice(args, "weekdays"),
				Type:         habit.HabitType(optStringOr(args, "type", "")),
				CustomFields: customFields,
				Icon:         optStringOr(args, "icon", ""),
				Tags:         argStringSlice(args, "tags"),
			})
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if entry.BeforeState == nil {
				return rt.habitSvc.Delete(ctx, id.UserID, entry.TargetID)
			}
			var before habit.Habit
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			return rt.habitSvc.Update(ctx, id.UserID, entry.TargetID, habit.UpdateRequest{
				Color: &before.Color, Icon: &before.Icon, Tags: &before.Tags,
			})
		},
	},
	{
		Name:        "delete_habit",
		Destructive: true,
		Description: "Permanently delete a habit the student owns, including its full check-off history.",
		Scope:       ScopeHabits,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"habit_id": map[string]any{"type": "string"}},
			"required":   []string{"habit_id"},
		},
		TargetType: "habit",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			habitID, err := argString(args, "habit_id")
			if err != nil {
				return nil, err
			}
			return rt.habitSvc.Get(ctx, id.UserID, habitID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			habitID, err := argString(args, "habit_id")
			if err != nil {
				return nil, err
			}
			if err := rt.habitSvc.Delete(ctx, id.UserID, habitID); err != nil {
				return nil, err
			}
			return map[string]any{"deleted": true, "id": habitID}, nil
		},
		// Revert recreates the habit via Create, which mints a fresh id and
		// drops its check-off history — same tradeoff delete_journal_entry's
		// revert makes, and nothing else in the schema references a habit by
		// id, so the new id is safe.
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			var before habit.Habit
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.habitSvc.Create(ctx, id.UserID, habit.CreateRequest{
				Name: before.Name, Cadence: before.Cadence, TargetCount: before.TargetCount,
				Weekdays: before.Weekdays, Type: before.Type, CustomFields: before.CustomFields,
				Icon: before.Icon, Tags: before.Tags,
			})
			return err
		},
	},
	{
		Name:        "set_habit_completion",
		Description: "Check off a habit for one period (a day, or the Monday of a week for weekly habits). Calling this again on an already-checked \"any N times a week\" habit adds another check-in, capped at its target_count.",
		Scope:       ScopeHabits,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"habit_id": map[string]any{"type": "string"},
				"period":   map[string]any{"type": "string", "description": "YYYY-MM-DD."},
			},
			"required": []string{"habit_id", "period"},
		},
		TargetType:  "habit_completion",
		BeforeState: completionBefore,
		Revert:      restoreCompletion,
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			habitID, err := argString(args, "habit_id")
			if err != nil {
				return nil, err
			}
			period, err := argString(args, "period")
			if err != nil {
				return nil, err
			}
			if err := rt.habitSvc.SetCompletion(ctx, id.UserID, habitID, period); err != nil {
				return nil, err
			}
			return map[string]any{"habit_id": habitID, "period": period, "completed": true}, nil
		},
	},
	{
		Name:        "clear_habit_completion",
		Destructive: true,
		Description: "Unmark a habit's check-off for one period.",
		Scope:       ScopeHabits,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"habit_id": map[string]any{"type": "string"},
				"period":   map[string]any{"type": "string", "description": "YYYY-MM-DD."},
			},
			"required": []string{"habit_id", "period"},
		},
		TargetType:  "habit_completion",
		BeforeState: completionBefore,
		Revert:      restoreCompletion,
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			habitID, err := argString(args, "habit_id")
			if err != nil {
				return nil, err
			}
			period, err := argString(args, "period")
			if err != nil {
				return nil, err
			}
			if err := rt.habitSvc.ClearCompletion(ctx, id.UserID, habitID, period); err != nil {
				return nil, err
			}
			return map[string]any{"habit_id": habitID, "period": period, "completed": false}, nil
		},
	},

	{
		Name:        "get_wiki_space",
		Description: "Read the org's wiki spaces (topic containers) visible to the connected user. Without slug it lists them; with slug it returns that space's metadata plus its full nested page tree (titles/slugs only, no content).",
		Scope:       ScopeWikiRead,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"slug": map[string]any{"type": "string", "description": "Optional; omit to list all spaces."}},
		},
		TargetType: "wiki_space",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			slug := optString(args, "slug")
			if slug == nil {
				return rt.wikiSvc.ListSpaces(ctx, id.OrgID, id.UserID, acc)
			}
			return rt.wikiSvc.GetSpace(ctx, id.OrgID, id.UserID, acc, *slug)
		},
	},
	{
		Name:        "search_wiki",
		Description: "Full-text search published wiki pages, optionally scoped to one space by slug. With similar=true, query is instead a draft title and/or summary and the result is existing pages already covering that topic by text similarity: call it BEFORE save_wiki_page when starting a page from scratch, to avoid a duplicate (save_wiki_page already runs this check on their own result).",
		Scope:       ScopeWikiRead,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query":   map[string]any{"type": "string"},
				"space":   map[string]any{"type": "string", "description": "Optional space slug to restrict the search to."},
				"similar": map[string]any{"type": "boolean", "description": "Match by title/summary similarity instead of full text; space is ignored."},
			},
			"required": []string{"query"},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			query, err := argString(args, "query")
			if err != nil {
				return nil, err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			if similar, _ := args["similar"].(bool); similar {
				return rt.wikiSvc.FindSimilarByText(ctx, id.OrgID, id.UserID, acc, query)
			}
			return rt.wikiSvc.Search(ctx, id.OrgID, id.UserID, acc, query, optString(args, "space"))
		},
	},
	{
		Name:        "get_wiki_page",
		Description: "Read a wiki page as an OKF (Open Knowledge Format) markdown document — YAML frontmatter (title, status, and any provenance/trust fields the page carries) followed by the page body in markdown. To edit it, copy this output, change what's needed, and pass the whole document back to save_wiki_page with page_id.",
		Scope:       ScopeWikiRead,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"page_id": map[string]any{"type": "string"}},
			"required":   []string{"page_id"},
		},
		TargetType: "wiki_page",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pageID, err := argString(args, "page_id")
			if err != nil {
				return nil, err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			md, err := rt.wikiSvc.GetPageOKF(ctx, id.OrgID, id.UserID, acc, pageID)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": pageID, "markdown": md}, nil
		},
	},
	{
		Name:        "get_wiki_knowledge_graph",
		Description: "Build a knowledge graph for one wiki space: every page as a node, and a directed edge for every markdown link from one page to another within the space (OKF SPEC.md §6.1 treats any link between concepts as an untyped relationship edge). Use this to see how a space's pages relate before deciding where new content belongs, or to find orphaned/isolated pages.",
		Scope:       ScopeWikiRead,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"space_slug": map[string]any{"type": "string"}},
			"required":   []string{"space_slug"},
		},
		TargetType: "wiki_space",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			spaceSlug, err := argString(args, "space_slug")
			if err != nil {
				return nil, err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			swt, err := rt.wikiSvc.GetSpace(ctx, id.OrgID, id.UserID, acc, spaceSlug)
			if err != nil {
				return nil, err
			}
			flat := wiki.FlattenTree(swt.Tree)
			pathIndex := wiki.PagePathIndex(swt.Tree)

			nodes := make([]map[string]any, 0, len(flat))
			for _, n := range flat {
				nodes = append(nodes, map[string]any{"id": n.ID, "title": n.Title, "slug": n.Slug})
			}

			edges := []map[string]any{}
			for _, n := range flat {
				md, err := rt.wikiSvc.GetPageOKF(ctx, id.OrgID, id.UserID, acc, n.ID)
				if err != nil {
					continue // a page that became unreadable mid-walk shouldn't fail the whole graph
				}
				seen := map[string]bool{}
				for _, m := range okfLinkPattern.FindAllStringSubmatch(md, -1) {
					to := wiki.LinkedPageID(m[1], swt.Space.Slug, pathIndex)
					if to != "" && to != n.ID && !seen[to] {
						seen[to] = true
						edges = append(edges, map[string]any{"from": n.ID, "to": to})
					}
				}
			}
			return map[string]any{"space": swt.Space.Name, "nodes": nodes, "edges": edges}, nil
		},
	},
	{
		Name:        "save_wiki_page",
		Description: "Create a wiki page, or replace an existing page's content, from an OKF markdown document (frontmatter + body — start from get_wiki_page's output, edit it, and pass the whole thing back). Without page_id a new page is created: space_id, title and markdown are required, parent_id optionally nests it. With page_id that page's content is replaced (markdown required). Requires manager permissions on the space (admin/instructor/mentor) and, for instructor/mentor updating, page ownership. The response includes possible_duplicates — other existing pages that look like they already cover this topic; check it before assuming this page is the only one on the subject.",
		Scope:       ScopeWikiWrite,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"page_id":   map[string]any{"type": "string", "description": "Omit to create a page; set to replace that page's content."},
				"space_id":  map[string]any{"type": "string", "description": "Create only."},
				"title":     map[string]any{"type": "string", "description": "Create only; on update the title comes from the markdown frontmatter."},
				"parent_id": map[string]any{"type": "string", "description": "Create only. Optional — nests the new page under an existing one."},
				"markdown":  map[string]any{"type": "string", "description": "A full OKF concept document: a YAML frontmatter block (--- ... ---) followed by the markdown body."},
			},
			"required": []string{"markdown"},
		},
		TargetType: "wiki_page",
		// A create has no before-state (a revert deletes the new page); an update
		// snapshots the current page (a revert restores it).
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pageID := optString(args, "page_id")
			if pageID == nil {
				return nil, nil
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			return rt.wikiSvc.GetPage(ctx, id.OrgID, id.UserID, acc, *pageID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if optString(args, "page_id") != nil {
				pageID, err := argString(args, "page_id")
				if err != nil {
					return nil, err
				}
				markdown, err := argString(args, "markdown")
				if err != nil {
					return nil, err
				}
				acc, err := resolveWikiAccess(ctx, rt, id)
				if err != nil {
					return nil, err
				}
				title, status, okfMeta, content, err := wiki.FromOKFMarkdown(markdown)
				if err != nil {
					return nil, fmt.Errorf("markdown must be a full OKF document (frontmatter + body), like get_wiki_page returns: %w", err)
				}
				stamped, err := wiki.StampGenerated(okfMeta, wiki.ActorMCP)
				if err != nil {
					return nil, err
				}
				req := wiki.UpdatePageRequest{Content: &content, Status: status, OKFMetadata: &stamped}
				if title != "" {
					req.Title = &title
				}
				saved, err := rt.wikiSvc.UpdatePage(ctx, id.OrgID, id.UserID, acc, pageID, req)
				if err != nil {
					return nil, err
				}
				return withDuplicateCheck(ctx, rt, id.OrgID, id.UserID, acc, saved), nil
			}
			spaceID, err := argString(args, "space_id")
			if err != nil {
				return nil, err
			}
			title, err := argString(args, "title")
			if err != nil {
				return nil, err
			}
			markdown, err := argString(args, "markdown")
			if err != nil {
				return nil, err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			p, err := rt.wikiSvc.CreatePage(ctx, id.OrgID, id.UserID, acc, spaceID, wiki.CreatePageRequest{
				Title: title, ParentID: optString(args, "parent_id"),
			})
			if err != nil {
				return nil, err
			}

			// From here on, any failure must delete the page CreatePage
			// already committed above — otherwise a rejected/malformed
			// markdown submission leaves a stray empty page behind in the
			// space instead of the call cleanly failing as a whole.
			fail := func(err error) (any, error) {
				_ = rt.wikiSvc.DeletePage(ctx, id.OrgID, id.UserID, acc, p.ID)
				return nil, err
			}

			_, status, okfMeta, content, err := wiki.FromOKFMarkdown(markdown)
			if err != nil {
				return fail(fmt.Errorf("markdown must be a full OKF document (frontmatter + body), like get_wiki_page returns: %w", err))
			}
			stamped, err := wiki.StampGenerated(okfMeta, wiki.ActorMCP)
			if err != nil {
				return fail(err)
			}
			saved, err := rt.wikiSvc.UpdatePage(ctx, id.OrgID, id.UserID, acc, p.ID, wiki.UpdatePageRequest{
				Content: &content, Status: status, OKFMetadata: &stamped,
			})
			if err != nil {
				return fail(err)
			}
			return withDuplicateCheck(ctx, rt, id.OrgID, id.UserID, acc, saved), nil
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return err
			}
			if entry.BeforeState == nil {
				return rt.wikiSvc.DeletePage(ctx, id.OrgID, id.UserID, acc, entry.TargetID)
			}
			var before wiki.PageDetail
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			content := before.Content
			meta := before.OKFMetadata
			_, err = rt.wikiSvc.UpdatePage(ctx, id.OrgID, id.UserID, acc, entry.TargetID, wiki.UpdatePageRequest{
				Title: &before.Title, Content: &content, Status: &before.Status, OKFMetadata: &meta,
			})
			return err
		},
	},
	{
		Name:        "move_wiki_page",
		Description: "Reparent a wiki page — nest it under a new parent, move it back to the space root, or reorder it among its siblings. Use this to organize already-created pages into a folder-like hierarchy (save_wiki_page only accepts parent_id at creation time; this is how to fix it up afterward, e.g. grouping several flat top-level pages on the same topic under one of them).",
		Scope:       ScopeWikiWrite,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"page_id":     map[string]any{"type": "string"},
				"parent_id":   map[string]any{"type": "string", "description": "The page to nest under. Omit or pass an empty string to move it to the space root."},
				"order_index": map[string]any{"type": "integer", "description": "Position among its new siblings, 0-based. Defaults to 0."},
			},
			"required": []string{"page_id"},
		},
		TargetType: "wiki_page",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pageID, err := argString(args, "page_id")
			if err != nil {
				return nil, err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			return rt.wikiSvc.GetPage(ctx, id.OrgID, id.UserID, acc, pageID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pageID, err := argString(args, "page_id")
			if err != nil {
				return nil, err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			orderIndex := optInt(args, "order_index", 0)
			req := wiki.UpdatePageRequest{OrderIndex: &orderIndex, ClearParent: true}
			if parentID := optString(args, "parent_id"); parentID != nil && *parentID != "" {
				req.ParentID, req.ClearParent = parentID, false
			}
			saved, err := rt.wikiSvc.UpdatePage(ctx, id.OrgID, id.UserID, acc, pageID, req)
			if err != nil {
				return nil, err
			}
			return newWikiPageResult(saved), nil
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			var before wiki.PageDetail
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return err
			}
			_, err = rt.wikiSvc.UpdatePage(ctx, id.OrgID, id.UserID, acc, entry.TargetID, wiki.UpdatePageRequest{
				ParentID: before.ParentID, ClearParent: before.ParentID == nil, OrderIndex: &before.OrderIndex,
			})
			return err
		},
	},
}

// wikiPageResult is the confirmation save_wiki_page
// return over MCP. It deliberately omits wiki.Page's Content field (the
// full TipTap/ProseMirror JSON tree): the calling AI already has the
// markdown it just wrote (or read via get_wiki_page), so echoing the
// converted JSON back on every create/update only multiplies token cost —
// for a large note it can dwarf the markdown that was actually sent.
// "id" stays at the JSON top level — extractTargetID's fallback reads
// result["id"] for save_wiki_page, since neither tool's
// args are among the special-cased id keys (action_log.go).
type wikiPageResult struct {
	ID                 string             `json:"id"`
	SpaceID            string             `json:"space_id"`
	ParentID           *string            `json:"parent_id,omitempty"`
	Title              string             `json:"title"`
	Slug               string             `json:"slug"`
	OrderIndex         int                `json:"order_index"`
	Status             string             `json:"status"`
	Emoji              *string            `json:"emoji,omitempty"`
	Version            int                `json:"version"`
	CreatedBy          string             `json:"created_by"`
	UpdatedBy          *string            `json:"updated_by,omitempty"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
	OKFMetadata        json.RawMessage    `json:"okf_metadata,omitempty"`
	PossibleDuplicates []wiki.SimilarPage `json:"possible_duplicates,omitempty"`
}

func newWikiPageResult(p wiki.Page) wikiPageResult {
	return wikiPageResult{
		ID: p.ID, SpaceID: p.SpaceID, ParentID: p.ParentID, Title: p.Title, Slug: p.Slug,
		OrderIndex: p.OrderIndex, Status: p.Status, Emoji: p.Emoji, Version: p.Version,
		CreatedBy: p.CreatedBy, UpdatedBy: p.UpdatedBy, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		OKFMetadata: p.OKFMetadata,
	}
}

// withDuplicateCheck runs FindSimilarToPage against the just-saved page and
// attaches the result, so save_wiki_page surface likely
// duplicates in the same round trip instead of requiring a follow-up call
// to search_wiki (similar=true). A lookup failure here is logged away, not
// fatal — the save itself already succeeded.
func withDuplicateCheck(ctx context.Context, rt *Router, orgID, userID string, acc wiki.Access, p wiki.Page) any {
	result := newWikiPageResult(p)
	dupes, err := rt.wikiSvc.FindSimilarToPage(ctx, orgID, userID, acc, p.ID)
	if err != nil {
		return result
	}
	result.PossibleDuplicates = dupes
	return result
}

// resolveWikiAccess resolves the connected user's wiki Access from their live
// permission set — mcpIdentity carries only OrgID/UserID (see mcp_auth.go),
// so nothing cached in a token is trusted. A caller who is no longer an
// active member is refused.
func resolveWikiAccess(ctx context.Context, rt *Router, id mcpIdentity) (wiki.Access, error) {
	if _, ok := middleware.LiveOrgRole(ctx, rt.pool, id.UserID, id.OrgID); !ok {
		return wiki.Access{}, fmt.Errorf("mcpconnect: not an active member of this org")
	}
	acc, err := wiki.ResolveAccess(ctx, rt.perms, id.UserID, id.OrgID)
	if err != nil {
		return wiki.Access{}, fmt.Errorf("mcpconnect: %w", err)
	}
	return acc, nil
}

// mcpPathItem is the slim item row MCP tools return: the web UI's paths.PathItem minus what an AI can't
// use or already knows (path_id — the call named the path; created_at; external_url, order_index and the per-day metadata, which the AI never needs to act on a row; the per-review timestamp list —
// review_count says how many; the opaque TipTap notes — has_notes says whether any exist), with false /
// empty flags omitted. A path can run to hundreds of rows, so every dropped key is multiplied.
type mcpPathItem struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	Ref              string     `json:"ref"` // "topic_tag|category|difficulty", see itemRef
	Status           string     `json:"status"`
	SolvedAt         *time.Time `json:"solved_at,omitempty"`
	RevisionAt       *time.Time `json:"revision_at,omitempty"`
	ReviewCount      int        `json:"review_count,omitempty"`
	HasNotes         bool       `json:"has_notes,omitempty"`
	IsStarred        bool       `json:"is_starred,omitempty"`
	NoRevision       bool       `json:"no_revision,omitempty"`
	SolvedElsewhere  bool       `json:"solved_elsewhere,omitempty"`
	GroupPath        []string   `json:"group_path,omitempty"`
	Description      *string    `json:"description,omitempty"`
	ItemType         *string    `json:"item_type,omitempty"`
	ResourceType     *string    `json:"resource_type,omitempty"`
	ResourceID       *string    `json:"resource_id,omitempty"`
	ResourceTitle    *string    `json:"resource_title,omitempty"`
	ResourceSlug     *string    `json:"resource_slug,omitempty"`
	EstimatedMinutes *int       `json:"estimated_minutes,omitempty"`
	DayOffset        *int       `json:"day_offset,omitempty"`
	CueText          *string    `json:"cue_text,omitempty"`
	DueOn            *string    `json:"due_on,omitempty"`
}

// mcpPathSummary is list_paths' row: just enough to pick a path and see its progress. The full Path
// (description, group_meta, topics, schedule fields) is the web UI's shape and cost ~1KB per path.
type mcpPathSummary struct {
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	Category    *string `json:"category,omitempty"`
	Role        string  `json:"role"`
	ItemCount   int     `json:"item_count"`
	SolvedCount int     `json:"solved_count"`
	PausedSince *string `json:"paused_since,omitempty"`
	DaysBehind  int     `json:"days_behind,omitempty"`
}

// itemRef folds topic_tag, category and difficulty into one "tag|category|difficulty" string (empty
// segments kept so positions stay fixed) — three JSON keys per row saved across hundreds of rows.
func itemRef(it paths.PathItem) string {
	parts := [3]string{it.TopicTag}
	if it.Category != nil {
		parts[1] = *it.Category
	}
	if it.Difficulty != nil {
		parts[2] = *it.Difficulty
	}
	return strings.Join(parts[:], "|")
}

func mcpPathItems(items []paths.PathItem) []mcpPathItem {
	out := make([]mcpPathItem, len(items))
	for i, it := range items {
		md, _ := wiki.TipTapToMarkdown(it.Notes)
		out[i] = mcpPathItem{
			ID: it.ID, Title: it.Title, Ref: itemRef(it),
			Status:   it.Status,
			SolvedAt: it.SolvedAt, RevisionAt: it.RevisionAt, ReviewCount: it.ReviewCount,
			HasNotes: strings.TrimSpace(md) != "", IsStarred: it.IsStarred, NoRevision: it.NoRevision,
			SolvedElsewhere: it.SolvedElsewhere, GroupPath: it.GroupPath, Description: it.Description,
			ItemType: it.ItemType, ResourceType: it.ResourceType, ResourceID: it.ResourceID,
			ResourceTitle: it.ResourceTitle, ResourceSlug: it.ResourceSlug, EstimatedMinutes: it.EstimatedMinutes,
			DayOffset: it.DayOffset, CueText: it.CueText, DueOn: it.DueOn,
		}
	}
	return out
}

var okfLinkPattern = regexp.MustCompile(`\]\(([^)]+)\)`)

// qualityFromBool maps the boolean grading a caller of mark_revision_result
// has (right/wrong) onto an SM-2 quality grade: 2 ("Good") on a correct
// answer, 0 ("Again") on a wrong one. Reviewed: this is a deliberate
// simplification, not a gap — a caller with finer-grained recall (hesitated
// but got it right, etc.) already has an escape hatch: call
// POST /api/srs/review directly with a real 0-3 quality instead of this tool.
func qualityFromBool(wasCorrect bool) int {
	if wasCorrect {
		return 2
	}
	return 0
}

// optStringOr returns args[key] as a string, or def if absent/empty — for
// optional non-pointer string fields where the callee expects a plain ""
// sentinel rather than a *string.
func optStringOr(args map[string]any, key, def string) string {
	if v, ok := args[key].(string); ok && v != "" {
		return v
	}
	return def
}

// optIntPtr returns args[key] as an int, or nil if absent or not a number (JSON numbers decode as float64).
func optIntPtr(args map[string]any, key string) *int {
	v, ok := args[key].(float64)
	if !ok {
		return nil
	}
	n := int(v)
	return &n
}

// optInt returns args[key] as an int, or def if absent — JSON-RPC numeric
// arguments decode as float64, so this is the numeric counterpart to
// optStringOr (e.g. create_interview_prep_plan's question_count).
func optInt(args map[string]any, key string, def int) int {
	if v, ok := args[key].(float64); ok {
		return int(v)
	}
	return def
}

func findTool(name string) (mcpTool, bool) {
	for _, t := range tools {
		if t.Name == name {
			return t, true
		}
	}
	return mcpTool{}, false
}

// callerPermissions returns the caller's effective permission codes in the
// connection's org (authz.Service, Redis-cached), refusing a caller who is no
// longer an active member — so a removed member's still-valid token cannot
// reach even the permActiveMember tools.
func (rt *Router) callerPermissions(ctx context.Context, id mcpIdentity) (map[string]bool, error) {
	if _, ok := middleware.LiveOrgRole(ctx, rt.pool, id.UserID, id.OrgID); !ok {
		return nil, errNotOrgMember
	}
	list, err := rt.perms.GetEffectivePermissions(ctx, id.UserID, id.OrgID)
	if err != nil {
		return nil, fmt.Errorf("mcpconnect.callerPermissions: %w", err)
	}
	codes := make(map[string]bool, len(list))
	for _, c := range list {
		codes[c] = true
	}
	return codes, nil
}

// toolPermitted is the single permission gate for every tool: tools/call
// and tools/list both route through it. Wiki tools mirror the REST front
// gate exactly — content.wiki, or membership of any project workspace in the
// org (wiki.IsProjectMember); the wiki service's per-space ACL still applies
// inside the tool.
func (rt *Router) toolPermitted(ctx context.Context, id mcpIdentity, codes map[string]bool, t mcpTool) (bool, error) {
	switch {
	case t.Permission == "":
		return false, nil
	case t.Permission == permActiveMember, codes[t.Permission]:
		return true, nil
	case t.Permission == wiki.PermAccess:
		member, err := wiki.IsProjectMember(ctx, rt.pool, id.UserID, id.OrgID)
		if err != nil {
			return false, fmt.Errorf("mcpconnect.toolPermitted: %w", err)
		}
		return member, nil
	}
	return false, nil
}

// scopeFeature maps a scope to the feature flag that also gates its REST routes,
// so a feature switched off for the caller's org or account disappears from MCP too.
// Scopes absent here are not flag-gated.
var scopeFeature = map[string]string{
	ScopeInterviewPrep: "practice_ai",
	ScopeSystemDesign:  "system_design",
	ScopeWikiRead:      "wiki",
	ScopeWikiWrite:     "wiki",
}

// callerEntitlements returns the feature keys the caller is entitled to in the connection's org.
func (rt *Router) callerEntitlements(ctx context.Context, id mcpIdentity) ([]string, error) {
	cfg, err := rt.features.Resolve(ctx, id.UserID, id.OrgID)
	if err != nil {
		return nil, fmt.Errorf("mcpconnect.callerEntitlements: %w", err)
	}
	return cfg.Entitlements, nil
}

// toolFeatureOn reports whether t's feature flag (if any) is in the entitled set.
func toolFeatureOn(entitled []string, t mcpTool) bool {
	key, gated := scopeFeature[t.Scope]
	if t.Feature != "" {
		key, gated = t.Feature, true
	}
	return !gated || slices.Contains(entitled, key)
}

// callTool enforces the connection's granted scope and the caller's
// permission code (toolPermitted) before invoking a tool —
// the single choke point every /mcp tools/call request passes through. This
// is also where every call gets logged to mcp_action_log (before-state
// captured first, so a later revert can restore it) — one instrumentation
// point covers every tool instead of repeating it in each Call closure.
func (rt *Router) callTool(ctx context.Context, id mcpIdentity, name string, args map[string]any) (json.RawMessage, error) {
	tool, ok := findTool(name)
	if !ok {
		return nil, fmt.Errorf("unknown tool %q", name)
	}
	if !id.hasScope(tool.Scope) {
		return nil, errMissingScope
	}
	codes, err := rt.callerPermissions(ctx, id)
	if err != nil {
		return nil, err
	}
	ok, err = rt.toolPermitted(ctx, id, codes, tool)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errMissingPermission
	}
	entitled, err := rt.callerEntitlements(ctx, id)
	if err != nil {
		return nil, err
	}
	if !toolFeatureOn(entitled, tool) {
		return nil, errFeatureDisabled
	}

	if confirmed, _ := args[confirmArg].(bool); tool.Destructive && !confirmed {
		return nil, errConfirmationRequired
	}

	if err := rt.resolvePathSlugs(ctx, args); err != nil {
		return nil, err
	}

	var before any
	if tool.BeforeState != nil {
		var err error
		before, err = tool.BeforeState(ctx, rt, id, args)
		if err != nil {
			return nil, fmt.Errorf("mcpconnect.callTool: %w", err)
		}
	}

	result, err := tool.Call(ctx, rt, id, args)
	if err != nil {
		return nil, fmt.Errorf("mcpconnect.callTool: %w", err)
	}

	rt.logAction(ctx, id, tool, args, before, result)
	return json.Marshal(result)
}

const (
	argPathID   = "path_id"
	argPathSlug = "path_slug"
)

// resolvePathSlugs rewrites every path_slug in args (top level and inside
// nested items/mistakes objects) into the path_id the tools consume, so clients
// can name a path by its slug and skip a list_paths round trip. A slug only
// maps to an id: each tool still runs its own access check on that id.
func (rt *Router) resolvePathSlugs(ctx context.Context, v any) error {
	switch x := v.(type) {
	case map[string]any:
		if slug, ok := x[argPathSlug].(string); ok && slug != "" {
			if existing, _ := x[argPathID].(string); existing == "" {
				p, err := rt.pathsRepo.GetPathBySlug(ctx, slug)
				if err != nil {
					return fmt.Errorf("mcpconnect.resolvePathSlugs: path %q: %w", slug, err)
				}
				x[argPathID] = p.ID
			}
			delete(x, argPathSlug)
		}
		for _, child := range x {
			if err := rt.resolvePathSlugs(ctx, child); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range x {
			if err := rt.resolvePathSlugs(ctx, child); err != nil {
				return err
			}
		}
	}
	return nil
}

// learningContext is get_learning_context's reply: the course context plus today's plan.
type learningContext struct {
	courses.LearningContext
	TodayPlan []paths.DayPlan `json:"today_plan"`
}

// dueRevision is one get_due_revisions row; Source says which of Card (mistake) or Item (path_item) is set.
type dueRevision struct {
	Source string
	Card   *srs.Card
	Item   *paths.DueRevision
}

// MarshalJSON flattens the card or item next to the source tag, so a mistake row keeps its old card shape.
func (d dueRevision) MarshalJSON() ([]byte, error) {
	var inner any = d.Item
	if d.Card != nil {
		inner = d.Card
	}
	b, err := json.Marshal(inner)
	if err != nil {
		return nil, err
	}
	tag, _ := json.Marshal(d.Source)
	return append(append([]byte(`{"source":`), tag...), append([]byte(`,`), b[1:]...)...), nil
}

// studyDate is the date argument of log_study_day, or the student's local today.
func (rt *Router) studyDate(ctx context.Context, id mcpIdentity, args map[string]any) (string, error) {
	if d := optString(args, "date"); d != nil {
		if _, err := time.Parse(time.DateOnly, *d); err != nil {
			return "", fmt.Errorf("mcpconnect: date must be YYYY-MM-DD")
		}
		return *d, nil
	}
	loc, err := usertz.Location(ctx, rt.pool, id.UserID)
	if err != nil {
		return "", err
	}
	return time.Now().In(loc).Format(time.DateOnly), nil
}
