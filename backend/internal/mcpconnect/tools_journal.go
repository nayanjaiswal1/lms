package mcpconnect

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/habit"
)

// journal tools of the AI connector; assembled into tools in tools.go.
var journalTools = []mcpTool{
	{
		Name:        "list_journal_entries",
		Description: "List the student's personal learning journal entries, most recent day first, each with its full content. Optionally filter by category, subcategory, or a free-text search over title/content. Pass similar_title instead to check whether a closely-matching title is already logged (call it before save_journal to avoid a near-duplicate); it returns only those matches and ignores the other filters. Defaults to the 20 most recent entries — pass limit for more (up to 1000); don't raise it just to browse, since every entry's full text counts against context.",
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
		Description: "Without entry_id create an entry (category, subcategory, title and content required; free-typed category -> subcategory such as \"DSA\" / \"Graphs\"; entry_date defaults to today). The result lists similar_entries (look-alike titles) and related (look-alikes in paths, lessons and journal, match related or duplicate): mention them instead of logging a silent duplicate; on a duplicate entry fold the content into it with entry_id and delete the new one. With entry_id only the given fields of that entry change. Importing notes from another tool: one entry per topic, titled by the topic, filed under its real category and subcategory, dated the day it was written; never a numbered chunk like \"(2/6)\", a \"from <app>\" title or an \"archive\" subcategory (the server rejects them).",
		Scope:       ScopeJournal,
		Permission:  entries.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"entry_id":    map[string]any{"type": "string", "description": "Omit to create; set to edit that entry."},
				"entry_date":  map[string]any{"type": "string", "description": "YYYY-MM-DD, the day the note was written; defaults to today on create. When importing older notes always send their original date."},
				"category":    map[string]any{"type": "string"},
				"subcategory": map[string]any{"type": "string"},
				"title":       map[string]any{"type": "string"},
				"content":     map[string]any{"type": "string"},
			},
		},
		TargetType: "journal_entry",

		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			entryID := optString(args, "entry_id")
			if entryID == nil {
				return nil, nil
			}
			return rt.journalRepo.GetEntry(ctx, id.UserID, *entryID)
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if err := checkJournalArgs(args, time.Now()); err != nil {
				return nil, err
			}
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
		Description: "One of the student's journal entries.",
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
		Description: "Without habit_id create a habit: name and cadence (daily, weekly, monthly) required; a weekly habit takes target_count above 1 (any N times a week) or weekdays (Sunday=0..Saturday=6), not both. With habit_id only color, icon and tags change.",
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
		Description: "A habit with its whole check-off history.",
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
		Description: "Check a habit off for one period (YYYY-MM-DD; the Monday for weekly habits). Again on an \"any N times a week\" habit adds a check-in, up to target_count.",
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
}
