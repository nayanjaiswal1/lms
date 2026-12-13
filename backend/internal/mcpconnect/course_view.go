package mcpconnect

import (
	"time"

	"github.com/mindforge/backend/internal/courses"
)

type myCourse struct {
	CourseID        string                     `json:"course_id"`
	Title           string                     `json:"title"`
	Slug            string                     `json:"slug"`
	Description     *string                    `json:"description,omitempty"`
	Difficulty      string                     `json:"difficulty"`
	Tags            []string                   `json:"tags"`
	EstimatedHours  *float64                   `json:"estimated_hours,omitempty"`
	DurationDays    *int                       `json:"duration_days,omitempty"`
	StartsAt        *time.Time                 `json:"starts_at,omitempty"`
	EndsAt          *time.Time                 `json:"ends_at,omitempty"`
	EnrollmentCount int                        `json:"enrollment_count"`
	EnrolledAt      time.Time                  `json:"enrolled_at"`
	CompletedAt     *time.Time                 `json:"completed_at,omitempty"`
	Progress        courses.EnrollmentProgress `json:"progress"`
	Instructor      courseInstructor           `json:"instructor"`
}

type courseInstructor struct {
	Name        string  `json:"name"`
	Headline    *string `json:"headline,omitempty"`
	Bio         *string `json:"bio,omitempty"`
	ProfileSlug *string `json:"profile_slug,omitempty"`
	CourseCount int     `json:"course_count,omitempty"`
}

func myCourses(enrollments []courses.Enrollment) []myCourse {
	out := make([]myCourse, 0, len(enrollments))
	for _, e := range enrollments {
		c := e.Course
		tags := c.Tags
		if tags == nil {
			tags = []string{}
		}
		in := courseInstructor{Name: c.InstructorName}
		if p := c.Instructor; p != nil {
			in.Headline, in.Bio, in.ProfileSlug, in.CourseCount = nonEmpty(p.Headline), nonEmpty(p.Bio), nonEmpty(p.ProfileSlug), p.CourseCount
		}
		out = append(out, myCourse{
			CourseID: c.ID, Title: c.Title, Slug: c.Slug, Description: nonEmpty(c.Description), Difficulty: c.Difficulty, Tags: tags,
			EstimatedHours: c.EstimatedHours, DurationDays: c.DurationDays, StartsAt: c.StartsAt, EndsAt: c.EndsAt,
			EnrollmentCount: c.EnrollmentCount, EnrolledAt: e.EnrolledAt, CompletedAt: e.CompletedAt, Progress: e.Progress, Instructor: in,
		})
	}
	return out
}

func nonEmpty(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}
