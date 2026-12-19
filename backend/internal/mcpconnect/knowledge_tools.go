package mcpconnect

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/topics"
)

const (
	featureKnowledge = knowledge.FeatureKey

	recordKnowledgePerMinute = 30

	defaultMistakeLimit = 20
	maxMistakeLimit     = 100
)

const serverInstructions = `SadhakLab: the student's learning data only (courses, lessons, what they know, study plan). It holds no finance, notes or clipboard data. It keeps a durable memory of what this student knows. Three calls make a session:
1. START with ONE get_learning_context call (no arguments). It returns 3-5 targets to review or fix; a target with q is a saved question and p is its text. Pass the returned etag as "since" next time; {"nc":1} means nothing changed. You may send the questions you plan to ask in vet_questions; rep=true means already asked, so ask something new at lvl_next. With topic, topic.sec lists the note sections already stored.
2. Work from that context. today_plan is the student's path: its items (with section) are what to teach today, carried_over first; resume exactly there, never pick your own starting point. When an item is taught and recalled, list it in done:[{topic_tag,path_id}] on the knowledge op (one call records the points and moves the path on), and log the day with study_day. learner.insights are server-derived advice from the measured behavior: follow them. learner.behavior is measured from the last 28 days (peak_hour, avg_session_min, hit_rate vs hit_rate_7d, top_err): size and time the session to it, and use learner.notes as given. Teach targets in order; do not re-explain a point whose m is mastered or known. Call get only for something the context lacks; get action help (tool, op) shows any action's arguments.
3. END with ONE apply call holding every write as ops [{op, args}]: attempt for each answered saved question (question_id, score 0-100, gaps); knowledge for other points (outcome hit, miss or taught, level 0-4, misses with err_type and a short sig, sections for new notes); question for each new question worth keeping (repeats are matched, never duplicated); learner (notes: the FULL current list, max 8 short observations about how this student learns best, replacing the old list; refresh it when you learn something new, drop what no longer holds); mistake for mistakes in written work; analyze_jd for a job description. Reuse one idem_key per op so a retry is safe. If it returns a link, the student can review the session there.
Keep labels under 60 characters and never paste the student's text into sig.
Keep the notebook organised as you write: always pass subject and a concept (reuse an existing subject or concept, never invent a near-duplicate), name each point by its topic without a "wrong concept:" or "missed key point:" prefix, and never use a concept named like its subject. To tidy existing data call get action notebook, then apply op organize with all moves in one call; show the plan before any move that could merge points.
Save less, not more: a question is worth keeping only when it tests understanding the student will revise. A reference set (status codes, CLI flags, shortcuts, one family of words) is ONE question or ONE note section covering the whole set, never one entry per item. Put a new concept under the closest existing subject (HTTP status codes go under an existing area such as DevOps or Backend); never create a subject for a single concept. Never put a date in a title or label: the app already shows when it was saved.
Importing notes from another tool (Smriti, Notion, files): split the source by topic, never by size. Each topic becomes one note (journal op, or sections on knowledge) titled by what it covers, filed under the real subject and topic, and dated the day it was originally written (entry_date or section date), never today. No "(2/6)" chunk numbers, no "from <app>" titles, no "archive" subjects or topics: the server rejects them. Check get notebook first and skip what is already there.`

func (rt *Router) sessionContext(ctx context.Context, id mcpIdentity, args map[string]any) (any, error) {
	entitled, err := rt.callerEntitlements(ctx, id)
	if err != nil {
		return nil, err
	}
	if rt.know != nil && slices.Contains(entitled, featureKnowledge) {
		c, err := rt.know.Context(ctx, knowledge.ContextRequest{
			UserID: id.UserID,
			Topic:  optStringOr(args, "topic", ""),
			Since:  optStringOr(args, "since", ""),
			Cursor: optInt(args, "cursor", 0),
			Vet:    vetQuestions(args),
		})
		if err != nil {
			return nil, err
		}
		if !(c.Empty && len(args) == 0) {
			plan, err := rt.pathsRepo.TodayPlan(ctx, id.OrgID, id.UserID, time.Now())
			if err != nil {
				return nil, err
			}
			if c.NC == 1 {
				out := map[string]any{"nc": 1, "today_plan": plan}
				if len(c.Vet) > 0 {
					out["vet"] = c.Vet
				}
				return out, nil
			}
			return struct {
				knowledge.Context
				TodayPlan []paths.DayPlan `json:"today_plan"`
			}{c, plan}, nil
		}
	}
	lc, err := rt.coursesSvc.GetLearningContext(ctx, id.OrgID, id.UserID)
	if err != nil {
		return nil, err
	}
	plan, err := rt.pathsRepo.TodayPlan(ctx, id.OrgID, id.UserID, time.Now())
	if err != nil {
		return nil, err
	}
	return learningContext{LearningContext: lc, TodayPlan: plan}, nil
}

func vetQuestions(args map[string]any) []string {
	raw, _ := args["vet_questions"].([]any)
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		m, _ := v.(map[string]any)
		q, _ := m["q"].(string)
		out = append(out, q)
	}
	return out
}

