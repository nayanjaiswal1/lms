package mcpconnect

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
)

// maxApplyOps bounds one apply call so a model cannot fan a single request out into unbounded writes.
const maxApplyOps = 10

// applyOps are the write tools apply may dispatch to, in the order shown to the model. Each op still
// runs through callTool, so its own scope, permission, feature flag, rate limit and action log apply.
var applyOps = []string{"record_knowledge", "log_mistake", "save_path_items", "save_lesson", "link_concept"}

// legacyApplyOps are op names from before tools were grouped, still accepted from clients holding an older tool list.
var legacyApplyOps = []string{"add_path_items", "save_my_lesson_note"}

// applyTool is the single write entry point: one payload names the write per op, so a study session
// is saved in one call instead of one tool per kind of write.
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

// init registers apply here, not in the tools literal: apply's Call reaches callTool, which reads
// tools, and a literal entry would make that an initialization cycle.
func init() { tools = append(tools, applyTool) }

// offeredApplySchema is apply's advertised schema with op limited to the tools
// this caller can call; ok is false when none are left.
func offeredApplySchema(callable map[string]bool) (schema map[string]any, ok bool) {
	ops := slices.DeleteFunc(slices.Clone(applyOps), func(op string) bool { return !callable[op] })
	schema = advertisedSchema(applyTool) // a deep copy, safe to narrow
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

// parseApplyOps validates every op before anything runs, so a malformed tail never leaves a half-applied head.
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
		if !(slices.Contains(applyOps, op) || slices.Contains(legacyApplyOps, op)) || a == nil {
			return nil, fmt.Errorf("ops[%d] needs op (one of %s) and an args object", i, strings.Join(applyOps, ", "))
		}
		// resolveOp consumes the action argument, so check on a copy.
		if _, err := resolveOp(op, maps.Clone(a)); err != nil {
			return nil, fmt.Errorf("ops[%d]: %w", i, err)
		}
		steps = append(steps, applyStep{op: op, args: a})
	}
	return steps, nil
}

// apply runs the validated ops in order, each through callTool.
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
	// The linked page is a 404 without knowledge_memory. The writes are already saved, so a failed
	// lookup only drops the link: failing the call would make the client send them again.
	entitled, err := rt.callerEntitlements(ctx, id)
	if err != nil {
		slog.Warn("mcpconnect: apply review link", "error", err)
	} else if slices.Contains(entitled, featureKnowledge) {
		out["link"] = rt.cfg.FrontendURL + "/learning/knowledge"
	}
	return out, nil
}
