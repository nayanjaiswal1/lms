package mcpconnect

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const internalErrorText = "Internal error"

// clientErrorText is the error text safe to hand an MCP client: tool argument,
// scope and permission errors stay readable so the model can self-correct, while
// database, network and timeout errors collapse to a generic message (they are
// already logged server-side).
func clientErrorText(err error) string {
	var pgErr *pgconn.PgError
	var netErr net.Error
	if errors.As(err, &pgErr) || errors.As(err, &netErr) ||
		errors.Is(err, pgx.ErrNoRows) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return internalErrorText
	}
	return err.Error()
}

// This file implements just enough of MCP's Streamable HTTP transport
// (2025-03-26 spec) for a small, fixed tool set: initialize, tools/list, and
// tools/call over a single stateless POST /mcp endpoint. Every tool call
// carries its own bearer token (see mcp_auth.go), so the server needs no
// session state between requests — deliberately skipping the spec's optional
// Mcp-Session-Id / SSE-stream machinery, which exists for servers that do
// need cross-request state or server-initiated pushes. Hand-rolled rather
// than pulled from an SDK: no MCP Go SDK was reachable/verifiable in this
// environment (see the accompanying PR description), and the wire surface
// this server actually needs — three JSON-RPC methods, no streaming — is
// small enough that hand-rolling it is less risk than an unverified new
// dependency.

const jsonRPCVersion = "2.0"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

const (
	rpcParseError     = -32700
	rpcInvalidRequest = -32600
	rpcMethodNotFound = -32601
	rpcInvalidParams  = -32602
	rpcInternalError  = -32603
)

// HandleMCP handles POST /mcp — every tool call an approved external client
// makes. Wrapped by requireMCPAuth, so mcpIdentityFrom(r.Context()) is always
// populated by the time this runs.
func (rt *Router) HandleMCP(w http.ResponseWriter, r *http.Request) {
	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRPCError(w, nil, rpcParseError, "Parse error")
		return
	}

	// A notification (no id) gets no response body at all, per JSON-RPC 2.0 —
	// "notifications/initialized" is the only one this server expects.
	isNotification := len(req.ID) == 0

	id, ok := mcpIdentityFrom(r.Context())
	if !ok {
		writeRPCError(w, req.ID, rpcInternalError, "Missing connection identity")
		return
	}

	switch req.Method {
	case "initialize":
		rpcInitialize(w, req)
	case "notifications/initialized":
		w.WriteHeader(http.StatusAccepted)
	case "tools/list":
		rt.rpcToolsList(w, r, req, id)
	case "tools/call":
		rt.rpcToolsCall(w, r, req, id)
	default:
		if isNotification {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeRPCError(w, req.ID, rpcMethodNotFound, "Method not found: "+req.Method)
	}
}

func rpcInitialize(w http.ResponseWriter, req rpcRequest) {
	writeRPCResult(w, req.ID, map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"instructions":    serverInstructions,
		"serverInfo":      map[string]any{"name": "mindforge", "version": "1.0.0"},
	})
}

// rpcToolsList lists only the tools this caller can actually call — the
// connection holds the tool's scope and the caller passes toolPermitted —
// so a client never offers its model a tool that would always fail.
func (rt *Router) rpcToolsList(w http.ResponseWriter, r *http.Request, req rpcRequest, id mcpIdentity) {
	codes, err := rt.callerPermissions(r.Context(), id)
	if err != nil {
		slog.Warn("mcpconnect: tools/list permission lookup failed", "user_id", id.UserID, "error", err)
		writeRPCError(w, req.ID, rpcInternalError, internalErrorText)
		return
	}
	entitled, err := rt.callerEntitlements(r.Context(), id)
	if err != nil {
		slog.Warn("mcpconnect: tools/list feature lookup failed", "user_id", id.UserID, "error", err)
		writeRPCError(w, req.ID, rpcInternalError, internalErrorText)
		return
	}
	defs := make([]map[string]any, 0, len(toolSpecs))
	callable := map[string]bool{}
	for _, s := range toolSpecs {
		// A group is offered with only the actions this caller can run.
		var allowed []toolAction
		for _, a := range s.actions() {
			t, _ := findTool(a.Op)
			if !id.hasScope(t.Scope) || !toolFeatureOn(entitled, t) {
				continue
			}
			ok, err := rt.toolPermitted(r.Context(), id, codes, t)
			if err != nil {
				slog.Warn("mcpconnect: tools/list permission check failed", "tool", t.Name, "user_id", id.UserID, "error", err)
				writeRPCError(w, req.ID, rpcInternalError, "Internal error")
				return
			}
			if ok {
				allowed = append(allowed, a)
			}
		}
		if len(allowed) == 0 {
			continue
		}
		callable[s.Name] = true
		defs = append(defs, s.definition(allowed))
	}
	// apply dispatches to other tools, so it is narrowed once the whole set is known.
	if i := slices.IndexFunc(defs, func(d map[string]any) bool { return d["name"] == applyTool.Name }); i >= 0 {
		if schema, ok := offeredApplySchema(callable); ok {
			defs[i]["inputSchema"] = schema
		} else {
			defs = slices.Delete(defs, i, i+1)
		}
	}
	writeRPCResult(w, req.ID, map[string]any{"tools": defs})
}

