package mcpconnect

import (
	"context"
	"strings"

	"github.com/mindforge/backend/internal/knowledge"
)

// linkConceptTool ties a lesson, question, note or path item to a knowledge concept, so progress and
// revision recorded on the concept show wherever that content appears.
var linkConceptTool = mcpTool{
	Name: "link_concept",
	Description: "Link course content to a knowledge concept so what the student knows about it follows them across courses. " +
		"concept is the topic name (the server snaps it onto an existing concept), ref_type is one of " +
		strings.Join(knowledge.LinkRefTypes, ", ") + ", ref_id is that item's id. Linking twice is a no-op.",
	Scope:      ScopeSignals,
	Permission: permActiveMember,
	Feature:    featureKnowledge,
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"concept":  map[string]any{"type": "string"},
			"ref_type": map[string]any{"type": "string", "enum": knowledge.LinkRefTypes},
			"ref_id":   map[string]any{"type": "string"},
		},
		"required": []string{"concept", "ref_type", "ref_id"},
	},
	Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
		if rt.know == nil {
			return nil, errFeatureDisabled
		}
		return rt.know.LinkConcept(ctx, knowledge.LinkRequest{
			UserID: id.UserID, Concept: optStringOr(args, "concept", ""),
			RefType: optStringOr(args, "ref_type", ""), RefID: optStringOr(args, "ref_id", ""),
		})
	},
}

func init() { tools = append(tools, linkConceptTool) }
