package mcpconnect

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

const maxApplyOps = 50

var describeTool = mcpTool{
	Name:        "describe_action",
	Description: "The full arguments of one action: tool (get, apply or delete) and op (its action key).",
	Scope:       ScopeCoursesRead,
	Permission:  permActiveMember,
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"tool": map[string]any{"type": "string", "enum": []string{"get", "apply", "delete"}},
			"op":   map[string]any{"type": "string"},
		},
		"required": []string{"tool", "op"},
	},
	Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
		tool, op := optStringOr(args, "tool", ""), optStringOr(args, "op", "")
		t, ok := specOp(tool, op)
		if !ok {
			return nil, fmt.Errorf("pass tool (get, apply or delete) and op; the ops are %s", actionCatalog())
		}
		return map[string]any{"description": t.Description, "input_schema": advertisedSchema(t)}, nil
	},
}

func init() { tools = append(tools, describeTool) }

func actionCatalog() string {
	parts := make([]string, 0, 3)
	for _, name := range []string{"get", "apply", "delete"} {
		if s, ok := findSpec(name); ok {
			parts = append(parts, fmt.Sprintf("%s: %s", name, strings.Join(s.actionKeys(), ", ")))
		}
	}
	return strings.Join(parts, "; ")
}

type applyStep struct {
	tool mcpTool
	args map[string]any
}

func parseApplyOps(args map[string]any) ([]applyStep, error) {
	raw, _ := args["ops"].([]any)
	if len(raw) == 0 || len(raw) > maxApplyOps {
		return nil, fmt.Errorf("send 1 to %d ops", maxApplyOps)
	}
	steps := make([]applyStep, 0, len(raw))
	for i, v := range raw {
		m, _ := v.(map[string]any)
		key := optStringOr(m, "op", "")
		a, _ := m["args"].(map[string]any)
		t, ok := specOp("apply", key)
		if !ok || a == nil {
			s, _ := findSpec("apply")
			return nil, fmt.Errorf("ops[%d] needs op (one of %v) and an args object", i, s.actionKeys())
		}
		steps = append(steps, applyStep{tool: t, args: a})
	}
	return steps, nil
}

func (rt *Router) apply(ctx context.Context, id mcpIdentity, args map[string]any) (any, error) {
	steps, err := parseApplyOps(args)
	if err != nil {
		return nil, err
	}
	results := make([]any, 0, len(steps))
	seen := map[string]int{}
	for i, s := range steps {
		key := s.tool.Name + argsHash(s.args)
		if first, dup := seen[key]; dup {
			results = append(results, map[string]any{"skipped": fmt.Sprintf("duplicate of ops[%d]", first)})
			continue
		}
		seen[key] = i
		out, err := rt.callOp(ctx, id, s.tool, s.args)
		if err != nil {
			return nil, fmt.Errorf("ops[%d] %s failed after %d applied: %w", i, s.tool.Name, len(results), err)
		}
		if undo, _ := s.args["undo"].(bool); s.tool.Name == "record_knowledge" && !undo {
			if err := rt.applyDone(ctx, id, s.args); err != nil {
				return nil, fmt.Errorf("ops[%d] done failed after %d applied: %w", i, len(results), err)
			}
		}
		results = append(results, out)
	}
	out := map[string]any{"results": results}

	entitled, err := rt.callerEntitlements(ctx, id)
	if err != nil {
		slog.Warn("mcpconnect: apply review link", "error", err)
	} else if rt.cfg != nil && slices.Contains(entitled, featureKnowledge) {
		out["link"] = rt.cfg.FrontendURL + "/learning/subjects"
	}
	return out, nil
}
