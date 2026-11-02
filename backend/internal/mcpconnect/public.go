package mcpconnect

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/presence"
)

// This file is the read-only MCP endpoint that needs no sign-in: POST /mcp/public. It has no OAuth, no
// identity and no write tools, only public subjects (internal/presence kinds), so any assistant can read a
// public path for a guest. The authenticated /mcp is untouched. It reuses the JSON-RPC helpers of
// mcp_server.go.

const (
	publicBodyLimit   = 32 << 10
	publicCacheTTL    = 5 * time.Minute
	maxCompleted      = 1000
	suggestCount      = 5
	defaultPublicKind = "path"
)

// argErr is a caller mistake (bad arguments), safe to show the model; any other error is logged and hidden.
type argErr string

func (e argErr) Error() string { return string(e) }

var errPublicNotFound = errors.New("not found: no public subject with that kind and ref")

// PublicRouter serves /mcp/public.
type PublicRouter struct {
	svc *presence.Service
	rdb *redis.Client
}

func NewPublic(svc *presence.Service, rdb *redis.Client) *PublicRouter {
	return &PublicRouter{svc: svc, rdb: rdb}
}

// RegisterPublicRoutes mounts POST /mcp/public.
func (p *PublicRouter) RegisterPublicRoutes(r chi.Router) {
	// public: read-only tools over public subjects, deliberately without OAuth so a guest's assistant can use
	// them; per-IP budget is the /mcp/public rate-limit rule.
	r.Post("/mcp/public", p.handle)
}

// PublicToolNames lists the tools of /mcp/public, for the exported skill template's consistency check.
func PublicToolNames() []string {
	names := make([]string, 0, len(publicTools))
	for _, t := range publicTools {
		names = append(names, t.Name)
	}
	return names
}

type publicTool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Call        func(ctx context.Context, p *PublicRouter, args map[string]any) (any, error)
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

var kindProp = str("What kind of subject this is. Use \"path\" for a learning path or roadmap.")

var publicTools = []publicTool{
	{
		Name:        "list_public_subjects",
		Description: "List the public learning paths anyone can open without an account: ref (slug), name and item count.",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"kind": kindProp}},
		Call: func(ctx context.Context, p *PublicRouter, args map[string]any) (any, error) {
			k, err := p.svc.Kind(kindArg(args))
			if err != nil {
				return nil, errPublicNotFound
			}
			return k.Catalog(ctx)
		},
	},
	{
		Name:        "get_public_subject",
		Description: "Read a public path: its name, description and every item in order, each with a 1-based position.",
		InputSchema: refSchema(),
		Call: func(ctx context.Context, p *PublicRouter, args map[string]any) (any, error) {
			return p.detail(ctx, args)
		},
	},
	{
		Name:        "get_public_stats",
		Description: "Community stats of a public path, the same numbers its page shows: learners, active in the last 7 days, median progress and a five-bucket histogram. visible is false while too few people are learning it.",
		InputSchema: refSchema(),
		Call: func(ctx context.Context, p *PublicRouter, args map[string]any) (any, error) {
			kind, ref, err := kindRef(args)
			if err != nil {
				return nil, err
			}
			st, err := p.svc.Stats(ctx, kind, ref)
			if errors.Is(err, presence.ErrNotFound) {
				return nil, errPublicNotFound
			}
			return st, err
		},
	},
	{
		Name:        "suggest_next",
		Description: "Given the positions of the items the user has finished, return their percent done, the next few unfinished items in order, and the community median progress. Stateless: nothing is stored, so pass the full list each time.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"kind": kindProp, "ref": str("The path's ref (slug)."),
				"completed": map[string]any{"type": "array", "items": map[string]any{"type": "integer"},
					"description": "Positions (from get_public_subject) of finished items."},
			},
			"required": []string{"kind", "ref"},
		},
		Call: func(ctx context.Context, p *PublicRouter, args map[string]any) (any, error) {
			done, err := intSet(args["completed"])
			if err != nil {
				return nil, err
			}
			d, err := p.detail(ctx, args)
			if err != nil {
				return nil, err
			}
			next := []presence.Item{}
			finished := 0
			for _, it := range d.Items {
				switch {
				case done[it.Position]:
					finished++
				case len(next) < suggestCount:
					next = append(next, it)
				}
			}
			out := map[string]any{"done": finished, "total": len(d.Items), "next": next}
			if len(d.Items) > 0 {
				out["percent_done"] = finished * 100 / len(d.Items)
			}
			if st, err := p.svc.Stats(ctx, kindArg(args), d.Ref); err == nil && st.Visible {
				out["median_progress"] = st.MedianProgress
			}
			return out, nil
		},
	},
}

func refSchema() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{"kind": kindProp, "ref": str("The path's ref (slug), from list_public_subjects.")},
		"required":   []string{"kind", "ref"},
	}
}

