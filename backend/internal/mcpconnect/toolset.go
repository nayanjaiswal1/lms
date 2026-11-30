package mcpconnect

import (
	"fmt"
	"slices"
	"strings"
)

// The tools a client sees are fewer than the operations behind them: related operations share one tool
// and the caller picks one with the action argument. Each operation in tools keeps its own name (what the
// action log records and a revert looks up, and what a client holding an older tool list may still call),
// scope, permission, feature flag and confirm gate, so grouping changes no authorization. A group never
// mixes read-only, writing and deleting operations, so its annotations and a client's approval prompt stay
// honest.

const actionArg = "action"

// toolAction is one action of a grouped tool: Key is the action argument's value, Op the operation's name.
type toolAction struct{ Key, Op string }

// toolSpec is one tool of tools/list.
type toolSpec struct {
	Name string
	// Description introduces a group; a single-operation tool uses its operation's description.
	Description string
	ReadOnly    bool
	// Actions is nil for a single-operation tool, which is the operation named Name.
	Actions []toolAction
}

var toolSpecs = []toolSpec{
	{Name: "get_learning_context", ReadOnly: true},
	{Name: "get_courses", ReadOnly: true, Description: "Read the student's courses and lessons.", Actions: []toolAction{
		{"list", "list_my_courses"}, {"lesson", "get_lesson"}, {"note", "get_my_lesson_note"}, {"next", "get_next_topic"},
	}},
	{Name: "get_paths", ReadOnly: true, Description: "Read the student's problem and learning paths.", Actions: []toolAction{
		{"list", "list_paths"}, {"preview", "get_path_preview"}, {"items", "get_path_items"}, {"today", "get_today_plan"},
		{"buddies", "get_buddy_progress"}, {"settings", "get_path_settings"},
	}},
	{Name: "get_due_revisions", ReadOnly: true},
	{Name: "get_mistake_history", ReadOnly: true},
	{Name: "get_calendar", ReadOnly: true, Description: "Read the student's calendar.", Actions: []toolAction{
		{"events", "list_calendar_events"}, {"timeline", "get_timeline"},
	}},
	{Name: "list_journal_entries", ReadOnly: true},
	{Name: "list_habits", ReadOnly: true},
	{Name: "get_interview_prep", ReadOnly: true, Description: "Read the student's interview-prep plans.", Actions: []toolAction{
		{"plan", "get_interview_prep_plan"}, {"round", "get_interview_prep_round"},
	}},
	{Name: "get_system_design", ReadOnly: true, Description: "Read the student's work on a system-design question (a course module of type system_design).", Actions: []toolAction{
		{"attempt", "get_system_design_attempt"}, {"chat", "list_system_design_chat"},
	}},
	{Name: "get_wiki", ReadOnly: true, Description: "Read the org wiki.", Actions: []toolAction{
		{"spaces", "get_wiki_space"}, {"search", "search_wiki"}, {"page", "get_wiki_page"}, {"graph", "get_wiki_knowledge_graph"},
	}},

	{Name: "record_knowledge"},
	{Name: "log_mistake"},
	{Name: "apply"},
	{Name: "link_concept"},
	{Name: "mark_revision_result"},
	{Name: "update_problem_progress"},
	{Name: "save_lesson", Description: "Write back to a lesson module.", Actions: []toolAction{
		{"note", "save_my_lesson_note"}, {"understanding", "log_understanding"},
	}},
	{Name: "save_path", Description: "Create or change the student's paths.", Actions: []toolAction{
		{"create", "create_path"}, {"update", "update_path"}, {"combine", "combine_paths"},
		{"subscribe", "set_path_subscription"}, {"settings", "update_path_settings"},
	}},
	{Name: "save_path_items", Description: "Add or edit items of a path the student owns, in bulk (all or none).", Actions: []toolAction{
		{"add", "add_path_items"}, {"update", "update_path_items"},
	}},
	{Name: "save_calendar_event"},
	{Name: "save_journal", Description: "Write the student's learning journal.", Actions: []toolAction{
		{"entry", "save_journal_entry"}, {"study_day", "log_study_day"},
	}},
	{Name: "track_habits", Description: "Create or change the student's habits, or check one off.", Actions: []toolAction{
		{"habit", "save_habit"}, {"check", "set_habit_completion"},
	}},
	{Name: "run_interview_prep", Description: "Start or take the student's interview-prep plans; plans and answers are AI-graded like in the app.", Actions: []toolAction{
		{"create", "create_interview_prep_plan"}, {"answer", "submit_interview_prep_round_answer"}, {"code", "submit_interview_prep_coding_item"},
	}},
	{Name: "run_system_design", Description: "Work on a system-design question with the student.", Actions: []toolAction{
		{"create", "create_system_design_attempt"}, {"scene", "save_system_design_scene"},
		{"feedback", "generate_system_design_feedback"}, {"chat", "send_system_design_chat_message"},
	}},
	{Name: "save_wiki", Description: "Write the org wiki (needs manager rights on the space; instructors and mentors edit only their own pages).", Actions: []toolAction{
		{"page", "save_wiki_page"}, {"move", "move_wiki_page"},
	}},

	{Name: "delete", Description: "Permanently delete the student's data. Ask the user first, then call with confirm=true; one confirmation covers a whole batch. Each deletion can be undone from the AI connector activity log.", Actions: []toolAction{
		{"calendar_event", "delete_calendar_event"}, {"journal_entry", "delete_journal_entry"}, {"habit", "delete_habit"},
		{"habit_check", "clear_habit_completion"}, {"path", "delete_path"}, {"path_items", "delete_path_items"},
	}},
}

