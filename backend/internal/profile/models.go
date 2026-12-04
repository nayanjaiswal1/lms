package profile

import (
	"errors"
	"github.com/mindforge/backend/internal/knowledge"
	"time"
)

const (
	ExperienceBeginner     = "beginner"
	ExperienceIntermediate = "intermediate"
	ExperienceAdvanced     = "advanced"

	SkillBeginner     = "beginner"
	SkillIntermediate = "intermediate"
	SkillAdvanced     = "advanced"

	StyleVideo   = "video"
	StyleReading = "reading"
	StyleHandsOn = "hands_on"
	StyleMixed   = "mixed"
)

var ValidDefaultLandingPages = []string{"/dashboard", "/learn", "/calendar", "/mistakes", "/last-visited"}

var QuestionDifficultyLevels = []string{"beginner", "intermediate", "advanced", "expert"}

var (
	ValidExperienceLevels = []string{ExperienceBeginner, ExperienceIntermediate, ExperienceAdvanced}
	ValidSkillLevels      = []string{SkillBeginner, SkillIntermediate, SkillAdvanced}
	ValidLearningStyles   = []string{StyleVideo, StyleReading, StyleHandsOn, StyleMixed}
	ValidLearningGoals    = []string{
		"get_first_job", "switch_company", "become_senior",
		"learn_technology", "crack_interviews", "upskill_team",
	}
	ValidLearningDomains = []string{
		"backend", "frontend", "devops", "cloud", "ai_ml",
		"data_engineering", "mobile", "cybersecurity", "system_design",
	}
)

var (
	ErrNotFound    = errors.New("profile: not found")
	ErrConflict    = errors.New("profile: display name or slug already taken")
	ErrForbidden   = errors.New("profile: access denied")
	ErrFieldLocked = errors.New("profile: field is locked by your group administrator")
)

