package groups

import (
	"context"
	"errors"
	"testing"
)

func TestGroupHeadScopeAndLeadProtection(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	head := seedUser(t, f.pool, f.org, "mentor", "child-head")
	helper := seedUser(t, f.pool, f.org, "mentor", "leaf-helper")
	if err := f.svc.AddMentor(ctx, f.org, f.child, head, f.manager, true); err != nil {
		t.Fatalf("appoint head: %v", err)
	}
	if err := f.svc.AddMentor(ctx, f.org, f.leaf, helper, f.manager, false); err != nil {
		t.Fatalf("add helper: %v", err)
	}

	for _, c := range []struct {
		name  string
		group string
		want  Level
	}{
		{"head of own group", f.child, LevelHead},
		{"head reaches descendants", f.leaf, LevelHead},
		{"head has nothing above", f.root, LevelNone},
		{"head has nothing beside", f.sibling, LevelNone},
	} {
		if got, err := f.svc.Access(ctx, f.claims(head), c.group); err != nil || got != c.want {
			t.Errorf("%s: got (%v, %v), want %v", c.name, got, err, c.want)
		}
	}
	if got, _ := f.svc.Access(ctx, f.claims(helper), f.leaf); got != LevelMentor {
		t.Errorf("plain mentor: got %v, want mentor", got)
	}

	if err := f.svc.RemoveMentor(ctx, f.org, f.leaf, helper, true); err != nil {
		t.Fatalf("head removes plain mentor: %v", err)
	}
	if err := f.svc.RemoveMentor(ctx, f.org, f.child, head, true); !errors.Is(err, ErrLeadProtected) {
		t.Fatalf("non-manager removing lead: got %v, want ErrLeadProtected", err)
	}
	if err := f.svc.RemoveMember(ctx, f.org, f.child, head, true); !errors.Is(err, ErrLeadProtected) {
		t.Fatalf("non-manager removing lead as member: got %v, want ErrLeadProtected", err)
	}
	if err := f.svc.SetRole(ctx, f.org, f.child, head, head, RoleStudent, true); !errors.Is(err, ErrLeadProtected) {
		t.Fatalf("non-manager demoting lead: got %v, want ErrLeadProtected", err)
	}
	if err := f.svc.RemoveMentor(ctx, f.org, f.child, head, false); err != nil {
		t.Fatalf("manager removes lead: %v", err)
	}
}
