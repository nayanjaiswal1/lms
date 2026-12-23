package mcpconnect

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

var pinnedTools = []string{
	"get_learning_context",
	"get: help=describe_action questions_overview=get_questions_overview questions=list_questions question=get_question jd=get_jd_analysis notebook=get_notebook revisions_due=get_due_revisions mistakes=get_mistake_history courses=list_my_courses lesson=get_lesson lesson_note=get_my_lesson_note next_topic=get_next_topic paths=list_paths path_preview=get_path_preview path_items=get_path_items today=get_today_plan buddies=get_buddy_progress path_settings=get_path_settings calendar=list_calendar_events timeline=get_timeline journal=list_journal_entries habits=list_habits prep_plan=get_interview_prep_plan prep_round=get_interview_prep_round wiki_spaces=get_wiki_space wiki_search=search_wiki wiki_page=get_wiki_page wiki_graph=get_wiki_knowledge_graph",
	"apply: attempt=record_question_attempt question=save_question analyze_jd=analyze_jd organize=organize_notebook knowledge=record_knowledge learner=save_learner_notes mistake=log_mistake link_concept=link_concept revision_result=mark_revision_result problem_progress=update_problem_progress lesson_note=save_my_lesson_note understanding=log_understanding path_create=create_path path_update=update_path path_combine=combine_paths path_subscribe=set_path_subscription path_settings=update_path_settings path_items_add=add_path_items path_items_update=update_path_items calendar_event=save_calendar_event journal=save_journal_entry study_day=log_study_day habit=save_habit habit_check=set_habit_completion prep_answer=submit_interview_prep_round_answer prep_code=submit_interview_prep_coding_item",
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

func TestResolveOp(t *testing.T) {
	args := map[string]any{actionArg: "path_items", "slug": "x"}
	op, err := resolveOp("get", args)
	if err != nil || op.Name != "get_path_items" {
		t.Fatalf("get path_items = %s, %v", op.Name, err)
	}
	if _, kept := args[actionArg]; kept {
		t.Error("action must not reach the operation")
	}
	for _, bad := range []map[string]any{{}, {actionArg: "nope"}} {
		if _, err := resolveOp("get", bad); err == nil || !strings.Contains(err.Error(), "help, questions_overview") {
			t.Errorf("action %v: err = %v, want the valid actions listed", bad[actionArg], err)
		}
	}

	if _, err := resolveOp("get", map[string]any{actionArg: "revisions_due", "limit": 3, "page_size": 3}); err == nil || !strings.Contains(err.Error(), "page_size") || strings.Contains(err.Error(), "limit") {
		t.Errorf("unknown argument: err = %v, want it named", err)
	}
	if _, err := resolveOp("get", map[string]any{actionArg: "mistakes", "context_tag": "x"}); err != nil {
		t.Errorf("known argument: err = %v", err)
	}

	if _, err := resolveOp("delete_path_items", map[string]any{}); err == nil {
		t.Error("retired name delete_path_items must be unknown")
	}
	if _, err := resolveOp("no_such_tool", nil); err == nil {
		t.Error("unknown tool must error")
	}
}

func TestToolDefinitionAnnotations(t *testing.T) {
	cases := map[string]map[string]any{
		"get":    {"readOnlyHint": true},
		"apply":  {"readOnlyHint": false, "destructiveHint": false},
		"delete": {"readOnlyHint": false, "destructiveHint": true},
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

func TestToolListStaysSmall(t *testing.T) {
	defs := make([]map[string]any, 0, len(toolSpecs))
	for _, s := range toolSpecs {
		defs = append(defs, s.definition(s.actions()))
	}
	b, _ := json.Marshal(defs)
	if len(b) > 16000 {
		t.Errorf("tools/list is %d bytes; keep it under 16000", len(b))
	}
}

func TestReadOnlyOpSkipsAuditForReadsOnly(t *testing.T) {
	for _, op := range []string{"get_learning_context", "list_paths", "get_notebook"} {
		if !readOnlyOp(op) {
			t.Errorf("%s is a read and must not write an audit row", op)
		}
	}
	for _, op := range []string{"record_knowledge", "delete_path", "create_path"} {
		if readOnlyOp(op) {
			t.Errorf("%s is a write and must keep its audit row", op)
		}
	}
}
