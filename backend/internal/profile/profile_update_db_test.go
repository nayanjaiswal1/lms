package profile

import (
	"context"
	"errors"
	"testing"

	"github.com/mindforge/backend/internal/certificates"
	"github.com/mindforge/backend/internal/testdb"
)

func TestUpdateProfileSavesClearsAndRejects(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	svc := NewService(NewRepo(pool), nil, nil, certificates.NewRepo(pool), nil)

	var userID string
	if err := pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ('edit@profile.test', 'Edit Me') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	str := func(s string) *string { return &s }

	if _, err := svc.UpdateProfile(ctx, userID, UpdateProfileInput{
		DisplayName: str("edit_me"), Bio: str("Hello"), CurrentRole: str("Engineer"),
		LinkedIn: str("https://linkedin.com/in/edit"), GitHub: str("https://github.com/edit"), Portfolio: str(""),
	}); err != nil {
		t.Fatalf("save profile: %v", err)
	}
	p, err := svc.GetMyProfile(ctx, userID)
	if err != nil {
		t.Fatalf("read profile: %v", err)
	}
	if p.SocialLinks == nil || p.SocialLinks.LinkedIn == nil || *p.SocialLinks.LinkedIn != "https://linkedin.com/in/edit" || p.SocialLinks.Portfolio != nil {
		t.Fatalf("social links = %+v, want LinkedIn saved and no portfolio", p.SocialLinks)
	}

	if _, err := svc.UpdateProfile(ctx, userID, UpdateProfileInput{
		DisplayName: str(""), Bio: str("  "), CurrentRole: str(""), LinkedIn: str(""), GitHub: str(""), Portfolio: str(""),
	}); err != nil {
		t.Fatalf("clear profile: %v", err)
	}
	if p, err = svc.GetMyProfile(ctx, userID); err != nil {
		t.Fatalf("read cleared profile: %v", err)
	}
	if p.DisplayName != nil || p.Bio != nil || p.CurrentRole != nil {
		t.Fatalf("cleared fields still set: display %v, bio %v, role %v", p.DisplayName, p.Bio, p.CurrentRole)
	}
	if p.SocialLinks != nil && (p.SocialLinks.LinkedIn != nil || p.SocialLinks.GitHub != nil) {
		t.Fatalf("cleared links still set: %+v", p.SocialLinks)
	}

	for name, in := range map[string]UpdateProfileInput{
		"blank name":       {Name: str("   ")},
		"handle w/ spaces": {DisplayName: str("bad handle!!")},
		"script link":      {LinkedIn: str("javascript:alert(1)")},
	} {
		var invalid *ValidationError
		if _, err := svc.UpdateProfile(ctx, userID, in); !errors.As(err, &invalid) {
			t.Errorf("%s: err=%v, want a validation error", name, err)
		}
	}

	if _, err := pool.Exec(ctx, `UPDATE user_profiles SET display_name = 'Legacy Name' WHERE user_id = $1`, userID); err != nil {
		t.Fatalf("seed legacy handle: %v", err)
	}
	if _, err := svc.UpdateProfile(ctx, userID, UpdateProfileInput{DisplayName: str("Legacy Name"), Bio: str("still saves")}); err != nil {
		t.Fatalf("unchanged legacy handle blocked the save: %v", err)
	}
}
