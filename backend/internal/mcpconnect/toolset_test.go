package mcpconnect

import (
	"slices"
	"strings"
	"testing"
)

// The published tool surface, pinned: adding, renaming or regrouping a tool must be deliberate. Each entry
// is "tool" or "tool: action=operation ...".
var pinnedTools = []string{
	"get_learning_context",
	"get_courses: list=list_my_courses lesson=get_lesson note=get_my_lesson_note next=get_next_topic",
	"get_paths: list=list_paths preview=get_path_preview items=get_path_items today=get_today_plan buddies=get_buddy_progress settings=get_path_settings",
	"get_due_revisions",
	"get_mistake_history",
	"get_calendar: events=list_calendar_events timeline=get_timeline",
	"list_journal_entries",
	"list_habits",
	"get_interview_prep: plan=get_interview_prep_plan round=get_interview_prep_round",
	"get_system_design: attempt=get_system_design_attempt chat=list_system_design_chat",
	"get_wiki: spaces=get_wiki_space search=search_wiki page=get_wiki_page graph=get_wiki_knowledge_graph",
	"record_knowledge",
	"log_mistake",
	"apply",
	"link_concept",
	"mark_revision_result",
	"update_problem_progress",
	"save_lesson: note=save_my_lesson_note understanding=log_understanding",
	"save_path: create=create_path update=update_path combine=combine_paths subscribe=set_path_subscription settings=update_path_settings",
	"save_path_items: add=add_path_items update=update_path_items",
	"save_calendar_event",
	"save_journal: entry=save_journal_entry study_day=log_study_day",
	"track_habits: habit=save_habit check=set_habit_completion",
	"run_interview_prep: create=create_interview_prep_plan answer=submit_interview_prep_round_answer code=submit_interview_prep_coding_item",
	"run_system_design: create=create_system_design_attempt scene=save_system_design_scene feedback=generate_system_design_feedback chat=send_system_design_chat_message",
	"save_wiki: page=save_wiki_page move=move_wiki_page",
	"delete: calendar_event=delete_calendar_event journal_entry=delete_journal_entry habit=delete_habit habit_check=clear_habit_completion path=delete_path path_items=delete_path_items",
}

func TestToolSpecsPinned(t *testing.T) {
	got := make([]string, len(toolSpecs))
	for i, s := range toolSpecs {
		got[i] = s.Name
		if s.Actions != nil {
			parts := []string{s.Name + ":"}
			for _, a := range s.Actions {
				parts = append(parts, a.Key+"="+a.Op)
			}
			got[i] = strings.Join(parts, " ")
		}
	}
	if !slices.Equal(got, pinnedTools) {
		t.Errorf("tool surface changed:\n got  %q\n want %q", got, pinnedTools)
	}
}

// Every operation is published exactly once, a group's name never shadows an operation's, and a group
// never mixes destructive with other operations or holds a mutating one under a read-only tool.
func TestToolSpecsCoverEveryOperation(t *testing.T) {
	seen := map[string]string{}
	for _, s := range toolSpecs {
		if s.Actions != nil {
			if _, clash := findTool(s.Name); clash {
				t.Errorf("group %s shadows the operation of the same name", s.Name)
			}
			if s.Description == "" {
				t.Errorf("group %s has no description", s.Name)
			}
		}
		destructive := map[bool]bool{}
		keys := map[string]bool{}
		for _, a := range s.actions() {
			op, ok := findTool(a.Op)
			if !ok {
				t.Errorf("%s %s: no operation %s", s.Name, a.Key, a.Op)
				continue
			}
			if prev, dup := seen[a.Op]; dup {
				t.Errorf("%s is published by both %s and %s", a.Op, prev, s.Name)
			}
			seen[a.Op] = s.Name
			if keys[a.Key] {
				t.Errorf("%s repeats action %q", s.Name, a.Key)
			}
			keys[a.Key] = true
			destructive[op.Destructive] = true
			if s.ReadOnly && (op.Destructive || op.BeforeState != nil || op.Revert != nil) {
				t.Errorf("read-only %s holds mutating %s", s.Name, a.Op)
			}
		}
		if len(destructive) > 1 {
			t.Errorf("%s mixes destructive and non-destructive operations", s.Name)
		}
	}
	for _, op := range tools {
		if _, ok := seen[op.Name]; !ok {
			t.Errorf("operation %s is not published by any tool", op.Name)
		}
	}
}

// Actions of one group that share an argument name must agree on its type, since the group's schema
// carries the argument once.
func TestGroupArgumentsAgree(t *testing.T) {
	for _, s := range toolSpecs {
		types := map[string]any{}
		for _, a := range s.Actions {
			op, _ := findTool(a.Op)
			props, _ := advertisedSchema(op)["properties"].(map[string]any)
			for k, v := range props {
				typ := v.(map[string]any)["type"]
				if prev, ok := types[k]; ok && prev != typ {
					t.Errorf("%s: argument %s is %v in one action and %v in another", s.Name, k, prev, typ)
				}
				types[k] = typ
			}
		}
	}
}

func TestResolveOp(t *testing.T) {
	args := map[string]any{actionArg: "items", "slug": "x"}
	op, err := resolveOp("get_paths", args)
	if err != nil || op.Name != "get_path_items" {
		t.Fatalf("get_paths items = %s, %v", op.Name, err)
	}
	if _, kept := args[actionArg]; kept {
		t.Error("action must not reach the operation")
	}
	for _, bad := range []map[string]any{{}, {actionArg: "nope"}} {
		if _, err := resolveOp("get_paths", bad); err == nil || !strings.Contains(err.Error(), "list, preview") {
			t.Errorf("action %v: err = %v, want the valid actions listed", bad[actionArg], err)
		}
	}
	// Clients holding a tool list from before grouping still call operations by name.
	if op, err := resolveOp("delete_path_items", map[string]any{}); err != nil || !op.Destructive {
		t.Errorf("legacy delete_path_items = %+v, %v", op.Name, err)
	}
	if _, err := resolveOp("no_such_tool", nil); err == nil {
		t.Error("unknown tool must error")
	}
}

// tools/list annotations follow the group: reads are read-only, delete is destructive, other writes not.
func TestToolDefinitionAnnotations(t *testing.T) {
	cases := map[string]map[string]any{
		"get_paths":   {"readOnlyHint": true},
		"save_path":   {"readOnlyHint": false, "destructiveHint": false},
		"delete":      {"readOnlyHint": false, "destructiveHint": true},
		"log_mistake": {"readOnlyHint": false, "destructiveHint": false},
	}
	for name, want := range cases {
		s, _ := findSpec(name)
		got, _ := s.definition(s.actions())["annotations"].(map[string]any)
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s %s = %v, want %v", name, k, got[k], v)
			}
		}
	}
	del, _ := findSpec("delete")
	props, _ := del.definition(del.actions())["inputSchema"].(map[string]any)["properties"].(map[string]any)
	if _, ok := props[confirmArg]; !ok {
		t.Errorf("delete does not advertise %q", confirmArg)
	}
}

// A shared argument must not show one action the other action rules.
func TestGroupArgumentDescriptionsAreLabelled(t *testing.T) {
	s, _ := findSpec("save_wiki")
	props, _ := s.definition(s.actions())["inputSchema"].(map[string]any)["properties"].(map[string]any)
	got, _ := props["parent_id"].(map[string]any)["description"].(string)
	if !strings.Contains(got, "page: Create only") || !strings.Contains(got, "| move: ") {
		t.Errorf("parent_id description = %q", got)
	}
}
