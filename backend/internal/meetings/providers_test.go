package meetings

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeCloud struct {
	mu          sync.Mutex
	srv         *httptest.Server
	events      map[string]*googleEvent
	zoom        map[string]*zoomMeeting
	inserts     int
	patches     int
	pendingRoom bool
	loseReply   bool
	status      int
	refreshes   int
	refuse      bool
	token       string
}

func newFakeCloud(t *testing.T) *fakeCloud {
	f := &fakeCloud{events: map[string]*googleEvent{}, zoom: map[string]*zoomMeeting{}, token: "access-1"}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", f.serveToken)
	mux.HandleFunc("/calendars/primary/events", f.guard(f.googleInsert))
	mux.HandleFunc("/calendars/primary/events/{id}", f.guard(f.googleEvent))
	mux.HandleFunc("/users/me/meetings", f.guard(f.zoomList))
	mux.HandleFunc("/meetings/{id}", f.guard(f.zoomOne))
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (f *fakeCloud) serveToken(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.refuse {
		reply(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	f.refreshes++
	f.token = "access-" + strconv.Itoa(f.refreshes+1)
	reply(w, http.StatusOK, map[string]any{
		"access_token": f.token, "refresh_token": "refresh-" + strconv.Itoa(f.refreshes+1), "token_type": "Bearer",
		"expires_in": 3600, "scope": googleScope, "echo": r.FormValue("code"),
	})
}

func (f *fakeCloud) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer "+f.token {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if f.status != 0 {
			w.WriteHeader(f.status)
			return
		}
		next(w, r)
	}
}

func (f *fakeCloud) googleInsert(w http.ResponseWriter, r *http.Request) {
	var e googleEvent
	_ = json.NewDecoder(r.Body).Decode(&e)
	if _, exists := f.events[e.ID]; exists {
		w.WriteHeader(http.StatusConflict)
		return
	}
	f.inserts++
	e.Status = "confirmed"
	if !f.pendingRoom {
		e.HangoutLink = "https://meet.example/" + e.ID
	}
	f.events[e.ID] = &e
	if f.loseReply {
		f.loseReply = false
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	reply(w, http.StatusOK, e)
}

func (f *fakeCloud) googleEvent(w http.ResponseWriter, r *http.Request) {
	e, ok := f.events[r.PathValue("id")]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodDelete:
		if e.Status == "cancelled" {
			w.WriteHeader(http.StatusGone)
			return
		}
		e.Status = "cancelled"
		w.WriteHeader(http.StatusNoContent)
		return
	case http.MethodPatch:
		f.patches++
		_ = json.NewDecoder(r.Body).Decode(e)
	}
	reply(w, http.StatusOK, e)
}

func (f *fakeCloud) zoomList(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		list := []zoomMeeting{}
		for _, m := range f.zoom {
			list = append(list, *m)
		}
		reply(w, http.StatusOK, map[string]any{"meetings": list})
		return
	}
	var m zoomMeeting
	_ = json.NewDecoder(r.Body).Decode(&m)
	f.inserts++
	m.ID = int64(1000 + f.inserts)
	m.JoinURL = fmt.Sprintf("https://zoom.example/j/%d", m.ID)
	f.zoom[strconv.FormatInt(m.ID, 10)] = &m
	if f.loseReply {
		f.loseReply = false
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	reply(w, http.StatusCreated, m)
}

func (f *fakeCloud) zoomOne(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	m, ok := f.zoom[id]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodDelete:
		delete(f.zoom, id)
		w.WriteHeader(http.StatusNoContent)
	case http.MethodPatch:
		f.patches++
		_ = json.NewDecoder(r.Body).Decode(m)
		w.WriteHeader(http.StatusNoContent)
	default:
		reply(w, http.StatusOK, m)
	}
}

func TestProvidersNeverMakeASecondRoom(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2030, 1, 2, 10, 0, 0, 0, time.UTC)
	for name, build := range map[string]func(base string) Provider{
		"google": func(base string) Provider { return googleMeet{base: base} },
		"zoom":   func(base string) Provider { return zoom{base: base} },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFakeCloud(t)
			p, api := build(f.srv.URL), &API{client: f.srv.Client(), token: f.token}
			m := Meeting{SessionID: "11111111-2222-3333-4444-555555555555", Title: "Review", StartsAt: start, EndsAt: start.Add(30 * time.Minute), Attendees: []string{"a@example.com"}}

			f.loseReply = true
			if _, err := p.Ensure(ctx, api, m, ""); !hasStatus(err, http.StatusBadGateway) {
				t.Fatalf("lost reply: %v", err)
			}
			first, err := p.Ensure(ctx, api, m, "")
			if err != nil || !strings.HasPrefix(first.URL, "https://") || f.inserts != 1 || f.patches != 0 {
				t.Fatalf("retry = %+v, %v, %d rooms, %d patches", first, err, f.inserts, f.patches)
			}

			m.StartsAt, m.EndsAt = start.Add(time.Hour), start.Add(2*time.Hour)
			moved, err := p.Ensure(ctx, api, m, first.ID)
			if err != nil || moved != first || f.inserts != 1 || f.patches != 1 {
				t.Fatalf("reschedule = %+v, %v, %d rooms, %d patches", moved, err, f.inserts, f.patches)
			}

			for range 2 {
				if err := p.Remove(ctx, api, m.SessionID, first.ID); err != nil {
					t.Fatalf("remove: %v", err)
				}
			}
			if err := p.Remove(ctx, api, "99999999-2222-3333-4444-555555555555", ""); err != nil {
				t.Fatalf("remove a room that was never made: %v", err)
			}
		})
	}
}

func TestZoomRemoveFindsARoomWhoseIDWasLost(t *testing.T) {
	ctx := context.Background()
	f := newFakeCloud(t)
	p, api := zoom{base: f.srv.URL}, &API{client: f.srv.Client(), token: f.token}
	m := Meeting{SessionID: "s-1", Title: "Review", StartsAt: time.Now().Add(time.Hour), EndsAt: time.Now().Add(2 * time.Hour)}
	f.loseReply = true
	if _, err := p.Ensure(ctx, api, m, ""); err == nil {
		t.Fatal("expected a lost reply")
	}
	if err := p.Remove(ctx, api, "s-1", ""); err != nil || len(f.zoom) != 0 {
		t.Fatalf("remove = %v, %d rooms left", err, len(f.zoom))
	}
}

func TestGoogleAsksAgainWhenTheRoomFailed(t *testing.T) {
	ctx := context.Background()
	f := newFakeCloud(t)
	f.pendingRoom = true
	p, api := googleMeet{base: f.srv.URL}, &API{client: f.srv.Client(), token: f.token}
	m := Meeting{SessionID: "s-1", Title: "Review", StartsAt: time.Now().Add(time.Hour), EndsAt: time.Now().Add(2 * time.Hour)}
	for range 2 {
		if r, err := p.Ensure(ctx, api, m, ""); err != nil || r.URL != "" {
			t.Fatalf("pending room = %+v, %v", r, err)
		}
	}
	if f.patches != 0 || f.inserts != 1 {
		t.Fatalf("a pending room was asked for again: %d inserts, %d patches", f.inserts, f.patches)
	}
	f.events["s1"].Conference.CreateRequest.Status = &googleRequestStatus{StatusCode: "failure"}
	if _, err := p.Ensure(ctx, api, m, ""); err != nil {
		t.Fatal(err)
	}
	if got := f.events["s1"].Conference.CreateRequest.RequestID; got != "s-1-r" {
		t.Fatalf("request id = %q", got)
	}
}
