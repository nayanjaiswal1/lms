package mcpconnect

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/practice"
)

const notebookTarget = "notebook"

func init() {
	tools = append(tools,
		mcpTool{
			Name:        "get_notebook",
			Description: "The student's whole notebook in one read: subjects -> concepts -> [r, label, status]. dupes lists groups of r whose labels are the same point (case, punctuation or a \"(2)\" suffix aside) and similar_subjects pairs of subjects that look like one. Use it to review or tidy the notebook, then send every fix in one apply organize op.",
			Scope:       ScopeSignals, Permission: practice.PermUse, TargetType: notebookTarget,
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"subject": strProp("Optional: only this subject.")}},
			Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
				return knowledge.NewService(rt.pool).Notebook(ctx, id.UserID, optStringOr(args, "subject", ""))
			},
		},
		mcpTool{
			Name: "organize_notebook",
			Description: "Fix the notebook in one atomic call: move points between concepts and subjects or give them clearer labels. History, review schedule and saved questions follow; a point moved onto its twin (same concept and same label, case, punctuation or a \"(2)\" suffix aside) is merged and cannot be split again, so to merge a dupe give it its twin's concept and label. " +
				"Read get notebook first and show the student the plan before a large change. Use a few broad subjects and never combine two in one name. To add an answer to a point, also send a question op with its concept and label as the title.",
			Scope: ScopeSignals, Permission: practice.PermUse, TargetType: notebookTarget,
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"moves": map[string]any{
					"type": "array", "maxItems": knowledge.MaxMoves, "description": "Only the points that change.",
					"items": map[string]any{"type": "object", "properties": map[string]any{
						"r":       map[string]any{"type": "integer", "description": "The point's r from get notebook."},
						"subject": strProp("New subject; applies to the whole concept."),
						"concept": strProp("New concept."),
						"label":   strProp("New label."),
					}, "required": []string{"r"}},
				},
			}, "required": []string{"moves"}},
			Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
				raw, err := json.Marshal(args["moves"])
				if err != nil {
					return nil, fmt.Errorf("moves: %w", err)
				}
				var moves []knowledge.Move
				if err := json.Unmarshal(raw, &moves); err != nil {
					return nil, fmt.Errorf("moves must be a list of {r, subject, concept, label}: %w", err)
				}
				return knowledge.NewService(rt.pool).Organize(ctx, id.UserID, moves)
			},
		},
	)
}
