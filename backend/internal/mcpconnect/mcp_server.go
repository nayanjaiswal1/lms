package mcpconnect

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const internalErrorText = "Internal error"

func clientErrorText(err error) string {
	var pgErr *pgconn.PgError
	var netErr net.Error
	if errors.As(err, &pgErr) || errors.As(err, &netErr) ||
		errors.Is(err, pgx.ErrNoRows) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return internalErrorText
	}
	msg := err.Error()
	for {
		next := pkgPrefix.ReplaceAllStringFunc(msg, func(m string) string {
			sub := pkgPrefix.FindStringSubmatch(m)
			if !internalPrefixes[sub[2]] {
				return m
			}
			return sub[1]
		})
		if next == msg {
			break
		}
		msg = next
	}
	if msg == "not found" {
		return "not_found: nothing matches the id or slug you sent."
	}
	return msg
}

var pkgPrefix = regexp.MustCompile(`(^|: )([a-z][a-zA-Z0-9]*)(?:\.[a-zA-Z0-9]+)?: `)

var internalPrefixes = map[string]bool{
	"accounttier":      true,
	"tenant":           true,
	"ending":           true,
	"codesim":          true,
	"embedcache":       true,
	"geo":              true,
	"ppp":              true,
	"ai":               true,
	"assessment":       true,
	"auth":             true,
	"authevents":       true,
	"authz":            true,
	"backuprun":        true,
	"billing":          true,
	"calendar":         true,
	"canonical":        true,
	"config":           true,
	"codefile":         true,
	"coupons":          true,
	"courses":          true,
	"entitlements":     true,
	"entries":          true,
	"features":         true,
	"generator":        true,
	"groups":           true,
	"habit":            true,
	"impersonation":    true,
	"interviewprep":    true,
	"jobs":             true,
	"objective":        true,
	"knowledge":        true,
	"labblock":         true,
	"labkinds":         true,
	"mcpconnect":       true,
	"metrics":          true,
	"middleware":       true,
	"mistakes":         true,
	"notifications":    true,
	"orgpolicy":        true,
	"orgstorage":       true,
	"paths":            true,
	"payments":         true,
	"platformaudit":    true,
	"platformsettings": true,
	"practice":         true,
	"presence":         true,
	"pricing":          true,
	"privacy":          true,
	"qbank":            true,
	"rewards":          true,
	"servable":         true,
	"session":          true,
	"srs":              true,
	"sysrole":          true,
	"tasks":            true,
	"timeline":         true,
	"topics":           true,
	"usertz":           true,
	"validate":         true,
	"wiki":             true,
	"invalid":          true,
}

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

func (rt *Router) HandleMCP(w http.ResponseWriter, r *http.Request) {
	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRPCError(w, nil, rpcParseError, "Parse error")
		return
	}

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
		"serverInfo":      map[string]any{"name": "sadhaklab", "version": "1.0.0"},
	})
}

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
	for _, s := range toolSpecs {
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
		defs = append(defs, s.definition(allowed))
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

	start := time.Now()
	hash := argsHash(params.Arguments)

	logged := params.Name
	if op, err := resolveOp(params.Name, maps.Clone(params.Arguments)); err == nil {
		logged = op.Name
	}
	resultJSON, err := rt.callTool(r.Context(), id, params.Name, params.Arguments)
	rt.logCall(r.Context(), id, logged, hash, start, err)
	if err != nil {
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
