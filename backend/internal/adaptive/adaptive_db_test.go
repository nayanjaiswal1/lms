package adaptive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestTargetDifficulty(t *testing.T) {
	for _, c := range []struct {
		rates map[string]rate
		want  string
	}{
		{map[string]rate{}, easy},
		{map[string]rate{easy: {4, 5}}, medium},
		{map[string]rate{easy: {1, 5}}, easy},
		{map[string]rate{easy: {5, 5}, medium: {1, 5}}, easy},
		{map[string]rate{easy: {5, 5}, medium: {4, 5}, hard: {1, 2}}, hard},
	} {
		if got := targetDifficulty(c.rates); got != c.want {
			t.Errorf("%v = %s, want %s", c.rates, got, c.want)
		}
	}
}

func TestPlacementAndRecommendations(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	id := func(sql string, args ...any) string {
		t.Helper()
		var v string
		if err := pool.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
			t.Fatalf("seed %q: %v", sql, err)
		}
		return v
	}
	org := id(`INSERT INTO organizations (slug, name) VALUES ('adaptive', 'A') RETURNING id`)
	user := id(`INSERT INTO users (email, name) VALUES ('adaptive@` + testdomain.Domain + `', 'U') RETURNING id`)
	id(`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'learner') RETURNING user_id`, org, user)
	path := id(`INSERT INTO paths (name, slug, created_by, org_id) VALUES ('P', 'adaptive-p', $1, $2) RETURNING id`, user, org)
	id(`INSERT INTO user_paths (user_id, path_id, role) VALUES ($1, $2, 'owner') RETURNING user_id`, user, path)
	for i, topic := range []string{"graphs", "arrays"} {
		id(`INSERT INTO path_items (path_id, title, topic_key, order_index) VALUES ($1, $2, $2, $3) RETURNING id`, path, topic, i)
	}
	question := func(tag string, n int) string {
		q := id(`INSERT INTO questions (org_id, type, title, tags, created_by) VALUES ($1, 'mcq', $2, ARRAY[$3], $4) RETURNING id`, org, fmt.Sprintf("%s %d", tag, n), tag, user)
		content, _ := json.Marshal(map[string]any{"prompt": "?", "options": []map[string]any{{"id": "a", "text": "A", "is_correct": true}, {"id": "b", "text": "B"}}})
		id(`INSERT INTO question_versions (question_id, version, content, created_by) VALUES ($1, 1, $2, $3) RETURNING id`, q, content, user)
		return q
	}
	answers := map[string][]string{}
	for i := range 3 {
		answers[question("Arrays", i)] = []string{"a"}
		answers[question("graphs", i)] = []string{"b"}
	}

	svc := NewService(pool, courses.NewService(courses.NewRepo(pool), nil, nil, nil, nil, nil))
	qs, err := svc.Start(ctx, org, user, path)
	if err != nil || len(qs) != 6 {
		t.Fatalf("start = %d questions, %v", len(qs), err)
	}
	st, err := svc.Submit(ctx, org, user, path, answers)
	if err != nil {
		t.Fatal(err)
	}
	if st.Level == nil || *st.Level != "intermediate" || len(st.Skippable) != 1 || st.Skippable[0].TopicTag != "arrays" {
		t.Fatalf("status = %+v", st)
	}
	order := func() string {
		return id(`SELECT string_agg(topic_key, ',' ORDER BY order_index) FROM path_items WHERE path_id = $1`, path)
	}
	if got := order(); got != "review-graphs,graphs,arrays" {
		t.Fatalf("items = %s", got)
	}
	var wait CooldownError
	if _, err := svc.Start(ctx, org, user, path); !errors.As(err, &wait) {
		t.Fatalf("retake during the cooldown: %v", err)
	}
	if _, err := svc.Skip(ctx, org, user, path, []string{"graphs"}); !errors.Is(err, ErrBadTopics) {
		t.Fatalf("skipped a weak topic: %v", err)
	}
	if st, err = svc.Skip(ctx, org, user, path, []string{"arrays"}); err != nil || len(st.Skippable) != 0 {
		t.Fatalf("skip = %+v, %v", st, err)
	}
	svc.now = func() time.Time { return time.Now().AddDate(0, 0, 8) }
	if _, err := svc.Start(ctx, org, user, path); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, org, user, path, answers); err != nil {
		t.Fatal(err)
	}
	if got := order(); got != "review-graphs,graphs,arrays" {
		t.Fatalf("a second attempt changed the items: %s", got)
	}
	svc.now = time.Now

	course := id(`INSERT INTO courses (org_id, creator_id, title, slug, status) VALUES ($1, $2, 'Start here', 'start-here', 'published') RETURNING id`, org, user)
	items, err := svc.Today(ctx, org, user)
	if err != nil || len(items) != 1 || items[0].Kind != KindCourse || items[0].ID != course {
		t.Fatalf("a learner without history got %+v, %v", items, err)
	}
	if err := errors.Join(
		func() error {
			_, err := pool.Exec(ctx, `UPDATE user_topics SET status = 'gap' WHERE user_id = $1 AND topic_key = 'arrays'`, user)
			return err
		}(),
		func() error { _, err := svc.Refresh(ctx, org, user); return err }(),
	); err != nil {
		t.Fatal(err)
	}
	if items, err = svc.Today(ctx, org, user); err != nil || items[0].Kind != KindReview || items[0].Done {
		t.Fatalf("a weak topic is not recommended: %+v, %v", items, err)
	}

	section := id(`INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'Intro', 0) RETURNING id`, course)
	first := id(`INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'First', 'notes', 0) RETURNING id`, course, section)
	second := id(`INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'Second', 'notes', 1) RETURNING id`, course, section)
	id(`INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2) RETURNING id`, user, course)
	lesson := func(items []Item) string {
		for _, it := range items {
			if it.Kind == KindLesson {
				return it.ID
			}
		}
		return ""
	}
	if items, err = svc.Refresh(ctx, org, user); err != nil || lesson(items) != first {
		t.Fatalf("next lesson = %+v, %v", items, err)
	}
	id(`INSERT INTO module_progress (user_id, course_id, module_id, status) VALUES ($1, $2, $3, 'completed') RETURNING module_id`, user, course, first)
	if items, err = svc.Today(ctx, org, user); err != nil || lesson(items) != second {
		t.Fatalf("a finished lesson is still the pick: %+v, %v", items, err)
	}
}
