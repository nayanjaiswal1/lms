package realtime

import (
	"context"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

func TestHubDeliversToTheRightUserOnEveryReplica(t *testing.T) {
	pool := testdb.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	id := func(sql string, args ...any) string {
		t.Helper()
		var v string
		if err := pool.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
			t.Fatalf("seed: %v", err)
		}
		return v
	}
	org := id(`INSERT INTO organizations (slug, name) VALUES ('rt-org', 'RT') RETURNING id`)
	alice := id(`INSERT INTO users (email, name) VALUES ('rt-a@` + testdomain.Domain + `', 'A') RETURNING id`)
	bob := id(`INSERT INTO users (email, name) VALUES ('rt-b@` + testdomain.Domain + `', 'B') RETURNING id`)
	outsider := id(`INSERT INTO users (email, name) VALUES ('rt-c@` + testdomain.Domain + `', 'C') RETURNING id`)
	thread := id(`INSERT INTO conversations (org_id, kind, requester_id, counterpart_id) VALUES ($1, 'direct', $2, $3) RETURNING id`, org, alice, bob)

	expect := func(ch chan Event, want Event) {
		t.Helper()
		select {
		case got := <-ch:
			if got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("timed out waiting for %+v", want)
		}
	}
	first, second := NewHub(pool), NewHub(pool)
	a, _ := first.subscribe(alice)
	b, _ := second.subscribe(bob)
	c, _ := first.subscribe(outsider)
	go first.Run(ctx)
	go second.Run(ctx)
	for _, ch := range []chan Event{a, b, c} {
		expect(ch, Event{Kind: KindSync})
	}

	id(`INSERT INTO messages (org_id, thread_type, thread_id, sender_id, body) VALUES ($1, 'mentor_conversation', $2, $3, 'hi') RETURNING id`, org, thread, alice)
	expect(a, Event{Kind: "messages", Thread: thread})
	expect(b, Event{Kind: "messages", Thread: thread})
	id(`INSERT INTO notifications (org_id, user_id, type, title, dedupe_key) VALUES ($1, $2, 't', 'T', 'k') RETURNING id`, org, bob)
	expect(b, Event{Kind: "notifications"})
	select {
	case e := <-c:
		t.Fatalf("an outsider received %+v", e)
	default:
	}
}

func TestHubCapsConnectionsPerUser(t *testing.T) {
	h := &Hub{subs: map[string]map[chan Event]struct{}{}}
	var last chan Event
	for range maxPerUser {
		ch, ok := h.subscribe("u")
		if !ok {
			t.Fatal("refused below the cap")
		}
		last = ch
	}
	if _, ok := h.subscribe("u"); ok {
		t.Fatal("accepted above the cap")
	}
	h.unsubscribe("u", last)
	if _, ok := h.subscribe("u"); !ok {
		t.Fatal("a closed connection still counts")
	}
}
