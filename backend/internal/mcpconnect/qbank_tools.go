package mcpconnect

import (
	"context"

	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/qbank"
)

func init() { tools = append(tools, qbankTools...) }

func strProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

var qbankTools = []mcpTool{
	{
		Name:        "get_bank_overview",
		Description: "Interview question bank summary: totals, readiness 0-100, per-topic mastery and the 5 questions to study next.",
		Scope:       ScopeInterviewPrep, Permission: practice.PermUse, TargetType: "question_bank",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, _ map[string]any) (any, error) {
			return rt.qbankSvc.Overview(ctx, id.UserID)
		},
	},
	{
		Name:        "list_bank_questions",
		Description: "Questions in the bank, most important first. Search here before saving to see what the student already has.",
		Scope:       ScopeInterviewPrep, Permission: practice.PermUse, TargetType: "question_bank",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"q":          strProp("Optional text to search in titles and topics."),
			"topic":      strProp("Optional exact topic."),
			"status":     strProp("Optional: not_attempted, in_progress, needs_revision, mastered."),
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
				Query: optStringOr(args, "q", ""), Topic: optStringOr(args, "topic", ""),
				Status: optStringOr(args, "status", ""), Importance: optStringOr(args, "importance", ""),
				Limit: limit, Offset: max(0, optInt(args, "offset", 0)),
			})
		},
	},
	{
		Name:        "get_bank_question",
		Description: "One question with its answer, takeaways, notes, every past attempt (answer, score, gaps) and related questions. Read it before enriching an answer or quizzing the student.",
		Scope:       ScopeInterviewPrep, Permission: practice.PermUse, TargetType: "question_bank",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"question_id": strProp("")}, "required": []string{"question_id"}},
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
		Description: "Without analysis_id the student's JD analyses, newest first. With it: readiness, topic coverage, gaps and every mapped question (kind matched = already in the bank, created = added for this JD).",
		Scope:       ScopeInterviewPrep, Permission: practice.PermUse, TargetType: "question_bank",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{"analysis_id": strProp("Optional.")}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if aid := optString(args, "analysis_id"); aid != nil {
				return rt.qbankSvc.Analysis(ctx, id.UserID, *aid)
			}
			return rt.qbankSvc.Analyses(ctx, id.UserID)
		},
	},
	{
		Name: "save_bank_question",
		Description: "Without question_id: add a question; if the student already has it (same or near-identical title) nothing is duplicated, the existing one is returned with duplicate=true and only gains what it lacked (empty answer, new takeaways, higher importance). " +
			"With question_id: update that question; to enrich an answer, read it with get_bank_question and send the full improved answer.",
		Scope: ScopeInterviewPrep, Permission: practice.PermUse, TargetType: "question_bank",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"question_id": strProp("Optional; set to update an existing question."),
			"topic":       strProp("One technology or area, e.g. PostgreSQL. Reuse an existing topic name. Required when adding."),
			"title":       strProp("The question as an interviewer would ask it. Required when adding."),
			"answer":      strProp("Markdown model answer with ### sections."),
			"takeaways":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "3-5 one-line facts to remember."},
			"importance":  strProp("low, medium, high or critical. Default medium."),
			"notes":       strProp("Update only: the student's own notes."),
		}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			takeaways := argStringSlice(args, "takeaways")
			if qid := optString(args, "question_id"); qid != nil {
				p := qbank.Patch{Topic: optString(args, "topic"), Title: optString(args, "title"), Answer: optString(args, "answer"),
					Importance: optString(args, "importance"), Notes: optString(args, "notes")}
				if takeaways != nil {
					p.Takeaways = &takeaways
				}
				return rt.qbankSvc.Update(ctx, id.UserID, *qid, p)
			}
			return rt.qbankSvc.Save(ctx, id.UserID, orgPtr(id), qbank.SaveInput{
				Topic: optStringOr(args, "topic", ""), Title: optStringOr(args, "title", ""), Answer: optStringOr(args, "answer", ""),
				Takeaways: takeaways, Importance: optStringOr(args, "importance", ""),
			})
		},
	},
	{
		Name: "record_bank_attempt",
		Description: "Record the student's attempt at a bank question, from a conversation or a Claude Code session (pass code). " +
			"Give your own score 0-100 (80+ mastered, under 50 needs revision), feedback and gaps; without score the answer is AI-graded. Reuse idem_key so a retry is not counted twice.",
		Scope: ScopeInterviewPrep, Permission: practice.PermUse, TargetType: "question_bank",
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"question_id": strProp(""),
			"answer":      strProp("What the student answered, or a summary of what they built."),
			"code":        strProp("Optional code they wrote."),
			"score":       map[string]any{"type": "integer", "description": "0-100."},
			"feedback":    strProp("What was good."),
			"gaps":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Short labels of what was missing or wrong."},
			"source":      strProp("claude (default) or claude_code."),
			"idem_key":    strProp("Optional, max 120 characters."),
		}, "required": []string{"question_id", "answer"}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			qid, err := argString(args, "question_id")
			if err != nil {
				return nil, err
			}
			q, a, err := rt.qbankSvc.Attempt(ctx, id.UserID, qid, qbank.AttemptInput{
				Answer: optStringOr(args, "answer", ""), Code: optString(args, "code"), Score: optIntPtr(args, "score"),
				Feedback: optStringOr(args, "feedback", ""), Gaps: argStringSlice(args, "gaps"),
				Source: optStringOr(args, "source", qbank.SourceClaude), IdemKey: optStringOr(args, "idem_key", ""),
			})
			if err != nil {
				return nil, err
			}
			return map[string]any{"question": q, "attempt": a}, nil
		},
	},
	{
		Name: "analyze_jd",
		Description: "Map a job description onto the student's bank: lists the questions the role needs, matches each to an existing question and creates only the missing ones. " +
			"Returns readiness, topic coverage, gaps and the mapped questions. At most 5 a day.",
		Scope: ScopeInterviewPrep, Permission: practice.PermUse, TargetType: "question_bank",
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
