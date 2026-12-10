package mcpconnect

import (
	"context"

	"github.com/mindforge/backend/internal/wiki"
)

// wiki tools of the AI connector; assembled into tools in tools.go.
var wikiTools = []mcpTool{
	{
		Name:        "get_wiki_space",
		Description: "Without slug the spaces visible to the user; with slug that space and its page tree (titles and slugs).",
		Scope:       ScopeWikiRead,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"slug": map[string]any{"type": "string", "description": "Optional; omit to list all spaces."}},
		},
		TargetType: "wiki_space",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			slug := optString(args, "slug")
			if slug == nil {
				return rt.wikiSvc.ListSpaces(ctx, id.OrgID, id.UserID, acc)
			}
			return rt.wikiSvc.GetSpace(ctx, id.OrgID, id.UserID, acc, *slug)
		},
	},
	{
		Name:        "search_wiki",
		Description: "Full-text search of published pages, optionally in one space.",
		Scope:       ScopeWikiRead,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"query": map[string]any{"type": "string"},
				"space": map[string]any{"type": "string", "description": "Optional space slug to restrict the search to."},
			},
			"required": []string{"query"},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			query, err := argString(args, "query")
			if err != nil {
				return nil, err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			return rt.wikiSvc.Search(ctx, id.OrgID, id.UserID, acc, query, optString(args, "space"))
		},
	},
	{
		Name:        "get_wiki_page",
		Description: "A page as an OKF markdown document (YAML frontmatter, then the body).",
		Scope:       ScopeWikiRead,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"page_id": map[string]any{"type": "string"}},
			"required":   []string{"page_id"},
		},
		TargetType: "wiki_page",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			pageID, err := argString(args, "page_id")
			if err != nil {
				return nil, err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			md, err := rt.wikiSvc.GetPageOKF(ctx, id.OrgID, id.UserID, acc, pageID)
			if err != nil {
				return nil, err
			}
			return map[string]any{"id": pageID, "markdown": md}, nil
		},
	},
	{
		Name:        "get_wiki_knowledge_graph",
		Description: "One space's pages as nodes with an edge per in-space markdown link, to see how pages relate or find orphans.",
		Scope:       ScopeWikiRead,
		Permission:  wiki.PermAccess,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"space_slug": map[string]any{"type": "string"}},
			"required":   []string{"space_slug"},
		},
		TargetType: "wiki_space",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			spaceSlug, err := argString(args, "space_slug")
			if err != nil {
				return nil, err
			}
			acc, err := resolveWikiAccess(ctx, rt, id)
			if err != nil {
				return nil, err
			}
			swt, err := rt.wikiSvc.GetSpace(ctx, id.OrgID, id.UserID, acc, spaceSlug)
			if err != nil {
				return nil, err
			}
			flat := wiki.FlattenTree(swt.Tree)
			pathIndex := wiki.PagePathIndex(swt.Tree)

			nodes := make([]map[string]any, 0, len(flat))
			for _, n := range flat {
				nodes = append(nodes, map[string]any{"id": n.ID, "title": n.Title, "slug": n.Slug})
			}

			edges := []map[string]any{}
			for _, n := range flat {
				md, err := rt.wikiSvc.GetPageOKF(ctx, id.OrgID, id.UserID, acc, n.ID)
				if err != nil {
					continue
				}
				seen := map[string]bool{}
				for _, m := range okfLinkPattern.FindAllStringSubmatch(md, -1) {
					to := wiki.LinkedPageID(m[1], swt.Space.Slug, pathIndex)
					if to != "" && to != n.ID && !seen[to] {
						seen[to] = true
						edges = append(edges, map[string]any{"from": n.ID, "to": to})
					}
				}
			}
			return map[string]any{"space": swt.Space.Name, "nodes": nodes, "edges": edges}, nil
		},
	},
}
