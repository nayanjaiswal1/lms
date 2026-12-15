package mcpconnect

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/qbank"
)

const notebookTarget = "notebook"

func init() {
	tools = append(tools,
		mcpTool{
			Name:        "get_notebook",
			Description: "Read the notebook subject by subject. With no subject it returns only each subject's name, topic names and point count, plus duplicate_questions: groups of near-identical saved questions, best one first (keep), and similar_subjects: pairs of subjects that look like one. Each subject also counts notes (journal entries and saved sections). Pass a subject to get that subject's concepts -> [r, label, status], note_only: concepts that hold notes but no points, with their note count, and dupes: groups of r whose labels are the same point (case, punctuation or a \"(2)\" suffix aside). Use it to review or tidy, then send every fix in one apply organize op.",
			Scope:       ScopeSignals, Permission: practice.PermUse, TargetType: notebookTarget,
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"subject": strProp("Subject to read in full. Omit to get the outline of every subject.")}},
			Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
				svc := knowledge.NewService(rt.pool)
				subject := optStringOr(args, "subject", "")
				if subject == "" {
					outline, err := svc.NotebookOutline(ctx, id.UserID)
					if err != nil {
						return nil, err
					}
					dups, err := rt.qbankSvc.Duplicates(ctx, id.UserID)
					return map[string]any{"subjects": outline, "duplicate_questions": dups}, err
				}
				return svc.Notebook(ctx, id.UserID, subject)
			},
		},
		mcpTool{
			Name: "organize_notebook",
			Description: "Fix the notebook in one atomic call: move points between concepts and subjects or give them clearer labels. History, review schedule and saved questions follow; a point moved onto its twin (same concept and same label, case, punctuation or a \"(2)\" suffix aside) is merged and cannot be split again, so to merge a dupe give it its twin's concept and label. " +
				"Read get notebook first and show the student the plan before a large change. Use a few broad subjects and never combine two in one name. To move or rename a whole topic or subject, notes and journal entries included, use restructure. To add an answer to a point, also send a question op with its concept and label as the title.",
			Scope: ScopeSignals, Permission: practice.PermUse, TargetType: notebookTarget,
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{
				"merge_questions": map[string]any{
					"type": "array", "maxItems": 200, "description": "Duplicate questions to merge: keep this question, fold the others into it (attempts, notes, schedule) and delete them. Use the groups from get_notebook.",
					"items": map[string]any{"type": "object", "properties": map[string]any{
						"keep": strProp("Question id to keep."),
						"drop": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Question ids to fold into keep."},
					}, "required": []string{"keep", "drop"}},
				},
				"confirm_merge_questions": map[string]any{
					"type": "boolean", "description": "Required true to run merge_questions, because it deletes questions. Set it only after the student approved the exact groups.",
				},
				"restructure": map[string]any{
					"type": "array", "maxItems": 50, "description": "Whole-topic changes, points and notes together, run in order: {op: rename_subject, subject, to_subject}, {op: rename_topic, topic, to_topic} (merges into an existing topic), {op: move_topic, topic, to_subject}.",
					"items": map[string]any{"type": "object", "properties": map[string]any{
						"op":         map[string]any{"type": "string", "enum": []string{knowledge.OpRenameSubject, knowledge.OpRenameTopic, knowledge.OpMoveTopic}},
						"subject":    strProp("Subject to rename."),
						"topic":      strProp("Topic (concept) to rename or move."),
						"to_subject": strProp("New subject."),
						"to_topic":   strProp("New topic name."),
					}, "required": []string{"op"}},
				},
				"moves": map[string]any{
					"type": "array", "maxItems": knowledge.MaxMoves, "description": "Only the points that change.",
					"items": map[string]any{"type": "object", "properties": map[string]any{
						"r":       map[string]any{"type": "integer", "description": "The point's r from get notebook."},
						"subject": strProp("New subject; applies to the whole concept."),
						"concept": strProp("New concept."),
						"label":   strProp("New label."),
					}, "required": []string{"r"}},
				},
			}},
			Call: func(ctx context.Context, rt *Router, id mcpIdentity, args map[string]any) (any, error) {
				var plan struct {
					Moves          []knowledge.Move        `json:"moves"`
					MergeQuestions []qbank.QuestionMerge   `json:"merge_questions"`
					Confirm        bool                    `json:"confirm_merge_questions"`
					Restructure    []knowledge.Restructure `json:"restructure"`
				}
				raw, err := json.Marshal(args)
				if err != nil {
					return nil, fmt.Errorf("plan: %w", err)
				}
				if err := json.Unmarshal(raw, &plan); err != nil {
					return nil, fmt.Errorf("moves must be {r, subject, concept, label} and merge_questions {keep, drop}: %w", err)
				}
				out := map[string]any{}
				if len(plan.MergeQuestions) > 0 && !plan.Confirm {
					return nil, fmt.Errorf("merge_questions deletes questions: show the student the groups, then resend with confirm_merge_questions=true")
				}
				if len(plan.MergeQuestions) > 0 {
					merged, err := rt.qbankSvc.MergeQuestions(ctx, id.UserID, plan.MergeQuestions)
					if err != nil {
						return nil, err
					}
					out["questions"] = merged
				}
				if len(plan.Restructure) > 50 {
					return nil, fmt.Errorf("restructure takes at most 50 changes")
				}
				// ponytail: each change is its own transaction with its own undo step; one shared tx if partial runs bite.
				for i, rq := range plan.Restructure {
					if rq.Op == knowledge.OpDeleteTopic {
						return nil, fmt.Errorf("restructure %d: delete_topic is not allowed here", i)
					}
					res, err := knowledge.NewService(rt.pool).Restructure(ctx, id.UserID, rq)
					if err != nil {
						return nil, fmt.Errorf("restructure %d: %w", i, err)
					}
					out["restructured"] = append(asSlice(out["restructured"]), res)
				}
				if len(plan.Moves) > 0 {
					moved, err := knowledge.NewService(rt.pool).Organize(ctx, id.UserID, plan.Moves)
					if err != nil {
						return nil, err
					}
					out["points"] = moved
				}
				if len(out) == 0 {
					return nil, fmt.Errorf("send moves, merge_questions or restructure")
				}
				return out, nil
			},
		},
	)
}

func asSlice(v any) []knowledge.Restructured {
	s, _ := v.([]knowledge.Restructured)
	return s
}
