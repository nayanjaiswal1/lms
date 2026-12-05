package mcpconnect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/mindforge/backend/internal/dedupe"
	"github.com/mindforge/backend/internal/paths"
)

func pathItemFields() map[string]any {
	return map[string]any{
		"title":             map[string]any{"type": "string", "description": "1 to 200 characters."},
		"category":          map[string]any{"type": "string", "description": "Up to 100 characters."},
		"difficulty":        map[string]any{"type": "string", "description": "One of: easy, medium, hard."},
		"external_url":      map[string]any{"type": "string", "description": "http:// or https:// link. On update, an empty string clears it."},
		"description":       map[string]any{"type": "string", "description": "Up to 2000 characters."},
		"item_type":         map[string]any{"type": "string", "description": "One of: course, lab, dsa_problem, project, reading, quiz."},
		"group_path":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "[] (no group), [\"Week 1\"] (a phase) or [\"Week 1\", \"Arrays\"] (phase and milestone). Names must not contain \"/\"."},
		"day_offset":        map[string]any{"type": "integer", "description": "Planned day, 0-based: day 1 is 0, day 14 is 13. Items without a day show under \"Unspecified\". On update, null clears it."},
		"cue_text":          map[string]any{"type": "string", "description": "When or where the item fits that day, e.g. \"after breakfast\". Up to 200 characters."},
		"estimated_minutes": map[string]any{"type": "integer", "description": "Minutes the item takes, 1 to 1440. On update, null clears it."},
	}
}

func batchSchema(key string, entry map[string]any) map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path_id": map[string]any{"type": "string"},
			key:       map[string]any{"type": "array", "minItems": 1, "maxItems": paths.MaxBatchItems, "items": entry},
		},
		"required": []string{"path_id", key},
	}
}

func argBatch[T any](args map[string]any, key string) ([]T, error) {
	raw, ok := args[key]
	if !ok {
		return nil, fmt.Errorf("missing required argument %q", key)
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("%q: %w", key, err)
	}
	var out []T
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return nil, fmt.Errorf("%q must be an array of objects: %w", key, err)
	}
	if len(out) == 0 || len(out) > paths.MaxBatchItems {
		return nil, fmt.Errorf("%q must hold 1 to %d entries, got %d", key, paths.MaxBatchItems, len(out))
	}
	return out, nil
}

func batchErrors(key string, i int, fields map[string]string) error {
	names := make([]string, 0, len(fields))
	for f := range fields {
		names = append(names, f)
	}
	sort.Strings(names)
	msgs := make([]string, len(names))
	for n, f := range names {
		msgs[n] = fmt.Sprintf("%s: %s", f, fields[f])
	}
	return fmt.Errorf("invalid %s[%d]: %s", key, i+1, strings.Join(msgs, "; "))
}

type pathItemsResult struct {
	Items    []mcpPathItem `json:"items"`
	Warnings []string      `json:"warnings"`
}

func itemsByID(ctx context.Context, rt *Router, pathID, userID string) ([]paths.PathItem, map[string]paths.PathItem, error) {
	items, err := rt.pathsRepo.ListItemsWithProgress(ctx, pathID, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("mcpconnect.itemsByID: %w", err)
	}
	byID := make(map[string]paths.PathItem, len(items))
	for _, it := range items {
		byID[it.ID] = it
	}
	return items, byID, nil
}

func pickItems(byID map[string]paths.PathItem, pathID string, ids []string) ([]paths.PathItem, error) {
	out := make([]paths.PathItem, 0, len(ids))
	for _, id := range ids {
		it, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("mcpconnect: item %q not found in path %q", id, pathID)
		}
		out = append(out, it)
	}
	return out, nil
}

