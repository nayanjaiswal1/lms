package useroverview

import (
	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/courses"
)

const recentActivityLimit = 30

type Overview struct {
	Enrollments    []courses.Enrollment `json:"enrollments"`
	RecentActivity []activity.Entry     `json:"recent_activity"`
}