func findSpec(name string) (toolSpec, bool) {
	for _, s := range toolSpecs {
		if s.Name == name {
			return s, true
		}
	}
	return toolSpec{}, false
}

// actions lists s's operations; a single-operation tool has one action with an empty Key.
func (s toolSpec) actions() []toolAction {
	if s.Actions == nil {
		return []toolAction{{Op: s.Name}}
	}
	return s.Actions
}

func (s toolSpec) actionKeys() []string {
	keys := make([]string, len(s.Actions))
	for i, a := range s.Actions {
		keys[i] = a.Key
	}
	return keys
}

// resolveOp maps a tools/call name and its arguments to the operation to run: a group's action, a
// single-operation tool, or an operation's own name (what tool lists before grouping offered). It removes
// the action argument, so the operation sees the arguments it always took.
func resolveOp(name string, args map[string]any) (mcpTool, error) {
	if s, ok := findSpec(name); ok && s.Actions != nil {
		key, _ := args[actionArg].(string)
		for _, a := range s.Actions {
			if a.Key == key {
				delete(args, actionArg)
				op, _ := findTool(a.Op)
				return op, nil
			}
		}
		return mcpTool{}, fmt.Errorf("%s needs %q, one of: %s", name, actionArg, strings.Join(s.actionKeys(), ", "))
	}
	op, ok := findTool(name)
	if !ok {
		return mcpTool{}, fmt.Errorf("unknown tool %q", name)
	}
	return op, nil
}

// argNote is one action description of an argument its group publishes once.
type argNote struct{ action, text string }

// definition is s's tools/list entry, offering only the allowed actions (those the caller may run).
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
	desc.WriteString(s.Description + " Set action to one of:")
	props := map[string]any{}
	notes := map[string][]argNote{}
	keys := make([]string, len(allowed))
	for i, a := range allowed {
		op, _ := findTool(a.Op)
		keys[i] = a.Key
		desc.WriteString("\n- " + a.Key)
		if req, _ := op.InputSchema["required"].([]string); len(req) > 0 {
			desc.WriteString(" (" + strings.Join(req, ", ") + ")")
		}
		desc.WriteString(": " + op.Description)
		opProps, _ := advertisedSchema(op)["properties"].(map[string]any)
		for k, v := range opProps {
			if _, taken := props[k]; !taken {
				props[k] = v
			}
			text, _ := v.(map[string]any)["description"].(string)
			notes[k] = append(notes[k], argNote{a.Key, text})
		}
	}
	for k, n := range notes {
		if !slices.ContainsFunc(n, func(x argNote) bool { return x.text != n[0].text }) {
			continue
		}
		var parts []string
		for _, x := range n {
			if x.text != "" {
				parts = append(parts, x.action+": "+x.text)
			}
		}
		props[k].(map[string]any)["description"] = strings.Join(parts, " | ")
	}
	props[actionArg] = map[string]any{"type": "string", "enum": keys}
	def["description"] = desc.String()
	def["inputSchema"] = map[string]any{"type": "object", "properties": props, "required": []string{actionArg}}
	return def
}
