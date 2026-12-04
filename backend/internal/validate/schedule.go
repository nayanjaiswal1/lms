package validate

import "time"

const scheduleEndMessage = "End date must be after start date."

func CheckRange(startsAt, endsAt *time.Time, fields map[string]string) {
	if endsAt != nil && startsAt != nil && !endsAt.After(*startsAt) {
		fields["ends_at"] = scheduleEndMessage
	}
}

func ValidRange(start, end time.Time) bool {
	return end.After(start)
}

func ValidOptionalRange(start time.Time, end *time.Time) bool {
	return end == nil || end.After(start)
}
