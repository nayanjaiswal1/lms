package skillgap

type Level int

const (
	Beginner Level = iota + 1
	Intermediate
	Advanced
	Expert
)

var levelNames = map[Level]string{Beginner: "beginner", Intermediate: "intermediate", Advanced: "advanced", Expert: "expert"}

func (l Level) String() string { return levelNames[l] }

const MinEvidence = 5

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

const (
	ConfidenceNone = "none"
	ConfidenceLow  = "low"
	ConfidenceOK   = "ok"
)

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
