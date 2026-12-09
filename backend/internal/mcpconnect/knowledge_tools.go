package mcpconnect

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/mindforge/backend/internal/knowledge"
)

const (
	featureKnowledge = knowledge.FeatureKey

	recordKnowledgePerMinute = 30

	defaultMistakeLimit = 20
)

const serverInstructions = `MindForge keeps a durable memory of what this student knows. Three calls make a session:
1. START with ONE get_learning_context call (no arguments). It returns 3-5 targets to review or fix; a target with q is a saved question and p is its text. Pass the returned etag as "since" next time; {"nc":1} means nothing changed. You may send the questions you plan to ask in vet_questions; rep=true means already asked, so ask something new at lvl_next. With topic, topic.sec lists the note sections already stored.
2. Work from that context. Teach targets in order; do not re-explain a point whose m is mastered or known. Call get only for something the context lacks; get action help (tool, op) shows any action's arguments.
3. END with ONE apply call holding every write as ops [{op, args}]: attempt for each answered saved question (question_id, score 0-100, gaps); knowledge for other points (outcome hit, miss or taught, level 0-5, misses with err_type and a short sig, sections for new notes); question for each new question worth keeping (repeats are matched, never duplicated); mistake for mistakes in written work; analyze_jd for a job description. Reuse one idem_key per op so a retry is safe. If it returns a link, the student can review the session there.
Keep labels under 60 characters and never paste the student's text into sig.
Keep the notebook organised as you write: always pass subject and a concept (reuse an existing subject or concept, never invent a near-duplicate), name each point by its topic without a "wrong concept:" or "missed key point:" prefix, and never use a concept named like its subject. To tidy existing data call get action notebook, then apply op organize with all moves in one call; show the plan before any move that could merge points.`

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
			if c.NC == 1 {
				out := map[string]any{"nc": 1}
				if len(c.Vet) > 0 {
					out["vet"] = c.Vet
				}
				return out, nil
			}
			return c, nil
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
		out = append(out, knowledge.Section{Kind: optStringOr(m, "kind", ""), Title: optStringOr(m, "title", ""), Body: optStringOr(m, "body", "")})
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
