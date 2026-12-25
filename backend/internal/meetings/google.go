package meetings

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	googleScope   = "https://www.googleapis.com/auth/calendar.events"
	googleAPIBase = "https://www.googleapis.com/calendar/v3"
)

type googleTime struct {
	DateTime string `json:"dateTime"`
	TimeZone string `json:"timeZone,omitempty"`
}

type googleAttendee struct {
	Email string `json:"email"`
}

type googleSolution struct {
	Type string `json:"type"`
}

type googleRequestStatus struct {
	StatusCode string `json:"statusCode"`
}

type googleCreateRequest struct {
	RequestID string               `json:"requestId"`
	Solution  googleSolution       `json:"conferenceSolutionKey"`
	Status    *googleRequestStatus `json:"status,omitempty"`
}

type googleEntryPoint struct {
	Type string `json:"entryPointType"`
	URI  string `json:"uri"`
}

type googleConference struct {
	CreateRequest *googleCreateRequest `json:"createRequest,omitempty"`
	EntryPoints   []googleEntryPoint   `json:"entryPoints,omitempty"`
}

type googleReminders struct {
	UseDefault bool `json:"useDefault"`
}

type googleEvent struct {
	ID          string            `json:"id,omitempty"`
	Status      string            `json:"status,omitempty"`
	Summary     string            `json:"summary,omitempty"`
	Description string            `json:"description,omitempty"`
	Start       *googleTime       `json:"start,omitempty"`
	End         *googleTime       `json:"end,omitempty"`
	Attendees   []googleAttendee  `json:"attendees,omitempty"`
	HangoutLink string            `json:"hangoutLink,omitempty"`
	Conference  *googleConference `json:"conferenceData,omitempty"`
	Reminders   *googleReminders  `json:"reminders,omitempty"`
	SeeGuests   *bool             `json:"guestsCanSeeOtherGuests,omitempty"`
}

type googleMeet struct{ base string }

func googleEventID(sessionID string) string { return strings.ReplaceAll(sessionID, "-", "") }

func (g googleMeet) eventURL(id string) string {
	target := g.base + "/calendars/primary/events"
	if id != "" {
		target += "/" + url.PathEscape(id)
	}
	return target + "?conferenceDataVersion=1&sendUpdates=none"
}

func (g googleMeet) Ensure(ctx context.Context, api *API, m Meeting, _ string) (Remote, error) {
	id := googleEventID(m.SessionID)
	start := &googleTime{DateTime: m.StartsAt.UTC().Format(time.RFC3339), TimeZone: "UTC"}
	end := &googleTime{DateTime: m.EndsAt.UTC().Format(time.RFC3339), TimeZone: "UTC"}

	var event googleEvent
	err := api.call(ctx, http.MethodGet, g.eventURL(id), nil, &event)
	if hasStatus(err, http.StatusNotFound) {
		hidden := false
		attendees := make([]googleAttendee, 0, len(m.Attendees))
		for _, email := range m.Attendees {
			attendees = append(attendees, googleAttendee{Email: email})
		}
		err = api.call(ctx, http.MethodPost, g.eventURL(""), googleEvent{
			ID: id, Summary: m.Title, Description: m.Agenda, Start: start, End: end, Attendees: attendees,
			Conference: meetRequest(m.SessionID), Reminders: &googleReminders{}, SeeGuests: &hidden,
		}, &event)
		if hasStatus(err, http.StatusConflict) {
			err = api.call(ctx, http.MethodGet, g.eventURL(id), nil, &event)
		}
	}
	if err != nil {
		return Remote{}, err
	}
	if patch, needed := googlePatch(event, m, start, end); needed {
		if err := api.call(ctx, http.MethodPatch, g.eventURL(id), patch, &event); err != nil {
			return Remote{}, err
		}
	}
	return Remote{ID: id, URL: event.joinURL()}, nil
}

func meetRequest(requestID string) *googleConference {
	return &googleConference{CreateRequest: &googleCreateRequest{RequestID: requestID, Solution: googleSolution{Type: "hangoutsMeet"}}}
}

func googlePatch(event googleEvent, m Meeting, start, end *googleTime) (googleEvent, bool) {
	var patch googleEvent
	needed := false
	if event.Status == "cancelled" {
		patch.Status, needed = "confirmed", true
	}
	if event.Summary != m.Title || !sameTime(event.Start, m.StartsAt) || !sameTime(event.End, m.EndsAt) {
		patch.Summary, patch.Start, patch.End, needed = m.Title, start, end, true
	}
	if event.joinURL() == "" {
		switch {
		case event.Conference == nil || event.Conference.CreateRequest == nil:
			patch.Conference, needed = meetRequest(m.SessionID), true
		case event.Conference.CreateRequest.Status != nil && event.Conference.CreateRequest.Status.StatusCode == "failure":
			patch.Conference, needed = meetRequest(event.Conference.CreateRequest.RequestID+"-r"), true
		}
	}
	return patch, needed
}

func sameTime(t *googleTime, want time.Time) bool {
	if t == nil {
		return false
	}
	got, err := time.Parse(time.RFC3339, t.DateTime)
	return err == nil && got.Equal(want.Truncate(time.Second))
}

func (e googleEvent) joinURL() string {
	if e.HangoutLink != "" {
		return e.HangoutLink
	}
	if e.Conference == nil {
		return ""
	}
	for _, p := range e.Conference.EntryPoints {
		if p.Type == "video" {
			return p.URI
		}
	}
	return ""
}

func (g googleMeet) Remove(ctx context.Context, api *API, sessionID, _ string) error {
	err := api.call(ctx, http.MethodDelete, g.eventURL(googleEventID(sessionID)), nil, nil)
	if hasStatus(err, http.StatusNotFound, http.StatusGone) {
		return nil
	}
	return err
}