func beforeItems(ids func(args map[string]any) ([]string, error)) func(context.Context, *Router, mcpIdentity, map[string]any) (any, error) {
	return func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
		pathID, err := argString(args, "path_id")
		if err != nil {
			return nil, err
		}
		if err := requirePathOwner(ctx, rt, id.UserID, pathID); err != nil {
			return nil, err
		}
		want, err := ids(args)
		if err != nil {
			return nil, err
		}
		_, byID, err := itemsByID(ctx, rt, pathID, id.UserID)
		if err != nil {
			return nil, err
		}
		return pickItems(byID, pathID, want)
	}
}

func updateItemIDs(args map[string]any) ([]string, error) {
	ups, err := argBatch[paths.ItemUpdate](args, "updates")
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(ups))
	for i, u := range ups {
		if u.ItemID == "" {
			return nil, fmt.Errorf("invalid updates[%d]: item_id is required", i+1)
		}
		ids[i] = u.ItemID
	}
	return ids, nil
}

func deleteItemIDs(args map[string]any) ([]string, error) {
	ids := argStringSlice(args, "item_ids")
	if len(ids) == 0 || len(ids) > paths.MaxBatchItems {
		return nil, fmt.Errorf("\"item_ids\" must hold 1 to %d ids, got %d", paths.MaxBatchItems, len(ids))
	}
	return ids, nil
}

func decodeAfterState(entry ActionLogEntry, dst any) error {
	if entry.AfterState == nil {
		return fmt.Errorf("mcpconnect: revert %s: no result recorded", entry.ToolName)
	}
	b, err := json.Marshal(*entry.AfterState)
	if err != nil {
		return fmt.Errorf("mcpconnect: revert %s: re-marshal result: %w", entry.ToolName, err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("mcpconnect: revert %s: decode result: %w", entry.ToolName, err)
	}
	return nil
}

func revertPathID(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) (string, error) {
	pathID, ok := entryArgString(entry, "path_id")
	if !ok {
		return "", fmt.Errorf("mcpconnect: revert %s: missing path_id in logged args", entry.ToolName)
	}
	if err := requirePathOwner(ctx, rt, id.UserID, pathID); err != nil {
		return "", err
	}
	return pathID, nil
}

const allowDuplicateArg = "allow_duplicate"

var addPathItemsTool = mcpTool{
	Name: "add_path_items",
	Description: fmt.Sprintf("Append 1 to %d items in the order given; returns their ids. For a day-by-day plan set day_offset, else items show under \"Unspecified\". Items cannot be reordered. "+
		"An item that is certainly already in this path is folded into the existing one (its description is appended; it is reported in warnings, not items). "+
		"One that is certainly the same topic as an item in another of the student's paths is added linked to it: both share progress, notes and revisions. "+
		"If an item otherwise duplicates the student's paths, lessons or journal the call fails, names that item and adds nothing: point the student to it, and retry with allow_duplicate=true only if they want a copy. "+
		"Looser look-alikes come back as warnings to relay.", paths.MaxBatchItems),
	Scope:      ScopePaths,
	Permission: paths.PermUse,
	InputSchema: func() map[string]any {
		s := batchSchema("items", map[string]any{
			"type":       "object",
			"properties": mergeFields(pathItemFields(), map[string]any{"skill": map[string]any{"type": "string", "description": "What the item practises, free text in any language, up to 60 characters."}}),
			"required":   []string{"title"},
		})
		mergeFields(s["properties"].(map[string]any), map[string]any{allowDuplicateArg: map[string]any{"type": "boolean", "description": "Add the items even when one duplicates existing content. Set it only after the student confirmed they want the copy."}})
		return s
	}(),
	TargetType: "path_item",
	Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
		pathID, err := argString(args, "path_id")
		if err != nil {
			return nil, err
		}
		reqs, err := argBatch[paths.AddItemRequest](args, "items")
		if err != nil {
			return nil, err
		}
		for i, req := range reqs {
			if fields := paths.ValidateAddItem(req); len(fields) > 0 {
				return nil, batchErrors("items", i, fields)
			}
		}
		if err := requirePathOwner(ctx, rt, id.UserID, pathID); err != nil {
			return nil, err
		}

		titles, bodies := make([]string, len(reqs)), make([]string, len(reqs))
		for i, req := range reqs {
			titles[i] = req.Title
			if req.Description != nil {
				bodies[i] = *req.Description
			}
		}
		hits, err := relatedContent(ctx, rt, id, titles, bodies, nil, "")
		if err != nil {
			return nil, err
		}
		if allow, _ := args[allowDuplicateArg].(bool); !allow {
			if err := duplicateError("items", hits, dedupe.KindPathItem); err != nil {
				return nil, err
			}
		}
		outs, err := rt.pathsRepo.AddItemsResolved(ctx, rt.matcher(), id.UserID, pathID, reqs, onlyKind(hits, dedupe.KindPathItem))
		if err != nil {
			return nil, err
		}
		added := []paths.PathItem{}
		notes := []string{}
		var openTitles []string
		var openHits [][]dedupe.Hit
		for i, o := range outs {
			switch o.Outcome {
			case paths.OutcomeMerged:
				notes = append(notes, fmt.Sprintf("%q was already in this path as %q (id %s); its description was added there instead of a copy.", titles[i], o.Item.Title, o.Item.ID))
				continue
			case paths.OutcomeLinked:
				notes = append(notes, fmt.Sprintf("%q is the same topic as %q in %s, so it shares that item's progress, notes and revisions.", titles[i], o.Match.Title, o.Match.In))
			default:
				openTitles, openHits = append(openTitles, titles[i]), append(openHits, hits[i])
			}
			added = append(added, o.Item)
		}
		all, _, err := itemsByID(ctx, rt, pathID, id.UserID)
		if err != nil {
			return nil, err
		}
		warnings := append(append(notes, undatedWarning(all, added)...), relatedWarnings(openTitles, openHits)...)
		return pathItemsResult{Items: mcpPathItems(added), Warnings: warnings}, nil
	},
	Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
		pathID, err := revertPathID(ctx, rt, id, entry)
		if err != nil {
			return err
		}
		var res pathItemsResult
		if err := decodeAfterState(entry, &res); err != nil {
			return err
		}
		ids := make([]string, len(res.Items))
		for i, it := range res.Items {
			ids[i] = it.ID
		}
		return rt.pathsRepo.DeleteItems(ctx, pathID, ids)
	},
}

