package gitlab

import (
	"context"
	"errors"
	"fmt"
	"github.com/mindforge/backend/internal/testdomain"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/nayanjaiswal1/kit/secrets"
)

type noopJobHandler struct{}

var testProjectIDSeq atomic.Int64

func nextTestProjectID() int64 { return testProjectIDSeq.Add(1) }

func (noopJobHandler) Handle(context.Context, jobs.Job) error { return nil }

func testVault(t *testing.T) *secrets.Vault {
	t.Helper()
	v, err := secrets.New("gitlab-webhook-test-key-32-bytes-min", "")
	if err != nil {
		t.Fatalf("build vault: %v", err)
	}
	return v
}

type seededWebhookTeam struct {
	orgID           string
	teamID          string
	gitlabProjectID int64
}

func seedWebhookTestTeam(t *testing.T, pool *pgxpool.Pool, repo *Repo, vault *secrets.Vault, webhookSecret string) seededWebhookTeam {
	t.Helper()
	ctx := context.Background()

	orgID := seedTeamTestOrg(t, pool)
	instructorID := seedTeamTestUser(t, pool)
	groupID := seedTeamTestGroup(t, pool, orgID, instructorID)

	inst, err := repo.CreateInstallationPAT(ctx, orgID, "Default", "https://gitlab."+testdomain.Domain, TierFree, 1, "test-bot", []byte("fake-enc-token"), nil, nil, instructorID)
	if err != nil {
		t.Fatalf("create installation: %v", err)
	}
	secretEnc, err := vault.Encrypt([]byte(webhookSecret))
	if err != nil {
		t.Fatalf("encrypt webhook secret: %v", err)
	}
	if err := repo.SetInstallationWebhookSecret(ctx, inst.ID, secretEnc); err != nil {
		t.Fatalf("set webhook secret: %v", err)
	}

	assignment, err := repo.CreateAssignment(ctx, ProjectAssignment{
		OrgID: orgID, GroupID: &groupID, Title: "Webhook Test Assignment", Slug: "webhook-test-assignment",
		Visibility: VisibilityPrivate, RequiredApprovals: 1, ProtectDefaultBranch: true,
		DefaultBranch: "main", CreatedBy: instructorID,
	})
	if err != nil {
		t.Fatalf("create assignment: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(context.Background(), `DELETE FROM project_assignments WHERE id = $1`, assignment.ID) //nolint:errcheck
	})

	team, err := repo.CreateTeam(ctx, ProjectTeam{OrgID: orgID, AssignmentID: assignment.ID, Name: "Webhook Test Team", Slug: "webhook-test-team", CreatedBy: &instructorID})
	if err != nil {
		t.Fatalf("create team: %v", err)
	}

	gitlabProjectID := nextTestProjectID()
	if err := repo.SetTeamForkResult(ctx, team.ID, gitlabProjectID, "webhook-test-group/webhook-test-team", "https://gitlab."+testdomain.Domain+"/webhook-test-group/webhook-test-team"); err != nil {
		t.Fatalf("set team fork result: %v", err)
	}

	return seededWebhookTeam{orgID: orgID, teamID: team.ID, gitlabProjectID: gitlabProjectID}
}

func TestHandleWebhook_RejectsWrongToken(t *testing.T) {
	pool := testPool(t)
	repo := NewRepo(pool)
	vault := testVault(t)
	registry := jobs.NewRegistry()
	registry.Register(jobIngestEvent, noopJobHandler{})
	notifSvc := notifications.NewService(pool, registry, notifications.Delivery{})
	svc := NewService(pool, &config.Config{BackendURL: "http://localhost:8080"}, vault, registry, notifSvc, nil)
	ctx := context.Background()

	seeded := seedWebhookTestTeam(t, pool, repo, vault, "correct-webhook-secret")

	eventUUID := fmt.Sprintf("wrong-token-test-%d", time.Now().UnixNano())
	err := svc.HandleWebhook(ctx, seeded.gitlabProjectID, "Push Hook", eventUUID, "definitely-not-the-secret", []byte(`{"object_kind":"push"}`))
	if !errors.Is(err, ErrInvalidWebhookToken) {
		t.Fatalf("expected ErrInvalidWebhookToken, got: %v", err)
	}

	var count int
	if scanErr := pool.QueryRow(ctx, `SELECT COUNT(*) FROM gitlab_webhook_events WHERE org_id = $1 AND event_uuid = $2`, seeded.orgID, eventUUID).Scan(&count); scanErr != nil {
		t.Fatalf("count webhook events: %v", scanErr)
	}
	if count != 0 {
		t.Fatalf("expected no webhook event row for a rejected token, got %d", count)
	}

	eventUUID2 := fmt.Sprintf("right-token-test-%d", time.Now().UnixNano())
	if err := svc.HandleWebhook(ctx, seeded.gitlabProjectID, "Push Hook", eventUUID2, "correct-webhook-secret", []byte(`{"object_kind":"push"}`)); err != nil {
		t.Fatalf("expected the correct token to be accepted, got error: %v", err)
	}
	if scanErr := pool.QueryRow(ctx, `SELECT COUNT(*) FROM gitlab_webhook_events WHERE org_id = $1 AND event_uuid = $2`, seeded.orgID, eventUUID2).Scan(&count); scanErr != nil {
		t.Fatalf("count webhook events: %v", scanErr)
	}
	if count != 1 {
		t.Fatalf("expected exactly one webhook event row for the accepted delivery, got %d", count)
	}
}

