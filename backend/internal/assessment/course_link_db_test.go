package assessment

import (
	"context"
	"testing"
)

func TestGetAssessmentLinksCourseThroughParent(t *testing.T) {
	f := newMentorFixture(t)
	ctx := context.Background()
	var courseID, sectionID, moduleID, byCourse, byModule, standalone string
	if err := f.pool.QueryRow(ctx,
		`INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Docker', 'docker') RETURNING id`,
		f.orgID, f.instructor).Scan(&courseID); err != nil {
		t.Fatalf("seed course: %v", err)
	}
	if err := f.pool.QueryRow(ctx,
		`INSERT INTO course_sections (course_id, title) VALUES ($1, 'Basics') RETURNING id`, courseID).Scan(&sectionID); err != nil {
		t.Fatalf("seed section: %v", err)
	}
	if err := f.pool.QueryRow(ctx,
		`INSERT INTO course_modules (course_id, section_id, title, type) VALUES ($1, $2, 'Intro', 'notes') RETURNING id`,
		courseID, sectionID).Scan(&moduleID); err != nil {
		t.Fatalf("seed module: %v", err)
	}
	for _, a := range []struct {
		dst        *string
		slug       string
		parentType string
		parentID   *string
	}{{&byCourse, "by-course", "course", &courseID}, {&byModule, "by-module", "module", &moduleID}, {&standalone, "alone", "standalone", nil}} {
		if err := f.pool.QueryRow(ctx,
			`INSERT INTO assessments (org_id, title, slug, created_by, parent_type, parent_id) VALUES ($1, $2, $2, $3, $4, $5) RETURNING id`,
			f.orgID, a.slug, f.instructor, a.parentType, a.parentID).Scan(a.dst); err != nil {
			t.Fatalf("seed assessment %s: %v", a.slug, err)
		}
	}

	repo := NewRepo(f.pool)
	for _, id := range []string{byCourse, byModule} {
		a, err := repo.GetAssessment(ctx, f.orgID, id)
		if err != nil {
			t.Fatalf("get assessment: %v", err)
		}
		if a.CourseSlug == nil || *a.CourseSlug != "docker" {
			t.Errorf("assessment %s: course slug = %v, want docker", id, a.CourseSlug)
		}
	}
	a, err := repo.GetAssessment(ctx, f.orgID, standalone)
	if err != nil {
		t.Fatalf("get standalone: %v", err)
	}
	if a.CourseSlug != nil {
		t.Errorf("standalone assessment linked to %q", *a.CourseSlug)
	}
}
