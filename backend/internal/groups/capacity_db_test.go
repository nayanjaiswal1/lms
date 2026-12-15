package groups

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
)

func capacityGroup(t *testing.T, f fixture, capacity int) string {
	t.Helper()
	id := seedGroup(t, f.pool, f.org, f.manager, fmt.Sprintf("capped-%d", capacity), nil)
	if _, err := f.pool.Exec(context.Background(), `UPDATE groups SET max_members = $2 WHERE id = $1`, id, capacity); err != nil {
		t.Fatalf("set capacity: %v", err)
	}
	return id
}

func students(t *testing.T, f fixture, groupID string) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM group_members WHERE group_id = $1 AND role = 'student'`, groupID).Scan(&n); err != nil {
		t.Fatalf("count students: %v", err)
	}
	return n
}

func TestConcurrentAddsNeverExceedCapacity(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	group := capacityGroup(t, f, 3)

	var wg sync.WaitGroup
	for i := range 8 {
		user := seedUser(t, f.pool, f.org, "learner", fmt.Sprintf("racer-%d", i))
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := f.svc.AddStudents(ctx, f.org, group, f.manager, []string{user}); err != nil {
				t.Errorf("AddStudents: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := students(t, f, group); got != 3 {
		t.Fatalf("students = %d, want 3", got)
	}
	waitlist, err := f.svc.ListWaitlist(ctx, f.org, group)
	if err != nil || len(waitlist) != 5 {
		t.Fatalf("waitlist = %d err=%v, want 5", len(waitlist), err)
	}
}

func TestLeavePromotesExactlyTheFirstWaitlisted(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	group := capacityGroup(t, f, 1)
	a := seedUser(t, f.pool, f.org, "learner", "seat-a")
	b := seedUser(t, f.pool, f.org, "learner", "wait-b")
	c := seedUser(t, f.pool, f.org, "learner", "wait-c")

	res, err := f.svc.AddStudents(ctx, f.org, group, f.manager, []string{a, b})
	if err != nil || len(res.Added) != 1 || len(res.Waitlisted) != 1 {
		t.Fatalf("first add = %+v err=%v, want 1 added 1 waitlisted", res, err)
	}
	if _, err := f.svc.AddStudents(ctx, f.org, group, f.manager, []string{c}); err != nil {
		t.Fatalf("second add: %v", err)
	}

	if err := f.svc.RemoveMember(ctx, f.org, group, a, false); err != nil {
		t.Fatalf("RemoveMember: %v", err)
	}
	members, err := f.svc.ListMembers(ctx, f.org, group, RoleStudent)
	if err != nil || len(members) != 1 || members[0].UserID != b {
		t.Fatalf("members after leave = %+v err=%v, want only %s", members, err, b)
	}
	waitlist, err := f.svc.ListWaitlist(ctx, f.org, group)
	if err != nil || len(waitlist) != 1 || waitlist[0].UserID != c || waitlist[0].Position != 1 {
		t.Fatalf("waitlist after leave = %+v err=%v, want %s first", waitlist, err, c)
	}
}

func TestMentorDemotionRefusedWhenFull(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	group := capacityGroup(t, f, 1)
	if _, err := f.svc.AddStudents(ctx, f.org, group, f.manager, []string{f.outsider}); err != nil {
		t.Fatalf("AddStudents: %v", err)
	}
	if err := f.svc.AddMentor(ctx, f.org, group, f.rootMentor, f.manager, false); err != nil {
		t.Fatalf("AddMentor: %v", err)
	}
	if err := f.svc.SetRole(ctx, f.org, group, f.rootMentor, f.manager, RoleStudent, false); !errors.Is(err, ErrGroupFull) {
		t.Fatalf("SetRole = %v, want ErrGroupFull", err)
	}
}
