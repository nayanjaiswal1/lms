package mcpconnect

import (
	"context"
	"fmt"
	"strings"

	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/qbank"
)

func init() { tools = append(tools, questionTools...) }

func strProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

const questionTarget = "learning_question"

var questionTools = []mcpTool{
	{
		Name:        "get_questions_overview",
		Description: "The student's questions summary: totals, readiness 0-100, weak and due counts, per-concept mastery and the 5 questions to revise next.",
		Scope:       ScopeSignals, Permission: practice.PermUse, TargetType: questionTarget,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, _ map[string]any) (any, error) {
			return rt.qbankSvc.Overview(ctx, id.UserID)
		},
	},
	{
		Name:        "list_questions",
		Description: "The student's saved questions, most important and weakest first. Search here before saving to see what they already have.",
		Scope:       ScopeSignals, Permission: practice.PermUse, TargetType: questionTarget,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"q":          strProp("Optional text to search in titles and concepts."),
			"concept":    strProp("Optional concept, e.g. PostgreSQL."),
			"state":      strProp("Optional: new, learning, weak, due, mastered."),
			"importance": strProp("Optional: low, medium, high, critical."),
			"limit":      map[string]any{"type": "integer", "description": "1-100, default 50."},
			"offset":     map[string]any{"type": "integer"},
		}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			limit := optInt(args, "limit", 50)
			if limit < 1 || limit > 100 {
				limit = 50
			}
			return rt.qbankSvc.List(ctx, id.UserID, qbank.ListFilter{
				Query: optStringOr(args, "q", ""), Topic: optStringOr(args, "concept", ""),
				State: optStringOr(args, "state", ""), Importance: optStringOr(args, "importance", ""),
				Limit: limit, Offset: max(0, optInt(args, "offset", 0)),
			})
		},
	},
	{
		Name:        "get_question",
		Description: "One question with its answer, takeaways, notes, knowledge status and level, every past attempt (answer, score, gaps) and related questions. Read it before enriching an answer or quizzing the student.",
		Scope:       ScopeSignals, Permission: practice.PermUse, TargetType: questionTarget,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"question_id": strProp("A question id, also given as q on get_learning_context targets.")}, "required": []string{"question_id"}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			qid, err := argString(args, "question_id")
			if err != nil {
				return nil, err
			}
			return rt.qbankSvc.Detail(ctx, id.UserID, qid)
		},
	},
	{
		Name:        "get_jd_analysis",
		Description: "Without analysis_id the student's job-description analyses, newest first. With it: readiness, concept coverage, gaps and every mapped question (kind matched = they already had it, created = added for this JD).",
		Scope:       ScopeSignals, Permission: practice.PermUse, TargetType: questionTarget,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"analysis_id": strProp("Optional.")}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if aid := optString(args, "analysis_id"); aid != nil {
				return rt.qbankSvc.Analysis(ctx, id.UserID, *aid)
			}
			return rt.qbankSvc.Analyses(ctx, id.UserID)
		},
	},
	{
		Name: "save_question",
		Description: "Without question_id: add a question to the student's learning memory, linked to a knowledge point of its concept. If they already have it (same or near-identical title) nothing is duplicated: the existing one comes back with duplicate=true and only gains what it lacked (empty answer, new takeaways, higher importance). " +
			"With question_id: update that question; to enrich an answer, read it with get_question and send the full improved answer.",
		Scope: ScopeSignals, Permission: practice.PermUse, TargetType: questionTarget,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"question_id": strProp("Optional; set to update an existing question."),
			"concept":     strProp("One technology or area, e.g. PostgreSQL; snapped to the student's existing concept. Required when adding."),
			"subject":     strProp("The student's existing subject the concept belongs to, e.g. Databases; never the concept's own name. Required when adding."),
			"title":       strProp("The question, self-contained. Required when adding."),
			"answer":      strProp("Markdown model answer with ### sections."),
			"takeaways":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "3-5 one-line facts to remember."},
			"importance":  strProp("low, medium, high or critical. Default medium."),
			"notes":       strProp("Update only: the student's own notes."),
		}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			takeaways := argStringSlice(args, "takeaways")
			if qid := optString(args, "question_id"); qid != nil {
				p := qbank.Patch{Topic: optString(args, "concept"), Title: optString(args, "title"), Answer: optString(args, "answer"),
					Importance: optString(args, "importance"), Notes: optString(args, "notes")}
				if takeaways != nil {
					p.Takeaways = &takeaways
				}
				return rt.qbankSvc.Update(ctx, id.UserID, *qid, p)
			}
			concept, subject := optStringOr(args, "concept", ""), optStringOr(args, "subject", "")
			if err := checkSubject(concept, subject); err != nil {
				return nil, err
			}
			return rt.qbankSvc.Save(ctx, id.UserID, orgPtr(id), qbank.SaveInput{
				Topic: concept, Subject: subject, Title: optStringOr(args, "title", ""),
				Answer: optStringOr(args, "answer", ""), Takeaways: takeaways, Importance: optStringOr(args, "importance", ""),
			})
		},
	},
	{
		Name: "record_question_attempt",
		Description: "Record the student's attempt at a saved question, from a conversation or a Claude Code session (pass code). It also counts as a record_knowledge entry for the question's point, so do not record that point again. " +
			"Give your score 0-100 (70+ counts as a hit), what was good as feedback and short gap labels. Reuse idem_key so a retry is not counted twice.",
		Scope: ScopeSignals, Permission: practice.PermUse, TargetType: questionTarget,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"question_id": strProp(""),
			"answer":      strProp("What the student answered, or a summary of what they built."),
			"code":        strProp("Optional code they wrote."),
			"score":       map[string]any{"type": "integer", "description": "0-100."},
			"feedback":    strProp("What was good."),
			"gaps":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Short labels of what was missing or wrong."},
			"source":      strProp("claude (default) or claude_code."),
			"idem_key":    strProp("Optional, max 100 characters."),
		}, "required": []string{"question_id", "answer", "score"}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			qid, err := argString(args, "question_id")
			if err != nil {
				return nil, err
			}
			source := optStringOr(args, "source", qbank.SourceClaude)
			if source != qbank.SourceClaudeCode {
				source = qbank.SourceClaude
			}
			q, a, err := rt.qbankSvc.Attempt(ctx, id.UserID, qid, qbank.AttemptInput{
				Answer: optStringOr(args, "answer", ""), Code: optString(args, "code"), Score: optIntPtr(args, "score"),
				Feedback: optStringOr(args, "feedback", ""), Gaps: argStringSlice(args, "gaps"),
				Source: source, IdemKey: optStringOr(args, "idem_key", ""),
			})
			if err != nil {
				return nil, err
			}
			return map[string]any{"question": q, "attempt": a}, nil
		},
	},
	{
		Name: "analyze_jd",
		Description: "Map a job description onto the student's questions: lists the questions the role needs, matches each to one they already have and creates only the missing ones. " +
			"Returns readiness, concept coverage, gaps and the mapped questions. At most 5 a day; needs the AI feature.",
		Scope: ScopeSignals, Permission: practice.PermUse, TargetType: questionTarget, Feature: "practice_ai",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"jd_text": strProp("The full job description, up to 10,000 characters."),
			"title":   strProp("Optional role title; inferred from the JD when empty."),
			"company": strProp("Optional company."),
		}, "required": []string{"jd_text"}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			return rt.qbankSvc.AnalyzeJD(ctx, id.UserID, orgPtr(id), qbank.JDInput{
				JDText: optStringOr(args, "jd_text", ""), Title: optStringOr(args, "title", ""), Company: optStringOr(args, "company", ""),
			})
		},
	},
}

func orgPtr(id mcpIdentity) *string {
	if id.OrgID == "" {
		return nil
	}
	return &id.OrgID
}

var topicFold = strings.NewReplacer("-", " ", "_", " ")

func checkSubject(concept, subject string) error {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return fmt.Errorf("missing required argument %q: pass the student's existing subject the concept belongs to, e.g. DevOps", "subject")
	}
	if strings.EqualFold(topicFold.Replace(subject), topicFold.Replace(strings.TrimSpace(concept))) {
		return fmt.Errorf("subject %q repeats the concept: put the concept under a broader existing subject, e.g. DevOps", subject)
	}
	return nil
}