func (rt *Router) rpcToolsCall(w http.ResponseWriter, r *http.Request, req rpcRequest, id mcpIdentity) {
	var params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeRPCError(w, req.ID, rpcInvalidParams, "Invalid params")
		return
	}

	// Hash before callTool: resolvePathSlugs rewrites args in place.
	start := time.Now()
	hash := argsHash(params.Arguments)
	// Log the operation, not its group, so usage stays countable per action.
	logged := params.Name
	if op, err := resolveOp(params.Name, maps.Clone(params.Arguments)); err == nil {
		logged = op.Name
	}
	resultJSON, err := rt.callTool(r.Context(), id, params.Name, params.Arguments)
	rt.logCall(r.Context(), id, logged, hash, start, err)
	if err != nil {
		// Tool errors (bad args, missing scope, not enrolled) surface as a
		// successful JSON-RPC response with isError=true, per the MCP spec —
		// distinct from a transport-level JSON-RPC error, which would mean the
		// request itself was malformed rather than the tool failing.
		writeRPCResult(w, req.ID, map[string]any{
			"content": []map[string]any{{"type": "text", "text": clientErrorText(err)}},
			"isError": true,
		})
		return
	}

	writeRPCResult(w, req.ID, map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(resultJSON)}},
	})
}

func writeRPCResult(w http.ResponseWriter, id json.RawMessage, result any) {
	payload, err := json.Marshal(result)
	if err != nil {
		writeRPCError(w, id, rpcInternalError, "Internal error")
		return
	}
	writeSpecJSON(w, http.StatusOK, rpcResponse{JSONRPC: jsonRPCVersion, ID: id, Result: payload})
}

func writeRPCError(w http.ResponseWriter, id json.RawMessage, code int, message string) {
	writeSpecJSON(w, http.StatusOK, rpcResponse{JSONRPC: jsonRPCVersion, ID: id, Error: &rpcError{Code: code, Message: message}})
}

// advertisedSchema returns the schema shown in tools/list: path_id may be
// replaced by path_slug (see resolvePathSlugs), and a Destructive tool gets the
// optional confirm flag. It copies, since schemas are shared package state.
func advertisedSchema(t mcpTool) map[string]any {
	out := withPathSlug(t.InputSchema)
	if !t.Destructive {
		return out
	}
	props, ok := out["properties"].(map[string]any)
	if !ok {
		props = map[string]any{}
		out["properties"] = props
	}
	props[confirmArg] = map[string]any{
		"type":        "boolean",
		"description": "Must be true. Set it only after the user has confirmed this deletion.",
	}
	return out
}

// withPathSlug deep-copies an object schema, and wherever it declares path_id
// adds a path_slug alternative and drops path_id from "required" (the server
// accepts either, and resolves the slug before the tool runs).
func withPathSlug(schema map[string]any) map[string]any {
	out := make(map[string]any, len(schema)+1)
	for k, v := range schema {
		switch x := v.(type) {
		case map[string]any:
			out[k] = withPathSlug(x)
		case []map[string]any:
			cp := make([]map[string]any, len(x))
			for i, e := range x {
				cp[i] = withPathSlug(e)
			}
			out[k] = cp
		default:
			out[k] = v
		}
	}
	if k, ok := out["properties"].(map[string]any); ok {
		if _, has := k[argPathID]; has {
			k[argPathSlug] = map[string]any{
				"type":        "string",
				"description": "Path slug (e.g. leetcode-150-roadmap); alternative to path_id.",
			}
			if req := withoutRequired(out["required"], argPathID); req != nil {
				out["required"] = req
			} else {
				delete(out, "required")
			}
		}
	}
	return out
}

// withoutRequired drops name from a schema's "required" list, returning nil
// (key omitted) when nothing remains.
func withoutRequired(req any, name string) any {
	var kept []string
	switch r := req.(type) {
	case []string:
		for _, s := range r {
			if s != name {
				kept = append(kept, s)
			}
		}
	case []any:
		for _, s := range r {
			if str, _ := s.(string); str != name {
				kept = append(kept, str)
			}
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}
