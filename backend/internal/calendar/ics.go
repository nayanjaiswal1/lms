package calendar

import (
	"fmt"
	"strings"
	"time"
)

const icsDateTimeLayout = "20060102T150405Z"

func BuildICS(events []Event) string {
	var sb strings.Builder
	sb.WriteString("BEGIN:VCALENDAR\r\n")
	sb.WriteString("VERSION:2.0\r\n")
	sb.WriteString("PRODID:-//MindForge//Calendar//EN\r\n")
	sb.WriteString("CALSCALE:GREGORIAN\r\n")

	now := time.Now().UTC().Format(icsDateTimeLayout)
	for i, ev := range events {
		sb.WriteString("BEGIN:VEVENT\r\n")
		sb.WriteString("UID:" + icsUID(ev, i) + "\r\n")
		sb.WriteString("DTSTAMP:" + now + "\r\n")
		sb.WriteString("DTSTART:" + ev.StartsAt.UTC().Format(icsDateTimeLayout) + "\r\n")
		if ev.EndsAt != nil {
			sb.WriteString("DTEND:" + ev.EndsAt.UTC().Format(icsDateTimeLayout) + "\r\n")
		}
		sb.WriteString("SUMMARY:" + icsEscape(ev.Title) + "\r\n")
		if ev.Notes != nil && *ev.Notes != "" {
			sb.WriteString("DESCRIPTION:" + icsEscape(*ev.Notes) + "\r\n")
		}
		sb.WriteString("STATUS:" + icsStatus(ev.Status) + "\r\n")
		sb.WriteString("END:VEVENT\r\n")
	}

	sb.WriteString("END:VCALENDAR\r\n")
	return sb.String()
}

func icsUID(ev Event, index int) string {
	return fmt.Sprintf("%s-%d-%d@mindforge", ev.ID, ev.StartsAt.UTC().Unix(), index)
}

func icsStatus(status string) string {
	if status == EventStatusCancelled {
		return "CANCELLED"
	}
	return "CONFIRMED"
}

func icsEscape(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, ";", "\\;")
	s = strings.ReplaceAll(s, ",", "\\,")
	s = strings.ReplaceAll(s, "\r\n", "\\n")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}
