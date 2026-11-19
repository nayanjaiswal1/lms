// Package skillgap reports, per skill, how far a learner's demonstrated level
// (from graded quiz/coding answers) is from the target level for a goal.
package skillgap

// Level is 1 (beginner) to 4 (expert); the same scale as skill_targets.target_level.
type Level int

const (
	Beginner Level = iota + 1
	Intermediate
	Advanced
	Expert
)

var levelNames = map[Level]string{Beginner: "beginner", Intermediate: "intermediate", Advanced: "advanced", Expert: "expert"}

func (l Level) String() string { return levelNames[l] }

// MinEvidence is the graded-answer count below which a level is not trusted.
const MinEvidence = 5

// LevelFromPct converts a 0-100 correctness percentage to a Level
// (>=85 expert, >=70 advanced, >=50 intermediate, else beginner).
func LevelFromPct(pct float64) Level {
	switch {
	case pct >= 85:
		return Expert
	case pct >= 70:
		return Advanced
	case pct >= 50:
		return Intermediate
	default:
		return Beginner
	}
}

// Confidence labels how much evidence backs a current level.
const (
	ConfidenceNone = "none" // no graded answers for the skill
	ConfidenceLow  = "low"  // fewer than MinEvidence answers; treated as beginner
	ConfidenceOK   = "ok"
)

// Assess returns the current level and confidence for correct/total graded answers.
func Assess(correct, total int) (Level, string) {
	switch {
	case total == 0:
		return Beginner, ConfidenceNone
	case total < MinEvidence:
		return Beginner, ConfidenceLow
	default:
		return LevelFromPct(float64(correct) / float64(total) * 100), ConfidenceOK
	}
}
