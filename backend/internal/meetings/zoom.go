package meetings

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	zoomAPIBase        = "https://api.zoom.us/v2"
	zoomMarkerPrefix   = "Session ref: "
	zoomScheduled      = 2
	zoomMaxAgenda      = 2000
	zoomMaxListedPages = 10
)

var errTooManyMeetings = errors.New("meetings: too many upcoming Zoom meetings to search")

type zoomSettings struct {
	HostVideo        bool `json:"host_video"`
	ParticipantVideo bool `json:"participant_video"`
	JoinBeforeHost   bool `json:"join_before_host"`
	MuteUponEntry    bool `json:"mute_upon_entry"`
	WaitingRoom      bool `json:"waiting_room"`
}

type zoomMeeting struct {
	ID        int64         `json:"id,omitempty"`
	Topic     string        `json:"topic"`
	Type      int           `json:"type,omitempty"`
	StartTime string        `json:"start_time"`
	Duration  int           `json:"duration"`
	Timezone  string        `json:"timezone,omitempty"`
	Agenda    string        `json:"agenda,omitempty"`
	JoinURL   string        `json:"join_url,omitempty"`
	Settings  *zoomSettings `json:"settings,omitempty"`
}

type zoom struct{ base string }

func (z zoom) meetingURL(id string) string { return z.base + "/meetings/" + url.PathEscape(id) }

func (z zoom) Ensure(ctx context.Context, api *API, m Meeting, remoteID string) (Remote, error) {
	want := zoomMeeting{
		Topic: m.Title, Type: zoomScheduled, StartTime: m.StartsAt.UTC().Format(time.RFC3339), Timezone: "UTC",
		Duration: int(math.Ceil(m.EndsAt.Sub(m.StartsAt).Minutes())),
	}
	found, err := z.find(ctx, api, m.SessionID, remoteID)
	if err != nil {
		return Remote{}, err
	}
	if found == nil {
		want.Agenda = truncateRunes(zoomMarkerPrefix+m.SessionID+"\n\n"+m.Agenda, zoomMaxAgenda)
		want.Settings = &zoomSettings{HostVideo: true, ParticipantVideo: true, JoinBeforeHost: true, MuteUponEntry: true}
		var created zoomMeeting
		if err := api.call(ctx, http.MethodPost, z.base+"/users/me/meetings", want, &created); err != nil {
			return Remote{}, err
		}
		return Remote{ID: strconv.FormatInt(created.ID, 10), URL: created.JoinURL}, nil
	}
	id := strconv.FormatInt(found.ID, 10)
	at, err := time.Parse(time.RFC3339, found.StartTime)
	if err != nil || !at.Equal(m.StartsAt.Truncate(time.Second)) || found.Duration != want.Duration || found.Topic != want.Topic {
		if err := api.call(ctx, http.MethodPatch, z.meetingURL(id), want, nil); err != nil {
			return Remote{}, err
		}
	}
	return Remote{ID: id, URL: found.JoinURL}, nil
}

func (z zoom) find(ctx context.Context, api *API, sessionID, remoteID string) (*zoomMeeting, error) {
	if remoteID != "" {
		var found zoomMeeting
		err := api.call(ctx, http.MethodGet, z.meetingURL(remoteID), nil, &found)
		if err == nil {
			return &found, nil
		}
		if !hasStatus(err, http.StatusNotFound) {
			return nil, err
		}
	}
	pageToken := ""
	for range zoomMaxListedPages {
		var page struct {
			Next     string        `json:"next_page_token"`
			Meetings []zoomMeeting `json:"meetings"`
		}
		query := url.Values{"type": {"upcoming"}, "page_size": {"300"}}
		if pageToken != "" {
			query.Set("next_page_token", pageToken)
		}
		if err := api.call(ctx, http.MethodGet, z.base+"/users/me/meetings?"+query.Encode(), nil, &page); err != nil {
			return nil, err
		}
		for i := range page.Meetings {
			if strings.HasPrefix(page.Meetings[i].Agenda, zoomMarkerPrefix+sessionID) {
				return &page.Meetings[i], nil
			}
		}
		if page.Next == "" {
			return nil, nil
		}
		pageToken = page.Next
	}
	return nil, errTooManyMeetings
}

func (z zoom) Remove(ctx context.Context, api *API, sessionID, remoteID string) error {
	if remoteID == "" {
		found, err := z.find(ctx, api, sessionID, "")
		if err != nil || found == nil {
			return err
		}
		remoteID = strconv.FormatInt(found.ID, 10)
	}
	err := api.call(ctx, http.MethodDelete, z.meetingURL(remoteID), nil, nil)
	if hasStatus(err, http.StatusNotFound) {
		return nil
	}
	return err
}

func truncateRunes(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	return string(r[:limit])
}
