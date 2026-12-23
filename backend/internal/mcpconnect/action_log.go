package mcpconnect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/pagination"
)

type ActionLogEntry struct {
	ID           string     `json:"id"`
	OrgID        string     `json:"-"`
	UserID       string     `json:"-"`
	ConnectionID string     `json:"-"`
	ToolName     string     `json:"tool_name"`
	Args         any        `json:"args"`
	TargetType   string     `json:"target_type,omitempty"`
	TargetID     string     `json:"target_id,omitempty"`
	BeforeState  *any       `json:"before_state,omitempty"`
	AfterState   *any       `json:"after_state,omitempty"`
	Revertible   bool       `json:"revertible"`
	RevertedAt   *time.Time `json:"reverted_at,omitempty"`
	RevertedBy   *string    `json:"reverted_by,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type ActionLogPage struct {
	Entries    []ActionLogEntry `json:"entries"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

func extractTargetID(toolName string, args map[string]any, result any) string {
	if strings.HasPrefix(toolName, "create_") || strings.HasPrefix(toolName, "combine_") || strings.HasPrefix(toolName, "add_") {
		if id := resultID(result); id != "" {
			return id
		}
	}
	for _, key := range []string{"module_id", "event_id", "topic_tag"} {
		if v, ok := args[key].(string); ok && uuid.Validate(v) == nil {
			return v
		}
	}
	return resultID(result)
}

func resultID(result any) string {
	b, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return ""
	}
	if v, ok := m["id"].(string); ok {
		return v
	}
	return ""
}

type matchedExistingResult interface {
	IsMatchedExisting() bool
}

func isRevertible(tool mcpTool, result any) bool {
	if tool.Revert == nil {
		return false
	}
	if m, ok := result.(matchedExistingResult); ok && m.IsMatchedExisting() {
		return false
	}
	return true
}

func isReadOnlyOp(name string) bool {
	for _, s := range toolSpecs {
		if s.ReadOnly && slices.ContainsFunc(s.actions(), func(a toolAction) bool { return a.Op == name }) {
			return true
		}
	}
	return false
}

func (rt *Router) logAction(ctx context.Context, id mcpIdentity, tool mcpTool, args map[string]any, before, result any) {
	revertible := isRevertible(tool, result)
	var beforePtr, afterPtr *any
	if before != nil {
		beforePtr = &before
	}
	if !isReadOnlyOp(tool.Name) {
		afterPtr = &result
	}
	entry := ActionLogEntry{
		OrgID: id.OrgID, UserID: id.UserID, ConnectionID: id.ConnectionID,
		ToolName: tool.Name, Args: args, TargetType: tool.TargetType,
		TargetID: extractTargetID(tool.Name, args, result), BeforeState: beforePtr, AfterState: afterPtr,
		Revertible: revertible,
	}
	if err := rt.repo.InsertActionLog(ctx, entry); err != nil {
		slog.Error("mcpconnect: write action log", "tool", tool.Name, "error", err)
	}
}

func decodeBeforeState(entry ActionLogEntry, dst any) error {
	if entry.BeforeState == nil {
		return fmt.Errorf("mcpconnect: revert %s: no before-state recorded", entry.ToolName)
	}
	b, err := json.Marshal(*entry.BeforeState)
	if err != nil {
		return fmt.Errorf("mcpconnect: revert %s: re-marshal before state: %w", entry.ToolName, err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return fmt.Errorf("mcpconnect: revert %s: decode before state: %w", entry.ToolName, err)
	}
	return nil
}

func (rt *Router) ListMyActionLog(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	limit := httputil.QueryLimit(r, pagination.DefaultLimit, pagination.MaxLimit)
	cursorCreatedAt, cursorID, err := pagination.DecodeCursor(r.URL.Query().Get("cursor"), "mcpconnect")
	if err != nil {
		cursorID = ""
	}

	entries, err := rt.repo.ListActionLog(r.Context(), claims.UserID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to fetch activity log.")
		return
	}

	for i := range entries {
		if isReadOnlyOp(entries[i].ToolName) {
			entries[i].AfterState = nil
		}
	}
	page := ActionLogPage{Entries: entries}
	if page.Entries == nil {
		page.Entries = []ActionLogEntry{}
	}
	if len(entries) > limit {
		page.Entries = entries[:limit]
		last := page.Entries[limit-1]
		page.NextCursor = pagination.EncodeCursor(last.CreatedAt, last.ID)
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (rt *Router) RevertActionLogEntry(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	entryID := chi.URLParam(r, "entryID")

	entry, err := rt.repo.GetActionLogEntry(r.Context(), claims.UserID, entryID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "Activity log entry not found.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Failed to load activity log entry.")
		return
	}
	if !entry.Revertible {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "This action can't be reverted.")
		return
	}
	if entry.RevertedAt != nil {
		httputil.WriteError(w, http.StatusConflict, "This action was already reverted.")
		return
	}

	tool, ok := findTool(entry.ToolName)
	if !ok || tool.Revert == nil {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "This action can't be reverted.")
		return
	}

	id := mcpIdentity{OrgID: claims.OrgID, UserID: claims.UserID, ConnectionID: entry.ConnectionID}
	if err := tool.Revert(r.Context(), rt, id, entry); err != nil {
		slog.Warn("mcpconnect: revert failed", "tool", entry.ToolName, "error", err)
		httputil.WriteError(w, http.StatusUnprocessableEntity, clientErrorText(err))
		return
	}

	reverted, err := rt.repo.MarkReverted(r.Context(), entryID, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Reverted, but failed to record it — refresh to check current state.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, reverted)
}