func kindArg(args map[string]any) string {
	if k, _ := args["kind"].(string); k != "" {
		return k
	}
	return defaultPublicKind
}

func kindRef(args map[string]any) (kind, ref string, err error) {
	kind, _ = args["kind"].(string)
	ref, _ = args["ref"].(string)
	if kind == "" || ref == "" || len(kind) > 32 || len(ref) > 200 {
		return "", "", argErr("kind and ref are required")
	}
	return kind, ref, nil
}

func (p *PublicRouter) detail(ctx context.Context, args map[string]any) (presence.Detail, error) {
	kind, ref, err := kindRef(args)
	if err != nil {
		return presence.Detail{}, err
	}
	k, err := p.svc.Kind(kind)
	if err != nil {
		return presence.Detail{}, errPublicNotFound
	}
	d, err := k.Detail(ctx, ref)
	if errors.Is(err, presence.ErrNotFound) {
		return presence.Detail{}, errPublicNotFound
	}
	return d, err
}

// intSet reads a JSON array of whole numbers, capped at maxCompleted.
func intSet(v any) (map[int]bool, error) {
	out := map[int]bool{}
	if v == nil {
		return out, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, argErr("completed must be an array of item positions")
	}
	if len(arr) > maxCompleted {
		return nil, argErr(fmt.Sprintf("completed may hold at most %d positions", maxCompleted))
	}
	for _, e := range arr {
		f, ok := e.(float64)
		if !ok || f != float64(int(f)) {
			return nil, argErr("completed must be an array of whole numbers")
		}
		out[int(f)] = true
	}
	return out, nil
}

func (p *PublicRouter) handle(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, publicBodyLimit)
	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRPCError(w, nil, rpcParseError, "Parse error")
		return
	}
	switch req.Method {
	case "initialize":
		rpcInitialize(w, req)
	case "notifications/initialized":
		w.WriteHeader(http.StatusAccepted)
	case "tools/list":
		defs := make([]map[string]any, 0, len(publicTools))
		for _, t := range publicTools {
			defs = append(defs, map[string]any{"name": t.Name, "description": t.Description, "inputSchema": t.InputSchema})
		}
		writeRPCResult(w, req.ID, map[string]any{"tools": defs})
	case "tools/call":
		p.toolsCall(w, r, req)
	default:
		if len(req.ID) == 0 {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeRPCError(w, req.ID, rpcMethodNotFound, "Method not found: "+req.Method)
	}
}

func (p *PublicRouter) toolsCall(w http.ResponseWriter, r *http.Request, req rpcRequest) {
	var params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeRPCError(w, req.ID, rpcInvalidParams, "Invalid params")
		return
	}
	var tool *publicTool
	for i := range publicTools {
		if publicTools[i].Name == params.Name {
			tool = &publicTools[i]
		}
	}
	if tool == nil {
		writeRPCResult(w, req.ID, map[string]any{
			"content": []map[string]any{{"type": "text", "text": "unknown tool"}}, "isError": true})
		return
	}
	if params.Arguments == nil {
		params.Arguments = map[string]any{}
	}
	out, err := p.cached(r.Context(), tool, params.Arguments)
	if err != nil {
		slog.Warn("mcpconnect: public tool call failed", "tool", tool.Name, "error", err)
		writeRPCResult(w, req.ID, map[string]any{
			"content": []map[string]any{{"type": "text", "text": clientErrorText(err)}}, "isError": true})
		return
	}
	writeRPCResult(w, req.ID, map[string]any{"content": []map[string]any{{"type": "text", "text": string(out)}}})
}

// cached runs a tool, serving a 5-minute Redis copy of an identical call. A Redis failure just means no cache.
func (p *PublicRouter) cached(ctx context.Context, t *publicTool, args map[string]any) ([]byte, error) {
	argJSON, _ := json.Marshal(args) // map keys marshal sorted, so equal args hash equal
	sum := sha256.Sum256(append([]byte(t.Name+":"), argJSON...))
	key := "mcp:public:" + hex.EncodeToString(sum[:])
	if b, err := p.rdb.Get(ctx, key).Bytes(); err == nil {
		return b, nil
	}
	res, err := t.Call(ctx, p, args)
	if err != nil {
		if !errors.Is(err, errPublicNotFound) && !errors.As(err, new(argErr)) {
			slog.WarnContext(ctx, "mcpconnect: public tool failed", "tool", t.Name, "error", err)
			return nil, errors.New("internal error")
		}
		return nil, err
	}
	b, err := json.Marshal(res)
	if err != nil {
		return nil, fmt.Errorf("mcpconnect: marshal public tool result: %w", err)
	}
	if err := p.rdb.Set(ctx, key, b, publicCacheTTL).Err(); err != nil {
		slog.WarnContext(ctx, "mcpconnect: public cache write failed", "error", err)
	}
	return b, nil
}
