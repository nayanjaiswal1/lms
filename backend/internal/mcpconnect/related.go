package mcpconnect

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mindforge/backend/internal/dedupe"
	"github.com/mindforge/backend/internal/entries"
)

func relatedKinds(id mcpIdentity, skipKind string) []string {
	var kinds []string
	for _, k := range []struct{ kind, scope string }{
		{dedupe.KindPathItem, ScopePaths},
		{dedupe.KindCourseModule, ScopeCoursesRead},
		{dedupe.KindJournalEntry, ScopeJournal},
	} {
		if k.kind != skipKind && id.hasScope(k.scope) {
			kinds = append(kinds, k.kind)
		}
	}
	return kinds
}

func (rt *Router) matcher() *dedupe.Matcher {
	return dedupe.NewMatcher(rt.pool, rt.embedder, dedupe.ConfigFrom(rt.cfg))
}

func relatedContent(ctx context.Context, rt *Router, id mcpIdentity, titles, bodies, excludeIDs []string, skipKind string) ([][]dedupe.Hit, error) {
	return rt.matcher().Find(ctx, id.UserID, relatedKinds(id, skipKind), titles, bodies, excludeIDs)
}

type journalCreateResult struct {
	entries.CreateEntryResponse
	Related []dedupe.Hit `json:"related"`
}

func describeHits(hs []dedupe.Hit) string {
	labels := map[string]string{dedupe.KindPathItem: "an item in their path", dedupe.KindCourseModule: "a lesson in their course", dedupe.KindJournalEntry: "their journal entry"}
	seen := make([]string, len(hs))
	for n, h := range hs {
		seen[n] = fmt.Sprintf("%s %q (%s, id %s)", labels[h.Kind], h.Title, h.In, h.ID)
	}
	return strings.Join(seen, "; ")
}

func relatedWarnings(titles []string, hits [][]dedupe.Hit) []string {
	out := []string{}
	for i, hs := range hits {
		if len(hs) > 0 {
			out = append(out, fmt.Sprintf("%q resembles %s. Tell the student; if it is the same thing, remove the new one with delete or point to the existing one instead of copying it.", titles[i], describeHits(hs)))
		}
	}
	return out
}

func duplicateError(key string, hits [][]dedupe.Hit, selfResolved string) error {
	var errs []error
	for i, hs := range hits {
		var dups []dedupe.Hit
		for _, h := range hs {
			if h.Match == dedupe.MatchDuplicate && !(h.Certain && h.Kind == selfResolved) {
				dups = append(dups, h)
			}
		}
		if len(dups) > 0 {
			errs = append(errs, batchErrors(key, i, map[string]string{"title": "the student already has " + describeHits(dups)}))
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("nothing was added: some entries duplicate existing content. Point the student to the existing content, or pass allow_duplicate=true only if they confirm they want a second copy.\n%w", errors.Join(errs...))
}

func onlyKind(hits [][]dedupe.Hit, kind string) [][]dedupe.Hit {
	out := make([][]dedupe.Hit, len(hits))
	for i, hs := range hits {
		out[i] = []dedupe.Hit{}
		for _, h := range hs {
			if h.Kind == kind {
				out[i] = append(out[i], h)
			}
		}
	}
	return out
}
