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

const serverInstructions = `MindForge keeps a durable memory of what this student knows.
1. At the start of a learning session call get_learning_context (no arguments). It returns a short plan of 3-5 targets: points to review or fix. Pass the returned etag as "since" next time; {"nc":1} means nothing changed.
2. Before asking a question, you may send it in vet_questions; entries with rep=true were already asked, so ask something new at lvl_next.
3. After you assess an answer, call record_knowledge once per exchange with every point: outcome hit, miss or taught, level 0-5, and for misses an err_type and a short sig. Reuse one idem_key per call so a retry is safe; undo=true with the same idem_key reverts it.
4. Teach the targets in order; do not re-explain a point whose m is mastered or known.
5. Before writing notes on a concept, call get_learning_context with topic: topic.sec lists the section titles already stored. Send only new ones in record_knowledge sections (concept, subject, [{kind,title,body}]); the server snaps the concept and skips repeats.
6. Mistakes in written work still go through log_mistake.
7. To save a whole session at once, send every write as one apply call: ops [{op, args}] with op record_knowledge, log_mistake, save_path_items, save_lesson or link_concept. If it returns a link, the student can review the session there.
8. Interview prep: whenever the conversation (or a Claude Code session) covers an interview question, keep the question bank in sync without being asked. Search it first (get_question_bank list with q); save_question_bank question adds a missing one or, on a match (duplicate=true), returns the existing one: read it and send an improved full answer with its question_id only when you learned something new. When the student answered or solved it, save_question_bank attempt with your score 0-100, gaps and, from Claude Code, the code. For a job description use save_question_bank analyze_jd. get_question_bank overview lists what to revise next.
Keep labels under 60 characters and never paste the student's text into sig.`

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
