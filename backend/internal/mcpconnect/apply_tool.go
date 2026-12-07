package mcpconnect

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
)

const maxApplyOps = 10

var applyOps = []string{"record_knowledge", "log_mistake", "save_questions", "save_path_items", "save_lesson", "link_concept"}

var applyTool = mcpTool{
	Name: "apply",
	Description: fmt.Sprintf("Save everything from a study session in one call (1 to %d ops, run in order). Each op is {op, args}: op is one of the values its schema lists and args is exactly that tool's own arguments (with its action). "+
		"All ops are validated before any runs. Ops are separate writes, not one transaction: if one fails the call errors and says how many were applied; those stay saved, so retry only the rest. "+
		"Returns results[] in op order and, if knowledge memory is on for the student, link, where they can review it in MindForge. Prefer this over calling those tools one by one.",
		maxApplyOps),
	Scope:      ScopeSignals,
	Permission: permActiveMember,
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"ops": map[string]any{
				"type": "array", "minItems": 1, "maxItems": maxApplyOps,
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"op":   map[string]any{"type": "string", "enum": applyOps},
						"args": map[string]any{"type": "object", "description": "The named tool's arguments."},
					},
					"required": []string{"op", "args"},
				},
			},
		},
		"required": []string{"ops"},
	},
	Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
		return rt.apply(ctx, id, args)
	},
}

func init() { tools = append(tools, applyTool) }

func offeredApplySchema(callable map[string]bool) (schema map[string]any, ok bool) {
	ops := slices.DeleteFunc(slices.Clone(applyOps), func(op string) bool { return !callable[op] })
	schema = advertisedSchema(applyTool)
	props, _ := schema["properties"].(map[string]any)
	list, _ := props["ops"].(map[string]any)
	items, _ := list["items"].(map[string]any)
	itemProps, _ := items["properties"].(map[string]any)
	op, found := itemProps["op"].(map[string]any)
	if !found {
		return nil, false
	}
	op["enum"] = ops
	return schema, len(ops) > 0
}

type applyStep struct {
	op   string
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
		op := optStringOr(m, "op", "")
		a, _ := m["args"].(map[string]any)
		if !slices.Contains(applyOps, op) || a == nil {
			return nil, fmt.Errorf("ops[%d] needs op (one of %s) and an args object", i, strings.Join(applyOps, ", "))
		}

		if _, err := resolveOp(op, maps.Clone(a)); err != nil {
			return nil, fmt.Errorf("ops[%d]: %w", i, err)
		}
		steps = append(steps, applyStep{op: op, args: a})
	}
	return steps, nil
}

func (rt *Router) apply(ctx context.Context, id mcpIdentity, args map[string]any) (any, error) {
	steps, err := parseApplyOps(args)
	if err != nil {
		return nil, err
	}
	results := make([]any, 0, len(steps))
	for i, s := range steps {
		out, err := rt.callTool(ctx, id, s.op, s.args)
		if err != nil {
			return nil, fmt.Errorf("ops[%d] %s failed after %d applied: %w", i, s.op, len(results), err)
		}
		results = append(results, out)
	}
	out := map[string]any{"results": results}

	entitled, err := rt.callerEntitlements(ctx, id)
	if err != nil {
		slog.Warn("mcpconnect: apply review link", "error", err)
	} else if slices.Contains(entitled, featureKnowledge) {
		out["link"] = rt.cfg.FrontendURL + "/learning/knowledge"
	}
	return out, nil
}