func (rt *Router) recordKnowledge(ctx context.Context, id mcpIdentity, args map[string]any) (any, error) {
	if rt.know == nil {
		return nil, errFeatureDisabled
	}
	if rt.limiter != nil {
		if ok, wait := rt.limiter.Allow(ctx, "mcp:record_knowledge:"+id.UserID, recordKnowledgePerMinute, time.Minute); !ok {
			return nil, fmt.Errorf("record_knowledge is limited to %d calls a minute; retry in %ds", recordKnowledgePerMinute, int(wait.Seconds())+1)
		}
	}
	key := optStringOr(args, "idem_key", "")
	if undo, _ := args["undo"].(bool); undo {
		if key == "" {
			return nil, fmt.Errorf("undo needs the idem_key of the call to revert")
		}
		n, err := rt.know.UndoKey(ctx, id.UserID, key)
		if err != nil {
			return nil, err
		}
		return map[string]any{"undone": n}, nil
	}
	raw, _ := args["items"].([]any)
	secs, err := knowledgeSections(args)
	if err != nil {
		return nil, err
	}
	if err := checkSectionArgs(args, secs, time.Now()); err != nil {
		return nil, err
	}
	if len(raw) == 0 && len(secs) == 0 {
		return nil, fmt.Errorf("send items, sections or both")
	}
	out := map[string]any{}
	if len(raw) > 0 {
		items := make([]knowledge.BatchItem, 0, len(raw))
		for i, v := range raw {
			m, ok := v.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("items[%d] must be an object", i)
			}
			label := optStringOr(m, "label", optStringOr(m, "p", ""))
			items = append(items, knowledge.BatchItem{
				Concept: optStringOr(m, "c", ""),
				Label:   label,
				Outcome: knowledge.Outcome(optStringOr(m, "outcome", "")),
				Score:   optIntPtr(m, "score"),
				Level:   optInt(m, "level", 0),
				ErrType: optStringOr(m, "err_type", ""),
				Sig:     optStringOr(m, "sig", ""),
				Q:       optStringOr(m, "q", ""),
			})
		}

		res, err := rt.know.RecordBatch(ctx, id.UserID, id.OrgID, id.ConnectionID, key, items)
		if err != nil {
			return nil, err
		}
		out["res"] = res
	}
	if len(secs) > 0 {
		added, err := rt.know.AddSections(ctx, knowledge.SectionsRequest{
			UserID: id.UserID, ConnID: id.ConnectionID,
			Subject: optStringOr(args, "subject", ""), Concept: optStringOr(args, "concept", ""), Sections: secs,
		})
		if err != nil {
			if len(raw) > 0 {
				if _, uerr := rt.know.UndoKey(ctx, id.UserID, key); uerr != nil {
					err = errors.Join(err, fmt.Errorf("reverting items: %w", uerr))
				}
			}
			return nil, err
		}
		out["sections"] = added
	}
	return out, nil
}

func knowledgeSections(args map[string]any) ([]knowledge.Section, error) {
	raw, _ := args["sections"].([]any)
	out := make([]knowledge.Section, 0, len(raw))
	for i, v := range raw {
		m, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("sections[%d] must be an object", i)
		}
		out = append(out, knowledge.Section{Kind: optStringOr(m, "kind", ""), Title: optStringOr(m, "title", ""), Body: optStringOr(m, "body", ""), Date: optStringOr(m, "date", "")})
	}
	return out, nil
}

type compactMistake struct {
	ID string `json:"id"`
	C  string `json:"c"`
	T  string `json:"t"`
	O  string `json:"o"`
	S  string `json:"s"`
	D  string `json:"d"`
}

var learnerNotesTool = mcpTool{
	Name:        "save_learner_notes",
	Description: "Replace the stored notes about how this student learns (max 8, each up to 160 characters, e.g. \"needs an example before the rule\", \"loses focus after 25 minutes\"). Send the whole current list: anything you leave out is dropped. Observations only, never the student's own text. get_learning_context returns them as learner.notes beside the measured learner.behavior.",
	Scope:       ScopeSignals,
	Permission:  srs.PermUse,
	Feature:     featureKnowledge,
	InputSchema: map[string]any{
		"type":       "object",
		"properties": map[string]any{"notes": map[string]any{"type": "array", "maxItems": 8, "items": map[string]any{"type": "string", "maxLength": 160}}},
		"required":   []string{"notes"},
	},
	Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
		if rt.know == nil {
			return nil, errFeatureDisabled
		}
		raw, _ := args["notes"].([]any)
		notes := make([]string, 0, len(raw))
		for i, v := range raw {
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("notes[%d] must be a string", i)
			}
			notes = append(notes, s)
		}
		saved, err := rt.know.SetLearnerNotes(ctx, id.UserID, notes)
		if err != nil {
			return nil, err
		}
		return map[string]any{"notes": saved}, nil
	},
}

// applyDone marks path items done when a record_knowledge op carries done:[{topic_tag,
// path_id}]. It goes through callOp, so the paths scope, permission and activity log
// apply exactly as for an explicit problem_progress op.
func (rt *Router) applyDone(ctx context.Context, id mcpIdentity, args map[string]any) error {
	raw, _ := args["done"].([]any)
	if len(raw) == 0 {
		return nil
	}
	items := make([]any, 0, len(raw))
	for i, v := range raw {
		m, ok := v.(map[string]any)
		if !ok || optStringOr(m, "topic_tag", "") == "" || optStringOr(m, "path_id", "") == "" {
			return fmt.Errorf("done[%d] needs topic_tag and path_id", i)
		}
		items = append(items, map[string]any{"topic_tag": m["topic_tag"], "path_id": m["path_id"], "status": topics.StatusKnown})
	}
	t, _ := findTool("update_problem_progress")
	_, err := rt.callOp(ctx, id, t, map[string]any{"items": items})
	return err
}
