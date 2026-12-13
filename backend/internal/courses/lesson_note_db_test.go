package courses

import (
	"context"
	"testing"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestUpsertLessonNoteReplacesPreviousNote(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	repo := NewRepo(pool)
	orgID, _, courseID := seedCourseFixture(t, ctx, pool)

	var sectionID, moduleID, studentID string
	if err := pool.QueryRow(ctx, `INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 0) RETURNING id`, courseID).Scan(&sectionID); err != nil {
		t.Fatalf("seed section: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO course_modules (course_id, section_id, title, type, position, content_body)
		 VALUES ($1, $2, 'Lesson', 'notes', 0, 'x') RETURNING id`, courseID, sectionID).Scan(&moduleID); err != nil {
		t.Fatalf("seed module: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('note-student@`+testdomain.Domain+`', 'S') RETURNING id`).Scan(&studentID); err != nil {
		t.Fatalf("seed student: %v", err)
	}

	for _, text := range []string{"first <b>note</b> हिंदी", "second note"} {
		if _, err := repo.UpsertLessonNote(ctx, LessonNote{OrgID: orgID, UserID: studentID, ModuleID: moduleID, Content: text}); err != nil {
			t.Fatalf("save %q: %v", text, err)
		}
	}
	got, err := repo.GetMyLessonNote(ctx, studentID, moduleID)
	if err != nil {
		t.Fatalf("get note: %v", err)
	}
	if got.Content != "second note" || got.Source != "manual" {
		t.Fatalf("note = %q (source %q), want the second note from a manual save", got.Content, got.Source)
	}

	if _, err := repo.UpsertReflection(ctx, LessonReflection{OrgID: orgID, UserID: studentID, ModuleID: moduleID, Response: "r", Source: "ai"}); err != nil {
		t.Fatalf("save reflection: %v", err)
	}
}
