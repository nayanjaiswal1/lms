package mcpconnect

import (
	"fmt"
	"slices"
	"strings"
)

const actionArg = "action"

type toolAction struct{ Key, Op string }

type toolSpec struct {
	Name string

	Description string
	ReadOnly    bool
	Bulk        bool

	Actions []toolAction
}

var toolSpecs = []toolSpec{
	{Name: "get_learning_context", ReadOnly: true},
	{Name: "get", ReadOnly: true, Description: "Read anything get_learning_context did not already give you. Arguments sit next to action; action help (tool, op) returns any action's full arguments.", Actions: []toolAction{
		{"help", "describe_action"},
		{"questions_overview", "get_questions_overview"}, {"questions", "list_questions"}, {"question", "get_question"}, {"jd", "get_jd_analysis"}, {"notebook", "get_notebook"},
		{"revisions_due", "get_due_revisions"}, {"mistakes", "get_mistake_history"},
		{"courses", "list_my_courses"}, {"lesson", "get_lesson"}, {"lesson_note", "get_my_lesson_note"}, {"next_topic", "get_next_topic"},
		{"paths", "list_paths"}, {"path_preview", "get_path_preview"}, {"path_items", "get_path_items"}, {"today", "get_today_plan"},
		{"buddies", "get_buddy_progress"}, {"path_settings", "get_path_settings"},
		{"calendar", "list_calendar_events"}, {"timeline", "get_timeline"}, {"journal", "list_journal_entries"}, {"habits", "list_habits"},
		{"prep_plan", "get_interview_prep_plan"}, {"prep_round", "get_interview_prep_round"},
		{"wiki_spaces", "get_wiki_space"}, {"wiki_search", "search_wiki"}, {"wiki_page", "get_wiki_page"}, {"wiki_graph", "get_wiki_knowledge_graph"},
	}},
	{Name: "apply", Bulk: true, Description: "Save the whole session in ONE call at the end: every write as ops [{op, args}], run in order. args are that op's own arguments; get action help (tool apply, op) shows them.", Actions: []toolAction{
		{"attempt", "record_question_attempt"}, {"question", "save_question"}, {"analyze_jd", "analyze_jd"}, {"organize", "organize_notebook"},
		{"knowledge", "record_knowledge"}, {"learner", "save_learner_notes"}, {"mistake", "log_mistake"}, {"link_concept", "link_concept"},
		{"revision_result", "mark_revision_result"}, {"problem_progress", "update_problem_progress"},
		{"lesson_note", "save_my_lesson_note"}, {"understanding", "log_understanding"},
		{"path_create", "create_path"}, {"path_update", "update_path"}, {"path_combine", "combine_paths"},
		{"path_subscribe", "set_path_subscription"}, {"path_settings", "update_path_settings"},
		{"path_items_add", "add_path_items"}, {"path_items_update", "update_path_items"},
		{"calendar_event", "save_calendar_event"}, {"journal", "save_journal_entry"}, {"study_day", "log_study_day"},
		{"habit", "save_habit"}, {"habit_check", "set_habit_completion"},
		{"prep_answer", "submit_interview_prep_round_answer"}, {"prep_code", "submit_interview_prep_coding_item"},
	}},
	{Name: "delete", Description: "Permanently delete the student's data. Ask the user first, then call with confirm=true; one confirmation covers a whole batch. Each deletion can be undone from the AI connector activity log.", Actions: []toolAction{
		{"calendar_event", "delete_calendar_event"}, {"journal_entry", "delete_journal_entry"}, {"habit", "delete_habit"},
		{"habit_check", "clear_habit_completion"}, {"path", "delete_path"}, {"path_items", "delete_path_items"},
	}},
}

func readOnlyOp(op string) bool {
	for _, s := range toolSpecs {
		if !s.ReadOnly {
			continue
		}
		if s.Actions == nil && s.Name == op {
			return true
		}
		for _, a := range s.Actions {
			if a.Op == op {
				return true
			}
		}
	}
	return false
}

func findSpec(name string) (toolSpec, bool) {
	for _, s := range toolSpecs {
		if s.Name == name {
			return s, true
		}
	}
	return toolSpec{}, false
}

