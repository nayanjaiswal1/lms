package mcpconnect

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/mistakes"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/srs"
)

// learning tools of the AI connector; assembled into tools in tools.go.
var learningTools = []mcpTool{
	{
		Name:        "list_my_courses",
		Description: "The courses the student is enrolled in, with their progress, how many learners each course has and its instructor. Instructor headline, bio and profile_slug appear only when the instructor has a public profile.",
		Scope:       ScopeCoursesRead,
		Permission:  permActiveMember,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, _ map[string]any) (any, error) {
			enrollments, err := rt.coursesRepo.AllMyEnrollments(ctx, id.UserID, id.OrgID, false)
			if err != nil {
				return nil, err
			}
			return myCourses(enrollments), nil
		},
	},
	{
		Name:        "get_lesson",
		Description: "A lesson module's content (title, body, knowledge checks).",
		Scope:       ScopeCoursesRead,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"module_id": map[string]any{"type": "string"}},
			"required":   []string{"module_id"},
		},
		TargetType: "course_module",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			return rt.coursesSvc.GetModuleContent(ctx, id.OrgID, id.UserID, moduleID)
		},
	},
	{
		Name:        "get_my_lesson_note",
		Description: "The student's personal note on a lesson module, if any.",
		Scope:       ScopeNotesWrite,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"module_id": map[string]any{"type": "string"}},
			"required":   []string{"module_id"},
		},
		TargetType: "course_module",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			note, err := rt.coursesSvc.GetMyLessonNote(ctx, id.OrgID, id.UserID, moduleID)
			if errors.Is(err, courses.ErrNotFound) {
				return map[string]any{"content": nil}, nil
			}
			return note, err
		},
	},
	{
		Name:        "save_my_lesson_note",
		Description: "Write or replace the student's personal note on a lesson module, e.g. when they ask you to save an explanation; content is the full note.",
		Scope:       ScopeNotesWrite,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"module_id": map[string]any{"type": "string"},
				"content":   map[string]any{"type": "string", "description": "The full note text to save, replacing any previous note for this module."},
			},
			"required": []string{"module_id", "content"},
		},
		TargetType: "course_module",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			note, err := rt.coursesSvc.GetMyLessonNote(ctx, id.OrgID, id.UserID, moduleID)
			if errors.Is(err, courses.ErrNotFound) {
				return nil, nil
			}
			return note, err
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			content, err := argString(args, "content")
			if err != nil {
				return nil, err
			}
			return rt.coursesSvc.SaveLessonNote(ctx, id.OrgID, id.UserID, moduleID, content, "ai")
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if entry.BeforeState == nil {
				return rt.coursesRepo.DeleteLessonNote(ctx, id.OrgID, id.UserID, entry.TargetID)
			}
			var before courses.LessonNote
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.coursesSvc.SaveLessonNote(ctx, id.OrgID, id.UserID, entry.TargetID, before.Content, before.Source)
			return err
		},
	},
	{
		Name:        "log_understanding",
		Description: "Record what the student understood or still struggles with in a lesson, in their own terms where possible; it weights their revision plan.",
		Scope:       ScopeSignals,
		Permission:  permActiveMember,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"module_id": map[string]any{"type": "string"},
				"summary":   map[string]any{"type": "string", "description": "A short summary, in the student's own terms where possible, of what they now understand or where they're still stuck."},
			},
			"required": []string{"module_id", "summary"},
		},
		TargetType: "course_module",
		BeforeState: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			ref, err := rt.coursesSvc.GetMyReflection(ctx, id.OrgID, id.UserID, moduleID)
			if errors.Is(err, courses.ErrNotFound) {
				return nil, nil
			}
			return ref, err
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			moduleID, err := argString(args, "module_id")
			if err != nil {
				return nil, err
			}
			summary, err := argString(args, "summary")
			if err != nil {
				return nil, err
			}
			return rt.coursesSvc.LogUnderstanding(ctx, id.OrgID, id.UserID, moduleID, summary)
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			if entry.BeforeState == nil {
				return rt.coursesRepo.DeleteReflection(ctx, id.OrgID, id.UserID, entry.TargetID)
			}
			var before courses.LessonReflection
			if err := decodeBeforeState(entry, &before); err != nil {
				return err
			}
			_, err := rt.coursesRepo.UpsertReflection(ctx, courses.LessonReflection{
				OrgID: id.OrgID, UserID: id.UserID, ModuleID: entry.TargetID, Response: before.Response, Source: before.Source,
			})
			return err
		},
	},
	{
		Name:        "get_next_topic",
		Description: "What to learn next, by rule: the unfinished course touched most recently (reason \"continue\"), else an enrolled course not yet opened (\"start\"), else a new course ranked by stated interests, difficulty step and rating. skip_course_ids excludes earlier suggestions.",
		Scope:       ScopeCoursesRead,
		Permission:  permActiveMember,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"skip_course_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Course ids already suggested; excluded from the result."},
		}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			skip, _ := args["skip_course_ids"].([]any)
			ids := make([]string, 0, len(skip))
			for _, v := range skip {
				if s, ok := v.(string); ok {
					ids = append(ids, s)
				}
			}
			return rt.coursesSvc.GetNextTopic(ctx, id.OrgID, id.UserID, ids)
		},
	},
	{
		Name:        "get_learning_context",
		Description: "Call this FIRST at the start of an open-ended conversation about the student's courses, practice, or progress, in any subject. Skip it when the request is a targeted write (save/update one problem, mistake or note): go straight to the write tools. With knowledge memory on it returns a session plan of 3-5 targets t:[{r,c,p,l,m,e?,s?,ru?}] (r point ref, c concept, p point, l level, m status, e error type, s error signature): teach those first, then record every assessed point with record_knowledge. Pass the returned etag as since; {nc:1} means nothing changed. Optional: topic narrows the concepts and adds topic:{c,sec,lm}: the concept's stored section titles (sec) and last live miss (lm), so you write only what is missing; vet_questions:[{q}] lists questions you plan to ask and vet marks the ones already asked (rep) with lvl_next to ask instead; cursor continues when next is set. mode returning adds cl, a cluster summary. Without it, or for a student with no recorded points and no arguments, it returns their enrolled courses with completion percentages, recent lesson reflections, and today_plan: the current day's items per learning path (paused, paused_since, days_behind when waiting on an unfinished day, and carried-over items). This exists so the student never has to re-explain their level, recent mistakes, or what they were last working on.",
		Scope:       ScopeCoursesRead,
		Permission:  permActiveMember,
		InputSchema: map[string]any{"type": "object", "properties": map[string]any{
			"topic":         map[string]any{"type": "string", "description": "Optional concept key or prefix to plan for."},
			"since":         map[string]any{"type": "string", "description": "The etag of your last plan; returns {nc:1} when nothing changed."},
			"cursor":        map[string]any{"type": "integer", "description": "Offset into the ranked list, from a previous next."},
			"vet_questions": map[string]any{"type": "array", "description": "Questions you plan to ask, to check for repeats.", "items": map[string]any{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}, "c": map[string]any{"type": "string"}, "p": map[string]any{"type": "string"}}, "required": []string{"q"}}},
		}},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			return rt.sessionContext(ctx, id, args)
		},
	},
	{
		Name:        "record_knowledge",
		Description: "Record what the student showed in this exchange, once per exchange, after you assess it: items:[{c concept, label (the point, max 60 chars), outcome hit|miss|taught, level 0-4, score? 0-100, err_type?, sig? (max 120 chars, the error in your words, never the student's text), q? (the question asked)}], up to 20. idem_key makes a retry safe; undo=true with the same idem_key reverts the call. Also stores notes on one concept: concept, subject? (the course or field, e.g. Django), sections:[{kind explanation|example|gotcha|qa|problem|session, title (max 120), body (max 4000)}], up to 10. The server snaps concept to the student's existing one, stores only sections whose body is new, and returns sections:{c, subject, covered:[titles], added:[titles], skipped_duplicates}: call get_learning_context with topic first and send only what its topic.sec lacks. Sections cannot be undone. Send items, sections or both. Returns res:[{r,l_next,due,m}] for items: ask the next question for that point at l_next. Limited to 30 calls a minute. Mistakes in written work still go through log_mistake.",
		Scope:       ScopeSignals,
		Permission:  srs.PermUse,
		Feature:     featureKnowledge,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"items": map[string]any{
					"type": "array", "maxItems": knowledge.MaxBatchItems,
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"c":        map[string]any{"type": "string", "description": "Concept key, e.g. \"go/concurrency\"."},
							"p":        map[string]any{"type": "string", "description": "Point key hint; used as the label when label is absent."},
							"label":    map[string]any{"type": "string", "description": "The knowledge point, max 60 characters."},
							"outcome":  map[string]any{"type": "string", "enum": []string{"hit", "miss", "taught"}},
							"score":    map[string]any{"type": "integer", "minimum": 0, "maximum": 100},
							"level":    map[string]any{"type": "integer", "minimum": 0, "maximum": knowledge.LevelMax},
							"err_type": map[string]any{"type": "string", "enum": []string{"misconception", "forgot", "confused", "syntax", "edge_case", "other"}},
							"sig":      map[string]any{"type": "string", "description": "Short error signature, max 120 characters."},
							"q":        map[string]any{"type": "string", "description": "The question asked; only a fingerprint is stored."},
						},
						"required": []string{"c", "outcome", "level"},
					},
				},
				"concept": map[string]any{"type": "string", "description": "Concept the sections belong to, e.g. \"django/querysets\"; required with sections."},
				"subject": map[string]any{"type": "string", "description": "Course or field the concept sits in (max 60 characters); defaults to the concept's existing one."},
				"sections": map[string]any{
					"type": "array", "maxItems": knowledge.MaxSections,
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"kind":  map[string]any{"type": "string", "enum": knowledge.SectionKinds},
							"title": map[string]any{"type": "string", "description": "Short title, max 120 characters."},
							"body":  map[string]any{"type": "string", "description": "The note, max 20000 characters."},
							"date":  map[string]any{"type": "string", "description": "YYYY-MM-DD, the day the note was written; omit for today. Send the original date when importing older notes."},
						},
						"required": []string{"kind", "title", "body"},
					},
				},
				"idem_key": map[string]any{"type": "string", "description": "Unique per call (max 100 characters); reuse it to retry or undo."},
				"undo":     map[string]any{"type": "boolean", "description": "Revert every item recorded under idem_key."},
				"done":     map[string]any{"type": "array", "maxItems": 20, "description": "apply only: path items to mark done once the points are recorded, so no separate problem_progress op is needed. Needs the paths scope; undo does not reopen them.", "items": map[string]any{"type": "object", "required": []string{"topic_tag", "path_id"}, "properties": map[string]any{"topic_tag": map[string]any{"type": "string"}, "path_id": map[string]any{"type": "string"}}}},
			},
			"required": []string{"idem_key"},
		},
		TargetType: "knowledge_points",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			return rt.recordKnowledge(ctx, id, args)
		},
	},
	learnerNotesTool,
	{
		Name:        "log_mistake",
		Description: "Record a distinct mistake the student made, in any subject (a grammar rule, a wrong concept, a misread problem, a slip in a proof) as a structured, timestamped event. Log every distinct error in ONE call: put them all in the mistakes array (up to 20, logged atomically), or for a single error pass category/sub_topic/original_text/corrected_text directly. topic_tag (from get_paths today or items) links the mistakes to the problem or lesson they happened on. Call it after correcting any piece of student writing or work — never explain a mistake in chat and let it disappear, and never create a course module just to store one; this is the only place mistakes are recorded. Before re-explaining a rule, check get_mistake_history first — if the student has seen it 3+ times with no improvement, change the example or analogy instead of repeating the same explanation.",
		Scope:       ScopeSignals,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"category":         map[string]any{"type": "string", "description": "Short topic of the mistake, up to 60 characters, in whatever language the student uses (e.g. \"tense\", \"off-by-one\", \"unit conversion\"). Name the topic, never the kind of slip: do not use \"wrong concept\", \"missed key point\", \"code bug\" or \"other\"."},
				"sub_topic":        map[string]any{"type": "string", "description": "The specific rule, e.g. \"present perfect vs simple past\". This becomes the notebook title, so write it as a short topic without a \"category:\" prefix."},
				"err_type":         map[string]any{"type": "string", "enum": []string{"misconception", "forgot", "confused", "syntax", "edge_case", "other"}, "description": "Optional — why it went wrong; feeds the knowledge ledger."},
				"original_text":    map[string]any{"type": "string", "description": "What the student wrote or said."},
				"corrected_text":   map[string]any{"type": "string", "description": "The corrected version."},
				"context_tag":      map[string]any{"type": "string", "description": "Free label grouping the activity, e.g. image-description, presentation-practice, journal-writing, interview-prep."},
				"source_module_id": map[string]any{"type": "string", "description": "Optional — set only if this happened while working through a specific lesson."},
				"path_id":          map[string]any{"type": "string", "description": "Optional — the learning path (from get_paths) this mistake belongs to."},
				"subject":          map[string]any{"type": "string", "description": "Broad subject the notebook files this under, e.g. \"English\", \"DSA\", \"Django\". Reuse an existing one; never combine two or use an activity such as \"Interview prep + English\"."},
				"topic_tag":        map[string]any{"type": "string", "description": "Optional — the path item (problem/lesson) topic_tag these mistakes belong to; shared by every mistake in the call. With no path item, pass the concept name here (e.g. \"Decorators\", \"Django ORM\", \"Car Fleet\") so the mistake is filed under that concept and not under a catch-all named like its subject."},
				"mistakes": map[string]any{
					"type":        "array",
					"description": "Several mistakes in one call, across any number of problems (give each its own topic_tag); the top-level category/sub_topic/original_text/corrected_text are then not needed. context_tag, source_module_id, path_id, subject and topic_tag apply to every item that does not set its own.",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"category":       map[string]any{"type": "string"},
							"sub_topic":      map[string]any{"type": "string"},
							"original_text":  map[string]any{"type": "string"},
							"corrected_text": map[string]any{"type": "string"},
							"topic_tag":      map[string]any{"type": "string", "description": "Optional — overrides the top-level topic_tag for this mistake, so one call can cover several problems."},
							"err_type":       map[string]any{"type": "string", "enum": []string{"misconception", "forgot", "confused", "syntax", "edge_case", "other"}, "description": "Optional — why it went wrong; feeds the knowledge ledger."},
						},
						"required": []string{"category", "sub_topic", "original_text", "corrected_text"},
					},
				},
			},
		},
		TargetType: "mistake_entry",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			reqs, err := mistakeRequests(args)
			if err != nil {
				return nil, err
			}
			return rt.mistakesSvc.LogMistakes(ctx, id.UserID, reqs)
		},
		Revert: func(ctx context.Context, rt *Router, id mcpIdentity, entry ActionLogEntry) error {
			var entries []mistakes.Entry
			if err := decodeAfterState(entry, &entries); err != nil {
				var single mistakes.Entry
				if err := decodeAfterState(entry, &single); err != nil {
					return err
				}
				entries = []mistakes.Entry{single}
			}
			for _, e := range entries {
				if err := rt.mistakesRepo.Delete(ctx, id.UserID, e.ID); err != nil && !errors.Is(err, mistakes.ErrNotFound) {
					return err
				}
			}
			return nil
		},
	},
	{
		Name:        "get_mistake_history",
		Description: "List the student's past mistakes, newest first, one page at a time ({items, next_offset}; pass next_offset as offset for the next page), optionally filtered by category, context_tag, path_id, topic_tag (one problem/lesson) and/or subject — use this to see the pattern behind a mistake before re-explaining a rule. Each entry has a status (new, recurring, improving, resolved); resolved means the mistake's revision card is mastered (review interval >= 21 days). With summary=true it instead returns per-category mistake counts and trend (worsening/stable/improving) — call that to answer \"what am I actually struggling with\" or to pick a weak area to focus on; it honours the path_id and subject filters only.",
		Scope:       ScopeSignals,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": withPaging(map[string]any{
				"category":    map[string]any{"type": "string", "description": "Optional — exact category label as logged."},
				"path_id":     map[string]any{"type": "string", "description": "Optional — only mistakes logged against this learning path."},
				"subject":     map[string]any{"type": "string", "description": "Optional — only mistakes logged under this subject."},
				"context_tag": map[string]any{"type": "string", "description": "Optional — filter to one activity, e.g. journal-writing."},
				"topic_tag":   map[string]any{"type": "string", "description": "Optional — only mistakes logged against this path item (problem/lesson)."},
				"summary":     map[string]any{"type": "boolean", "description": "Return per-category counts and trend instead of the entries."},
				"point_ref":   map[string]any{"type": "integer", "description": "Optional — only the mistakes behind this knowledge point (its r from get_learning_context)."},
				"compact":     map[string]any{"type": "boolean", "description": "Short rows {id,c,t,o,s,d} (category, sub_topic, original, status, date) to save tokens."},
			}, defaultMistakeLimit, maxMistakeLimit),
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			if summary, _ := args["summary"].(bool); summary {
				return rt.mistakesRepo.Summary(ctx, id.UserID, mistakes.ListFilter{PathID: optString(args, "path_id"), Subject: optString(args, "subject")})
			}
			limit, offset, err := pageArgs(args, defaultMistakeLimit, maxMistakeLimit)
			if err != nil {
				return nil, err
			}
			entries, err := rt.mistakesRepo.List(ctx, id.UserID, mistakes.ListFilter{
				Category:   optString(args, "category"),
				ContextTag: optString(args, "context_tag"),
				PathID:     optString(args, "path_id"),
				TopicTag:   optString(args, "topic_tag"),
				Subject:    optString(args, "subject"),
				PointRef:   optIntPtr(args, "point_ref"),
				Limit:      limit + 1,
				Offset:     offset,
			})
			if err != nil {
				return nil, err
			}
			if compact, _ := args["compact"].(bool); compact {
				rows := make([]compactMistake, 0, len(entries))
				for _, e := range entries {
					rows = append(rows, compactMistake{ID: e.ID, C: e.Category, T: e.SubTopic, O: e.OriginalText, S: e.Status, D: e.CreatedAt.Format("2006-01-02")})
				}
				return pageOf(rows, limit, offset), nil
			}
			return pageOf(entries, limit, offset), nil
		},
	},
	{
		Name:        "get_due_revisions",
		Description: "Get everything due for spaced revision right now, one page at a time: mistake_cards (answer each with mark_revision_result and its card_id) and path_items (re-test with a one-line recall, then call update_problem_progress with reviewed=true). Mistake cards come first; total counts both lists and next_offset, when present, is the offset of the next page. Call this FIRST, before starting any new practice or study session, and surface anything due before jumping into new content. Optionally narrow to one path_id.",
		Scope:       ScopeSignals,
		Permission:  srs.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": withPaging(map[string]any{"path_id": map[string]any{"type": "string", "description": "Optional — only revisions of this learning path (mistake cards are omitted)."}}, defaultRevisionLimit, maxRevisionLimit),
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			limit, offset, err := pageArgs(args, defaultRevisionLimit, maxRevisionLimit)
			if err != nil {
				return nil, err
			}
			pathID := optString(args, "path_id")
			out := dueRevisions{MistakeCards: []dueMistakeCard{}, PathItems: []paths.DueRevision{}}
			if pathID == nil {
				cards, total, err := rt.srsRepo.GetDueCardsBySource(ctx, id.UserID, "mistake", limit, offset)
				if err != nil {
					return nil, err
				}
				out.Total = total
				for _, c := range cards {
					out.MistakeCards = append(out.MistakeCards, dueMistakeCard{CardID: c.ID, Front: c.Front, Back: c.Back, DueDate: c.DueDate,
						IntervalDays: c.IntervalDays, Repetitions: c.Repetitions, Lapses: c.Lapses, LastReviewedAt: c.LastReviewedAt})
				}
			}
			items, err := rt.pathsRepo.DueRevisions(ctx, id.UserID, pathID, time.Now())
			if err != nil {
				return nil, err
			}
			start := min(max(0, offset-out.Total), len(items))
			end := min(start+limit-len(out.MistakeCards), len(items))
			out.PathItems = append(out.PathItems, items[start:end]...)
			out.Total += len(items)
			out.NextOffset = nextOffset(offset, limit, out.Total)
			return out, nil
		},
	},
	{
		Name:        "mark_revision_result",
		Description: "Record whether the student got a due revision right or wrong just now, and reschedule it — the interval grows on a correct answer and shortens/resets on a wrong one. card_id comes from get_due_revisions. Pass answer_text with what the student actually said or typed (free text is fine, no multiple choice needed) so their answer is saved with the result.",
		Scope:       ScopeSignals,
		Permission:  srs.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"card_id":               map[string]any{"type": "string", "description": "The srs card id from get_due_revisions."},
				"was_correct_this_time": map[string]any{"type": "boolean"},
				"answer_text":           map[string]any{"type": "string", "description": "Optional. The student's own answer in free text, stored with this review."},
			},
			"required": []string{"card_id", "was_correct_this_time"},
		},
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			cardID, err := argString(args, "card_id")
			if err != nil {
				return nil, err
			}
			wasCorrect, _ := args["was_correct_this_time"].(bool)
			attempt := srs.Attempt{Mode: srs.ModeFlashcard}
			if answer := optStringOr(args, "answer_text", ""); answer != "" {
				attempt = srs.Attempt{Mode: srs.ModeFreeText, Answer: answer}
			}
			return srs.ReviewCard(ctx, rt.srsRepo, id.UserID, cardID, qualityFromBool(wasCorrect), attempt)
		},
	},
	{
		Name:        "get_interview_prep_plan",
		Description: "Without plan_id every plan, newest first. With plan_id the plan and its rounds (conceptual/behavioral/coding, status, score, practice_session_id), without question text. With plan_id and report=true the readiness report of a targeted plan once both rounds are done.",
		Scope:       ScopeInterviewPrep,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"plan_id": map[string]any{"type": "string", "description": "Optional; omit to list all plans."},
				"report":  map[string]any{"type": "boolean", "description": "With plan_id: return the readiness report instead of the plan."},
			},
		},
		TargetType: "interview_prep_plan",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			planID := optString(args, "plan_id")
			if planID == nil {
				return rt.interviewPrepSvc.ListPlans(ctx, id.UserID)
			}
			if report, _ := args["report"].(bool); report {
				return rt.interviewPrepSvc.GetReport(ctx, *planID, id.UserID)
			}
			return rt.interviewPrepSvc.GetPlan(ctx, *planID, id.UserID)
		},
	},
	{
		Name:        "get_interview_prep_round",
		Description: "The questions, given answers and AI feedback of a conceptual or behavioral round; session_id is the round's practice_session_id.",
		Scope:       ScopeInterviewPrep,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"session_id": map[string]any{"type": "string", "description": "The round's practice_session_id, from get_interview_prep_plan."}},
			"required":   []string{"session_id"},
		},
		TargetType: "interview_prep_round",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			sessionID, err := argString(args, "session_id")
			if err != nil {
				return nil, err
			}
			return rt.interviewPrepSvc.GetRoundSession(ctx, sessionID, id.UserID)
		},
	},
	{
		Name:        "submit_interview_prep_round_answer",
		Description: "Answer one question (position) of a conceptual or behavioral round; it is AI-graded (score, strengths, gaps, suggested answer), readable afterwards via get_interview_prep.",
		Scope:       ScopeInterviewPrep,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"session_id":  map[string]any{"type": "string", "description": "The round's practice_session_id, from get_interview_prep_plan."},
				"position":    map[string]any{"type": "integer", "description": "The question's position within the round."},
				"answer_text": map[string]any{"type": "string"},
			},
			"required": []string{"session_id", "position", "answer_text"},
		},
		TargetType: "interview_prep_round",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			sessionID, err := argString(args, "session_id")
			if err != nil {
				return nil, err
			}
			answerText, err := argString(args, "answer_text")
			if err != nil {
				return nil, err
			}
			position := optInt(args, "position", -1)
			if position < 0 {
				return nil, fmt.Errorf("missing required argument %q", "position")
			}
			return rt.interviewPrepSvc.SubmitRoundAnswer(ctx, sessionID, id.UserID, position, answerText)
		},
	},
	{
		Name:        "submit_interview_prep_coding_item",
		Description: "Submit code for one item of a coding round: it runs against the item's test cases and is graded.",
		Scope:       ScopeInterviewPrep,
		Permission:  practice.PermUse,
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"plan_id":  map[string]any{"type": "string"},
				"round_id": map[string]any{"type": "string"},
				"item_id":  map[string]any{"type": "string"},
				"code":     map[string]any{"type": "string"},
				"language": map[string]any{"type": "string"},
			},
			"required": []string{"plan_id", "round_id", "item_id", "code", "language"},
		},
		TargetType: "interview_prep_coding_item",
		Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
			planID, err := argString(args, "plan_id")
			if err != nil {
				return nil, err
			}
			roundID, err := argString(args, "round_id")
			if err != nil {
				return nil, err
			}
			itemID, err := argString(args, "item_id")
			if err != nil {
				return nil, err
			}
			code, err := argString(args, "code")
			if err != nil {
				return nil, err
			}
			language, err := argString(args, "language")
			if err != nil {
				return nil, err
			}
			return rt.interviewPrepSvc.SubmitCodingItem(ctx, planID, roundID, itemID, id.UserID, code, language)
		},
	},
}