type Profile struct {
	UserID    string  `json:"user_id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
	Email     string  `json:"email"`

	DisplayName      *string `json:"display_name"`
	Bio              *string `json:"bio"`
	ProfileSlug      *string `json:"profile_slug"`
	PublicEnabled    bool    `json:"public_enabled"`
	ShowSkills       bool    `json:"show_skills"`
	ShowAchievements bool    `json:"show_achievements"`
	ShowCertificates bool    `json:"show_certificates"`
	ShowActivity     bool    `json:"show_activity"`

	ExperienceLevel        *string  `json:"experience_level"`
	LearningGoal           *string  `json:"learning_goal"`
	TopicsInterest         []string `json:"topics_interest"`
	WeeklyTimeCommitment   *string  `json:"weekly_time_commitment"`
	PreferredLearningStyle *string  `json:"preferred_learning_style"`

	CurrentRole       *string `json:"current_role"`
	YearsOfExperience *int16  `json:"years_of_experience"`

	Language           *string                `json:"language"`
	Timezone           *string                `json:"timezone"`
	WeeklyGoalHrs      *int16                 `json:"weekly_goal_hrs"`
	DefaultLandingPage *string                `json:"default_landing_page"`
	Notifications      map[string]interface{} `json:"notifications"`
	Learning           knowledge.Prefs        `json:"learning"`

	CompletionScore int `json:"completion_score"`

	Skills      []Skill      `json:"skills"`
	SocialLinks *SocialLinks `json:"social_links"`
	Stats       *Stats       `json:"stats"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Skill struct {
	ID         string    `json:"id"`
	SkillName  string    `json:"skill_name"`
	SkillLevel string    `json:"skill_level"`
	CreatedAt  time.Time `json:"created_at"`
}

type SocialLinks struct {
	LinkedIn  *string   `json:"linkedin"`
	GitHub    *string   `json:"github"`
	Portfolio *string   `json:"portfolio"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Stats struct {
	CoursesEnrolled    int `json:"courses_enrolled"`
	CoursesCompleted   int `json:"courses_completed"`
	TestsAttempted     int `json:"tests_attempted"`
	TestsPassed        int `json:"tests_passed"`
	ProblemsSolved     int `json:"problems_solved"`
	CertificatesEarned int `json:"certificates_earned"`
	CurrentStreakDays  int `json:"current_streak_days"`
	RoadmapsCompleted  int `json:"roadmaps_completed"`
}

type DifficultyCount struct {
	Difficulty string `json:"difficulty"`
	Solved     int    `json:"solved"`
	Total      int    `json:"total"`
}

type CalendarDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type RecentActivityItem struct {
	AttemptID       string    `json:"attempt_id"`
	AssessmentTitle string    `json:"assessment_title"`
	Status          string    `json:"status"`
	Passed          *bool     `json:"passed"`
	Percentage      *float64  `json:"percentage"`
	OccurredAt      time.Time `json:"occurred_at"`
}

type LanguageCount struct {
	Language string `json:"language"`
	Solved   int    `json:"solved"`
}

type ProfileOverview struct {
	Difficulty       []DifficultyCount    `json:"difficulty"`
	SolvedTotal      int                  `json:"solved_total"`
	Attempting       int                  `json:"attempting"`
	Calendar         []CalendarDay        `json:"calendar"`
	TotalSubmissions int                  `json:"total_submissions"`
	ActiveDays       int                  `json:"active_days"`
	MaxStreak        int                  `json:"max_streak"`
	RecentActivity   []RecentActivityItem `json:"recent_activity"`
	LanguageStats    []LanguageCount      `json:"language_stats"`
}

type PublicProfile struct {
	Name            string              `json:"name"`
	DisplayName     *string             `json:"display_name"`
	AvatarURL       *string             `json:"avatar_url"`
	Bio             *string             `json:"bio"`
	ExperienceLevel *string             `json:"experience_level"`
	CurrentRole     *string             `json:"current_role"`
	Skills          []Skill             `json:"skills,omitempty"`
	SocialLinks     *SocialLinks        `json:"social_links,omitempty"`
	Stats           *Stats              `json:"stats,omitempty"`
	Certificates    []PublicCertificate `json:"certificates,omitempty"`
}

type PublicCertificate struct {
	CourseTitle string    `json:"course_title"`
	IssuedAt    time.Time `json:"issued_at"`
	CertUUID    string    `json:"cert_uuid"`
}

type UpdateProfileInput struct {
	Name                   *string                `json:"name"`
	DisplayName            *string                `json:"display_name"`
	Bio                    *string                `json:"bio"`
	ExperienceLevel        *string                `json:"experience_level"`
	LearningGoal           *string                `json:"learning_goal"`
	TopicsInterest         *[]string              `json:"topics_interest"`
	WeeklyTimeCommitment   *string                `json:"weekly_time_commitment"`
	PreferredLearningStyle *string                `json:"preferred_learning_style"`
	CurrentRole            *string                `json:"current_role"`
	YearsOfExperience      *int16                 `json:"years_of_experience"`
	Language               *string                `json:"language"`
	Timezone               *string                `json:"timezone"`
	WeeklyGoalHrs          *int16                 `json:"weekly_goal_hrs"`
	DefaultLandingPage     *string                `json:"default_landing_page"`
	Notifications          map[string]interface{} `json:"notifications"`
	Learning               *knowledge.Prefs       `json:"learning"`
	PublicEnabled          *bool                  `json:"public_enabled"`
	ShowSkills             *bool                  `json:"show_skills"`
	ShowAchievements       *bool                  `json:"show_achievements"`
	ShowCertificates       *bool                  `json:"show_certificates"`
	ShowActivity           *bool                  `json:"show_activity"`
	LinkedIn               *string                `json:"linkedin"`
	GitHub                 *string                `json:"github"`
	Portfolio              *string                `json:"portfolio"`

	LastPage *string `json:"last_page"`
}

type AddSkillInput struct {
	SkillName  string `json:"skill_name"`
	SkillLevel string `json:"skill_level"`
}