func (s toolSpec) actions() []toolAction {
	if s.Actions == nil {
		return []toolAction{{Op: s.Name}}
	}
	return s.Actions
}

func specOp(group, key string) (mcpTool, bool) {
	s, ok := findSpec(group)
	if !ok {
		return mcpTool{}, false
	}
	for _, a := range s.Actions {
		if a.Key == key {
			return findTool(a.Op)
		}
	}
	return mcpTool{}, false
}

func (s toolSpec) actionKeys() []string {
	keys := make([]string, len(s.Actions))
	for i, a := range s.Actions {
		keys[i] = a.Key
	}
	return keys
}

func resolveOp(name string, args map[string]any) (mcpTool, error) {
	s, published := findSpec(name)
	if published && s.Bulk {
		return mcpTool{Name: s.Name}, nil
	}
	if published && s.Actions != nil {
		key, _ := args[actionArg].(string)
		for _, a := range s.Actions {
			if a.Key == key {
				delete(args, actionArg)
				op, _ := findTool(a.Op)
				if unknown := unknownArgs(op, args); len(unknown) > 0 {
					return mcpTool{}, fmt.Errorf("%s %s does not take %s; call %s with action help to see its arguments", name, key, strings.Join(unknown, ", "), name)
				}
				return op, nil
			}
		}
		return mcpTool{}, fmt.Errorf("%s needs %q, one of: %s", name, actionArg, strings.Join(s.actionKeys(), ", "))
	}
	op, ok := findTool(name)
	if !published || !ok {
		return mcpTool{}, fmt.Errorf("unknown tool %q", name)
	}
	return op, nil
}

func unknownArgs(op mcpTool, args map[string]any) []string {
	props, ok := advertisedSchema(op)["properties"].(map[string]any)
	if !ok {
		return nil
	}
	var out []string
	for k := range args {
		if _, known := props[k]; !known {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

func (s toolSpec) definition(allowed []toolAction) map[string]any {
	first, _ := findTool(allowed[0].Op)
	annotations := map[string]any{"readOnlyHint": true}
	if !s.ReadOnly {
		annotations = map[string]any{"readOnlyHint": false, "destructiveHint": first.Destructive}
	}
	def := map[string]any{"name": s.Name, "description": first.Description, "inputSchema": advertisedSchema(first), "annotations": annotations}
	if s.Actions == nil {
		return def
	}
	var desc strings.Builder
	desc.WriteString(s.Description)
	keys := make([]string, len(allowed))
	for i, a := range allowed {
		op, _ := findTool(a.Op)
		keys[i] = a.Key
		desc.WriteString("\n- " + a.Key + signature(op) + ": " + firstSentence(op.Description))
	}
	def["description"] = desc.String()
	if s.Bulk {
		def["inputSchema"] = map[string]any{
			"type": "object",
			"properties": map[string]any{"ops": map[string]any{
				"type": "array", "minItems": 1, "maxItems": maxApplyOps,
				"items": map[string]any{
					"type":       "object",
					"properties": map[string]any{"op": map[string]any{"type": "string", "enum": keys}, "args": map[string]any{"type": "object"}},
					"required":   []string{"op", "args"},
				},
			}},
			"required": []string{"ops"},
		}
		return def
	}
	props := map[string]any{actionArg: map[string]any{"type": "string", "enum": keys}}
	if !s.ReadOnly {
		props[confirmArg] = map[string]any{"type": "boolean", "description": "Must be true. Set it only after the user has confirmed."}
	}
	def["inputSchema"] = map[string]any{"type": "object", "properties": props, "required": []string{actionArg}, "additionalProperties": true}
	return def
}

func signature(op mcpTool) string {
	schema := advertisedSchema(op)
	props, _ := schema["properties"].(map[string]any)
	req, _ := schema["required"].([]string)
	var opt []string
	for k := range props {
		if !slices.Contains(req, k) && k != confirmArg {
			opt = append(opt, k+"?")
		}
	}
	slices.Sort(opt)
	all := append(slices.Clone(req), opt...)
	if len(all) == 0 {
		return ""
	}
	return "(" + strings.Join(all, ", ") + ")"
}

func firstSentence(text string) string {
	if i := strings.Index(text, ". "); i >= 0 {
		return text[:i+1]
	}
	return text
}