func undatedWarning(all, added []paths.PathItem) []string {
	planned := false
	for _, it := range all {
		if it.DayOffset != nil {
			planned = true
			break
		}
	}
	n := 0
	for _, it := range added {
		if it.DayOffset == nil {
			n++
		}
	}
	if !planned || n == 0 {
		return []string{}
	}
	return []string{fmt.Sprintf("%d added item(s) have no day_offset, so they show under \"Unspecified\" instead of a day. Set day_offset with save_path_items action update.", n)}
}

func mergeFields(a, b map[string]any) map[string]any {
	for k, v := range b {
		a[k] = v
	}
	return a
}

var updatePathItemsTool = mcpTool{
	Name:        "update_path_items",
	Description: fmt.Sprintf("Edit 1 to %d items, each {item_id, ...fields}; only given fields change, never solve status, notes or revision schedule. Returns the updated items.", paths.MaxBatchItems),
	Scope:       ScopePaths,
	Permission:  paths.PermUse,
	InputSchema: batchSchema("updates", map[string]any{
		"type":       "object",
		"properties": mergeFields(pathItemFields(), map[string]any{"item_id": map[string]any{"type": "string"}}),
		"required":   []string{"item_id"},
	}),
	TargetType:  "path_item",
	BeforeState: beforeItems(updateItemIDs),
	Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
		pathID, err := argString(args, "path_id")
		if err != nil {
			return nil, err
		}
		ups, err := argBatch[paths.ItemUpdate](args, "updates")
		if err != nil {
			return nil, err
		}
		for i, u := range ups {
			if u.ItemID == "" {
				return nil, fmt.Errorf("invalid updates[%d]: item_id is required", i+1)
			}
			if fields := paths.ValidateUpdateItem(u.UpdateItemRequest); len(fields) > 0 {
				return nil, batchErrors("updates", i, fields)
			}
		}
		if err := requirePathOwner(ctx, rt, id.UserID, pathID); err != nil {
			return nil, err
		}
		if _, err := rt.pathsRepo.UpdateItems(ctx, pathID, ups); err != nil {
			return nil, err
		}

		_, byID, err := itemsByID(ctx, rt, pathID, id.UserID)
		if err != nil {
			return nil, err
		}
		ids := make([]string, len(ups))
		for i, u := range ups {
			ids[i] = u.ItemID
		}
		updated, err := pickItems(byID, pathID, ids)
		if err != nil {
			return nil, err
		}
		return pathItemsResult{Items: mcpPathItems(updated), Warnings: []string{}}, nil
	},
	Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
		pathID, err := revertPathID(ctx, rt, id, entry)
		if err != nil {
			return err
		}
		var before []paths.PathItem
		if err := decodeBeforeState(entry, &before); err != nil {
			return err
		}
		ups := make([]paths.ItemUpdate, len(before))
		for i := range before {
			b := &before[i]
			desc := ""
			if b.Description != nil {
				desc = *b.Description
			}

			ups[i] = paths.ItemUpdate{ItemID: b.ID, UpdateItemRequest: paths.UpdateItemRequest{
				Title: &b.Title, Category: b.Category, Difficulty: b.Difficulty, Description: &desc, ItemType: b.ItemType, GroupPath: &b.GroupPath,
				ExternalURL:      paths.Patch[string]{Set: true, Value: b.ExternalURL},
				DayOffset:        paths.Patch[int]{Set: true, Value: b.DayOffset},
				CueText:          paths.Patch[string]{Set: true, Value: b.CueText},
				EstimatedMinutes: paths.Patch[int]{Set: true, Value: b.EstimatedMinutes},
			}}
		}
		_, err = rt.pathsRepo.UpdateItems(ctx, pathID, ups)
		return err
	},
}

