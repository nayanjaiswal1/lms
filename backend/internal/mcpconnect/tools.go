package mcpconnect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/calendar"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/habit"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/mistakes"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/usertz"
	"github.com/mindforge/backend/internal/wiki"
)

const confirmArg = "confirm"

var (
	errMissingScope      = errors.New("mcpconnect: connection is missing a required scope")
	errMissingPermission = errors.New("mcpconnect: your role in this organization does not allow this tool")
	errNotOrgMember      = errors.New("mcpconnect: not an active member of this org")
	errFeatureDisabled   = errors.New("mcpconnect: this feature is turned off for your organization")

	errConfirmationRequired = errors.New("mcpconnect: this tool permanently deletes data. Ask the user to confirm, then call it again with \"confirm\": true")
)

const permActiveMember = "active_member"

type mcpTool struct {
	Name string

	Description string
	Scope       string

	Permission string

	Feature string

	Destructive bool
	InputSchema map[string]any
	Call        func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error)

	TargetType string

	BeforeState func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error)

	Revert func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error
}

func argString(args map[string]any, key string) (string, error) {
	v, ok := args[key].(string)
	if !ok || v == "" {
		return "", fmt.Errorf("missing required argument %q", key)
	}
	return v, nil
}

func optString(args map[string]any, key string) *string {
	v, ok := args[key].(string)
	if !ok || v == "" {
		return nil
	}
	return &v
}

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

func entryArgString(entry ActionLogEntry, key string) (string, bool) {
	m, ok := entry.Args.(map[string]any)
	if !ok {
		return "", false
	}
	v, ok := m[key].(string)
	return v, ok
}

const maxProgressItems = 20

type progressSnapshot struct {
	TopicTag string          `json:"topic_tag"`
	Before   *paths.PathItem `json:"before"`
}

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
			req.TopicTag = tag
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

var tools = slices.Concat(calendarTools, journalTools, learningTools, pathsTools, wikiTools)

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

type mcpPathItem struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	Ref              string     `json:"ref"`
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

func qualityFromBool(wasCorrect bool) int {
	if wasCorrect {
		return 2
	}
	return 0
}

func optStringOr(args map[string]any, key, def string) string {
	if v, ok := args[key].(string); ok && v != "" {
		return v
	}
	return def
}

func optIntPtr(args map[string]any, key string) *int {
	v, ok := args[key].(float64)
	if !ok {
		return nil
	}
	n := int(v)
	return &n
}

func optInt(args map[string]any, key string, def int) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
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

var scopeFeature = map[string]string{
	ScopeInterviewPrep: "interview_prep",
	ScopeWikiRead:      "wiki",
}

func (rt *Router) callerEntitlements(ctx context.Context, id mcpIdentity) ([]string, error) {
	cfg, err := rt.features.Resolve(ctx, id.UserID, id.OrgID)
	if err != nil {
		return nil, fmt.Errorf("mcpconnect.callerEntitlements: %w", err)
	}
	return cfg.Entitlements, nil
}

func toolFeatureOn(entitled []string, t mcpTool) bool {
	key, gated := scopeFeature[t.Scope]
	if t.Feature != "" {
		key, gated = t.Feature, true
	}
	return !gated || slices.Contains(entitled, key)
}

func (rt *Router) callTool(ctx context.Context, id mcpIdentity, name string, args map[string]any) (json.RawMessage, error) {
	tool, err := resolveOp(name, args)
	if err != nil {
		return nil, err
	}
	if tool.Call == nil {
		out, err := rt.apply(ctx, id, args)
		if err != nil {
			return nil, err
		}
		return json.Marshal(out)
	}
	return rt.callOp(ctx, id, tool, args)
}

func (rt *Router) callOp(ctx context.Context, id mcpIdentity, tool mcpTool, args map[string]any) (json.RawMessage, error) {
	if !id.hasScope(tool.Scope) {
		return nil, errMissingScope
	}
	codes, err := rt.callerPermissions(ctx, id)
	if err != nil {
		return nil, err
	}
	ok, err := rt.toolPermitted(ctx, id, codes, tool)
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

func (rt *Router) resolvePathSlugs(ctx context.Context, v any) error {
	switch x := v.(type) {
	case map[string]any:
		if slug, ok := x[argPathSlug].(string); ok && slug != "" {
			if existing, _ := x[argPathID].(string); existing == "" {
				p, err := rt.pathsRepo.GetPathBySlug(ctx, slug)
				if err != nil {
					return fmt.Errorf("no path with slug %q: %w", slug, err)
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

type learningContext struct {
	courses.LearningContext
	TodayPlan []paths.DayPlan `json:"today_plan"`
}

const (
	defaultRevisionLimit = 20
	maxRevisionLimit     = 100
)

type dueMistakeCard struct {
	CardID         string     `json:"card_id"`
	Front          string     `json:"front"`
	Back           string     `json:"back"`
	DueDate        string     `json:"due_date"`
	IntervalDays   int        `json:"interval_days"`
	Repetitions    int        `json:"repetitions"`
	Lapses         int        `json:"lapses"`
	LastReviewedAt *time.Time `json:"last_reviewed_at,omitempty"`
}

type dueRevisions struct {
	MistakeCards []dueMistakeCard    `json:"mistake_cards"`
	PathItems    []paths.DueRevision `json:"path_items"`
	Total        int                 `json:"total"`
	NextOffset   *int                `json:"next_offset,omitempty"`
}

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
