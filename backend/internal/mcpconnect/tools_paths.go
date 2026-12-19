package mcpconnect

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/topics"
)

// paths tools of the AI connector; assembled into tools in tools.go.
var pathsTools = []mcpTool{
	{
		Name:        "get_today_plan",
		Description: "Today's study plan, in the student's timezone: per path they follow with a start date, the current day's items (topic_tag, title, cue, estimated_minutes, skill, their notes) plus items carried over. An unfinished day pauses the path (paused, paused_since, days_behind), so nothing piles up: be gentle, never scold. Ask for a one-line recall before marking an item done.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, _ map[string]any) (any, error) {
			return rt.pathsRepo.TodayPlan(ctx, id.OrgID, id.UserID, time.Now())
		},
	},
	{
		Name:        "log_study_day",
		Description: "Write the study log of a followed path for a date (default today): creates that day's path-linked entry or replaces its content (one per path per day). Notes on a single item go to update_problem_progress instead.",
		Scope:       ScopeJournal,
		Permission:  entries.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path_id": map[string]any{"type": "string", "description": "A learning path the student follows (from get_paths)."},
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
		Description: "Accepted study buddies' progress on one path: done of total, current day, today planned vs done, a 14-day grid, and their item notes only if they share them.",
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
		Name:        "list_paths",
		Description: "Paths the student owns or subscribes to: slug, name, category, role, item_count, solved_count, paused_since, days_behind. public=true lists the system catalog (Striver's A2Z, NeetCode 150, Blind 75, Grind 169) to subscribe to or fork. Check it before creating or subscribing.",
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
		Description: "A viewable path's metadata by slug: id, name, description, item count, whether the student tracks it. Every path argument also accepts path_slug.",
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
		Description: "Every item of a path the student can access, with their status, revision date and star. ref is \"topic_tag|category|difficulty\"; has_notes says a note exists. A path can be 100KB+: pass query (matches title or topic_tag) to find items. path.id is the path_id write tools take.",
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
				if topics.IsDone(it.Status) {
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
		Description: "A new empty path owned by the student. If one of theirs has a near-identical name nothing is created: the result has created=false, that path and similar_paths; use it. force_new=true only when they explicitly want a second path.",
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
		Description: "Rename, redescribe or set duration_days (1 to 1095, 0 clears) of an owned path; only given fields change.",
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
		Description: "An owned path with its items and everyone's subscriptions; system paths cannot be deleted.",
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
		Description: "A new owned path holding the items of path_ids, deduped by topic_tag (a snapshot), minus exclude_topic_tags.",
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
		Description: "subscribed=true pins a path (typically a system one) to the student's tab bar, false removes it; owned paths are unaffected.",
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
		Description: "The student's revision intervals for one path, days per step, default [1,3,5,7].",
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
		Description: "Set a path's revision_intervals: 1 to 10 steps of 1 to 365 days, e.g. [1,3,5,7]. Every solved item's next revision is re-dated.",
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
		Description: "The ONE tool for a student's progress on an item of any subject (problem, lesson, reading, practice task) by topic_tag — shared across every path containing it. Send every change for every item in a single call (several problems: use the items array, one entry each), all saved atomically; every field except topic_tag is optional: status (new, learning, gap, stuck, taught, fixed, known, mastered, suppressed; taught, fixed, known and mastered are done, gap means revisit; it is the topic's one status, shared with the notebook — path_id is then required for a done status), notes_markdown (the note body as plain markdown, replaces the existing note; ask the student for a one-line recall first. The note sits on the item card, which already shows the title, difficulty, category and link: never start with a title heading or repeat the problem name, difficulty, category or a Complexity line unless the student asks; write only their idea, gotchas, code and recall cue), revision_at (RFC3339 — sets the next revision date; with a done status it replaces the computed first date), reviewed (true = the student just revised an already-done item: records a revision dated reviewed_at, default now and never in the future, and dates the next step per the path's schedule; needs path_id), starred (bookmark on/off). Typical finish of a problem: status \"known\" + path_id + notes_markdown in one call.",
		Scope:       ScopePaths,
		Permission:  paths.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"topic_tag":      map[string]any{"type": "string"},
				"status":         map[string]any{"type": "string", "description": "One of: new, learning, gap, stuck, taught, fixed, known, mastered, suppressed. Done = taught, fixed, known or mastered; gap = revisit."},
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
}