var deletePathItemsTool = mcpTool{
	Name:        "delete_path_items",
	Destructive: true,
	Description: fmt.Sprintf("1 to %d items of an owned path (all or none). An item the student authored loses its solve progress; undo re-adds the items at the end of the path without it.", paths.MaxBatchItems),
	Scope:       ScopePaths,
	Permission:  paths.PermUse,
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path_id":  map[string]any{"type": "string"},
			"item_ids": map[string]any{"type": "array", "minItems": 1, "maxItems": paths.MaxBatchItems, "items": map[string]any{"type": "string"}},
		},
		"required": []string{"path_id", "item_ids"},
	},
	TargetType:  "path_item",
	BeforeState: beforeItems(deleteItemIDs),

	Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
		pathID, err := revertPathID(ctx, rt, id, entry)
		if err != nil {
			return err
		}
		var before []paths.PathItem
		if err := decodeBeforeState(entry, &before); err != nil {
			return err
		}
		return rt.pathsRepo.RestoreItems(ctx, pathID, before)
	},
	Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
		pathID, err := argString(args, "path_id")
		if err != nil {
			return nil, err
		}
		ids, err := deleteItemIDs(args)
		if err != nil {
			return nil, err
		}
		if err := requirePathOwner(ctx, rt, id.UserID, pathID); err != nil {
			return nil, err
		}
		if err := rt.pathsRepo.DeleteItems(ctx, pathID, ids); err != nil {
			if errors.Is(err, paths.ErrNotFound) {
				return nil, fmt.Errorf("mcpconnect: one of the items is not in this path; nothing was deleted: %w", err)
			}
			return nil, err
		}
		return map[string]any{"deleted": true, "item_ids": ids}, nil
	},
}