func TestInsertWebhookEvent_RedeliveryIsIdempotent(t *testing.T) {
	pool := testPool(t)
	repo := NewRepo(pool)
	ctx := context.Background()

	orgID := seedTeamTestOrg(t, pool)
	eventUUID := fmt.Sprintf("redelivery-test-%d", time.Now().UnixNano())
	projectID := int64(424242)
	payload := []byte(`{"object_kind":"push"}`)

	inserted1, err := repo.InsertWebhookEvent(ctx, "11111111-1111-1111-1111-111111111111", orgID, projectID, "Push Hook", eventUUID, payload)
	if err != nil {
		t.Fatalf("first insert: %v", err)
	}
	if !inserted1 {
		t.Fatal("expected the first insert to report inserted=true")
	}

	inserted2, err := repo.InsertWebhookEvent(ctx, "22222222-2222-2222-2222-222222222222", orgID, projectID, "Push Hook", eventUUID, payload)
	if err != nil {
		t.Fatalf("second (redelivered) insert: %v", err)
	}
	if inserted2 {
		t.Fatal("expected the redelivered insert to report inserted=false")
	}

	var count int
	if scanErr := pool.QueryRow(ctx, `SELECT COUNT(*) FROM gitlab_webhook_events WHERE org_id = $1 AND event_uuid = $2`, orgID, eventUUID).Scan(&count); scanErr != nil {
		t.Fatalf("count webhook events: %v", scanErr)
	}
	if count != 1 {
		t.Fatalf("expected exactly one row after a redelivered event_uuid, got %d", count)
	}
}

func TestHandleWebhook_SameGitlabProjectIDAcrossOrgsResolvesPerOrg(t *testing.T) {
	pool := testdb.New(t)
	repo := NewRepo(pool)
	vault := testVault(t)
	registry := jobs.NewRegistry()
	registry.Register(jobIngestEvent, noopJobHandler{})
	svc := NewService(pool, &config.Config{BackendURL: "http://localhost:8080"}, vault, registry, notifications.NewService(pool, registry, notifications.Delivery{}), nil)
	ctx := context.Background()

	a := seedWebhookTestTeam(t, pool, repo, vault, "secret-org-a")
	b := seedWebhookTestTeam(t, pool, repo, vault, "secret-org-b")
	if a.orgID == b.orgID {
		t.Fatal("fixtures must be two distinct orgs")
	}

	if _, err := pool.Exec(ctx, `UPDATE project_teams SET gitlab_project_id = $2 WHERE id = $1`, b.teamID, a.gitlabProjectID); err != nil {
		t.Fatalf("collide project ids across orgs: %v", err)
	}

	eventsFor := func(orgID, eventUUID string) int {
		var n int
		if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM gitlab_webhook_events WHERE org_id = $1 AND event_uuid = $2`, orgID, eventUUID).Scan(&n); err != nil {
			t.Fatalf("count events: %v", err)
		}
		return n
	}

	if err := svc.HandleWebhook(ctx, a.gitlabProjectID, "Push Hook", "evt-for-a", "secret-org-a", []byte(`{"object_kind":"push"}`)); err != nil {
		t.Fatalf("webhook for org A: %v", err)
	}
	if eventsFor(a.orgID, "evt-for-a") != 1 || eventsFor(b.orgID, "evt-for-a") != 0 {
		t.Fatalf("event for A recorded under wrong org: A=%d B=%d, want 1/0", eventsFor(a.orgID, "evt-for-a"), eventsFor(b.orgID, "evt-for-a"))
	}

	if err := svc.HandleWebhook(ctx, a.gitlabProjectID, "Push Hook", "evt-for-b", "secret-org-b", []byte(`{"object_kind":"push"}`)); err != nil {
		t.Fatalf("webhook for org B: %v", err)
	}
	if eventsFor(b.orgID, "evt-for-b") != 1 || eventsFor(a.orgID, "evt-for-b") != 0 {
		t.Fatalf("event for B recorded under wrong org: A=%d B=%d, want 0/1", eventsFor(a.orgID, "evt-for-b"), eventsFor(b.orgID, "evt-for-b"))
	}

	gotA, err := repo.GetTeamByOrgGitlabProjectID(ctx, a.orgID, a.gitlabProjectID)
	if err != nil || gotA.ID != a.teamID {
		t.Fatalf("org A resolves to %+v err=%v, want team %s", gotA, err, a.teamID)
	}
	gotB, err := repo.GetTeamByOrgGitlabProjectID(ctx, b.orgID, a.gitlabProjectID)
	if err != nil || gotB.ID != b.teamID || gotB.OrgID != b.orgID {
		t.Fatalf("org B resolves to %+v err=%v, want team %s", gotB, err, b.teamID)
	}
}
