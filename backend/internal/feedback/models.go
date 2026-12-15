package feedback

import "time"

type Kind string

const (
	KindRating     Kind = "rating"
	KindExperience Kind = "experience"
	KindHelpful    Kind = "helpful"
)

var validKinds = map[Kind]struct{}{
	KindRating:     {},
	KindExperience: {},
	KindHelpful:    {},
}

type Experience string

var validExperiences = map[Experience]struct{}{
	"smooth":    {},
	"issue":     {},
	"complaint": {},
}

func IsValidKind(k Kind) bool {
	_, ok := validKinds[k]
	return ok
}

type SubjectType string

const (
	SubjectTypeCourse        SubjectType = "course"
	SubjectTypeAssessment    SubjectType = "assessment"
	SubjectTypeLab           SubjectType = "lab"
	SubjectTypeMentor        SubjectType = "mentor"
	SubjectTypeMentorSession SubjectType = "mentor_session"
	SubjectTypeModule        SubjectType = "module"
)

var validSubjectTypes = map[SubjectType]struct{}{
	SubjectTypeCourse:        {},
	SubjectTypeAssessment:    {},
	SubjectTypeLab:           {},
	SubjectTypeMentor:        {},
	SubjectTypeMentorSession: {},
	SubjectTypeModule:        {},
}

func IsValidSubjectType(st SubjectType) bool {
	_, ok := validSubjectTypes[st]
	return ok
}

type Feedback struct {
	ID          string      `json:"id"`
	OrgID       *string     `json:"org_id"`
	SubjectType SubjectType `json:"subject_type"`
	SubjectID   string      `json:"subject_id"`
	UserID      string      `json:"user_id"`
	Kind        Kind        `json:"kind"`
	Rating      *int        `json:"rating"`
	Experience  *Experience `json:"experience"`
	Helpful     *bool       `json:"helpful"`
	Comment     *string     `json:"comment"`
	SkippedAt   *time.Time  `json:"skipped_at"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type SubmitRequest struct {
	SubjectType SubjectType `json:"subject_type"`
	SubjectID   string      `json:"subject_id"`
	Kind        Kind        `json:"kind"`
	Rating      *int        `json:"rating"`
	Experience  *Experience `json:"experience"`
	Helpful     *bool       `json:"helpful"`
	Comment     *string     `json:"comment"`
	Skip        bool        `json:"skip"`
}

type PublicReview struct {
	ID           string    `json:"id"`
	ReviewerName string    `json:"reviewer_name"`
	ReviewerRole *string   `json:"reviewer_role"`
	Rating       int       `json:"rating"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
}
