package contentrelease_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/contentpipeline/verify"
	"github.com/mindforge/backend/internal/contentrelease"
	"github.com/mindforge/backend/internal/ratelimit"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/mindforge/backend/internal/testredis"
)

type httpEnv struct {
	env
	router        chi.Router
	admin, member string // user ids in org A
	otherAdmin    string // admin of org B
	rdb           *redis.Client
}

func setupHTTP(t *testing.T) httpEnv {
	e := setup(t)
	addUser := func(name, org, label string, roles ...string) string {
		return e.addOrgUser(t, name, org, label, roles...)
	}
	h := httpEnv{env: e, rdb: testredis.New(t)}
	h.admin = addUser("cr-admin", e.orgA, "admin", "tenant_admin")
	h.member = addUser("cr-member", e.orgA, "learner", "member")
	h.otherAdmin = addUser("cr-other", e.orgB, "admin", "tenant_admin")

	// Unreachable Redis: every permission check reads the database.
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	perms := authz.NewService(authz.NewRepo(e.pool), authz.NewCache(rdb))
	handler := contentrelease.NewHandler(e.svc, contentrelease.NewVerifier(e.svc, nil, verify.QueueOptions{}), h.rdb)
	h.router = chi.NewRouter()
	handler.RegisterRoutes(h.router, perms, e.pool)
	return h
}

// addOrgUser creates an active org member holding the given system roles.
func (e env) addOrgUser(t *testing.T, name, org, label string, roles ...string) string {
	t.Helper()
	ctx := context.Background()
	var uid string
	require.NoError(t, e.pool.QueryRow(ctx, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`,
		fmt.Sprintf("%s@%s", name, testdomain.Domain), name).Scan(&uid))
	_, err := e.pool.Exec(ctx, `INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, $3, 'active')`, org, uid, label)
	require.NoError(t, err)
	_, err = e.pool.Exec(ctx, `INSERT INTO user_roles (user_id, role_id, org_id) SELECT $1, id, $2 FROM roles WHERE is_system AND name = ANY($3)`, uid, org, roles)
	require.NoError(t, err)
	return uid
}

func (h httpEnv) do(userID, method, path string, body io.Reader, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req = req.WithContext(auth.SetClaims(req.Context(), &auth.Claims{UserID: userID}))
	rec := httptest.NewRecorder()
	h.router.ServeHTTP(rec, req)
	return rec
}

func upload(t *testing.T, content []byte) (io.Reader, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "bundle.tgz")
	require.NoError(t, err)
	_, err = fw.Write(content)
	require.NoError(t, err)
	require.NoError(t, mw.Close())
	return &buf, mw.FormDataContentType()
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var env struct {
		Data T `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env), rec.Body.String())
	return env.Data
}

func TestImportRequiresPermissionAndIsIdempotent(t *testing.T) {
	h := setupHTTP(t)
	path := "/api/orgs/" + h.orgA + "/content/imports"
	b := archive(t, map[string]string{"a": "alpha"})

	body, ct := upload(t, b.Archive)
	require.Equal(t, http.StatusForbidden, h.do(h.member, http.MethodPost, path, body, ct).Code, "a member lacks content.import")
	require.Equal(t, http.StatusForbidden, h.do(h.member, http.MethodGet, "/api/orgs/"+h.orgA+"/content/releases", nil, "").Code, "nor content.read")

	type resp struct {
		Release contentrelease.Release `json:"release"`
		Created bool                   `json:"created"`
	}
	body, ct = upload(t, b.Archive)
	rec := h.do(h.admin, http.MethodPost, path, body, ct)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	first := decode[resp](t, rec)
	require.True(t, first.Created)
	require.Equal(t, "draft", first.Release.Status)

	body, ct = upload(t, b.Archive)
	rec = h.do(h.admin, http.MethodPost, path, body, ct)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	again := decode[resp](t, rec)
	require.False(t, again.Created)
	require.Equal(t, first.Release.ID, again.Release.ID)

	rec = h.do(h.admin, http.MethodGet, "/api/orgs/"+h.orgA+"/content/releases?course_id="+first.Release.CourseID, nil, "")
	require.Equal(t, http.StatusOK, rec.Code)
	page := decode[struct {
		Items []contentrelease.Release `json:"items"`
	}](t, rec)
	require.Len(t, page.Items, 1)
}

func TestImportRejectsBadUploads(t *testing.T) {
	h := setupHTTP(t)
	path := "/api/orgs/" + h.orgA + "/content/imports"

	body, ct := upload(t, []byte("PK\x03\x04 this is a zip, not a gzip"))
	require.Equal(t, http.StatusBadRequest, h.do(h.admin, http.MethodPost, path, body, ct).Code, "non-gzip")

	var junk bytes.Buffer
	zw := gzip.NewWriter(&junk)
	_, _ = zw.Write([]byte("not a tar"))
	require.NoError(t, zw.Close())
	body, ct = upload(t, junk.Bytes())
	rec := h.do(h.admin, http.MethodPost, path, body, ct)
	require.Equal(t, http.StatusBadRequest, rec.Code, "gzip that is not a bundle is a validation error")
	require.Contains(t, rec.Body.String(), "invalid_bundle")

	// A body past the hard cap is refused without being buffered.
	head := "--b\r\nContent-Disposition: form-data; name=\"file\"; filename=\"x.zip\"\r\n\r\n"
	huge := io.MultiReader(strings.NewReader(head), io.LimitReader(zeroReader{}, contentrelease.MaxRequestBytes+1024))
	require.Equal(t, http.StatusRequestEntityTooLarge, h.do(h.admin, http.MethodPost, path, huge, "multipart/form-data; boundary=b").Code)
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) { clear(p); return len(p), nil }

func TestReleasesAreTenantScopedOverHTTP(t *testing.T) {
	h := setupHTTP(t)
	r := h.ingestLive(t, h.orgA, archive(t, map[string]string{"a": "alpha"}))

	// Tenant B's own endpoints neither list nor yank tenant A's release.
	rec := h.do(h.otherAdmin, http.MethodGet, "/api/orgs/"+h.orgB+"/content/releases", nil, "")
	require.Equal(t, http.StatusOK, rec.Code)
	require.JSONEq(t, `{"data":{"items":[]}}`, rec.Body.String(), "an empty page is [] not null")
	rec = h.do(h.otherAdmin, http.MethodPost, "/api/orgs/"+h.orgB+"/content/releases/"+r.ID+"/yank", strings.NewReader(`{"reason":"x"}`), "application/json")
	require.Equal(t, http.StatusNotFound, rec.Code)
	require.Equal(t, "verified", h.statusOf(t, r.ID), "the release is untouched")

	// Naming tenant A in the path as an outsider is refused outright.
	require.Equal(t, http.StatusForbidden, h.do(h.otherAdmin, http.MethodGet, "/api/orgs/"+h.orgA+"/content/releases", nil, "").Code)
	require.Equal(t, http.StatusForbidden, h.do(h.otherAdmin, http.MethodPost, "/api/orgs/"+h.orgA+"/content/releases/"+r.ID+"/yank", strings.NewReader(`{"reason":"x"}`), "application/json").Code)

	// The owner yanks it; a blank reason is a 400.
	yank := "/api/orgs/" + h.orgA + "/content/releases/" + r.ID + "/yank"
	require.Equal(t, http.StatusBadRequest, h.do(h.admin, http.MethodPost, yank, strings.NewReader(`{"reason":" "}`), "application/json").Code)
	require.Equal(t, http.StatusNoContent, h.do(h.admin, http.MethodPost, yank, strings.NewReader(`{"reason":"bad lab"}`), "application/json").Code)
	require.Equal(t, "yanked", h.statusOf(t, r.ID))
}

func TestVerifyWithoutIsolatedRuntimeIs503(t *testing.T) {
	h := setupHTTP(t)
	r := h.ingest(t, h.orgA, archive(t, map[string]string{"a": "alpha"})).Release
	rec := h.do(h.admin, http.MethodPost, "/api/orgs/"+h.orgA+"/content/releases/"+r.ID+"/verify", nil, "")
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
	require.Contains(t, rec.Body.String(), "verify_runtime_unavailable")
	require.Equal(t, "draft", h.statusOf(t, r.ID), "nothing is marked verified without a real run")
}

func (h httpEnv) statusOf(t *testing.T, releaseID string) string {
	t.Helper()
	var s string
	require.NoError(t, h.pool.QueryRow(context.Background(), `SELECT status FROM content_releases WHERE id=$1`, releaseID).Scan(&s))
	return s
}

// Imports are capped per org and across the server; both answer 429.
func TestImportIsRateLimitedPerOrgAndGlobally(t *testing.T) {
	h := setupHTTP(t)
	ctx := context.Background()
	path := "/api/orgs/" + h.orgA + "/content/imports"
	sem := ratelimit.NewSemaphore(h.rdb)
	var leases []*ratelimit.Lease
	for range 2 {
		l, err := sem.TryAcquire(ctx, contentrelease.ImportSemaphoreKey, 2, time.Minute)
		require.NoError(t, err)
		require.NotNil(t, l)
		leases = append(leases, l)
	}
	body, ct := upload(t, []byte("x"))
	rec := h.do(h.admin, http.MethodPost, path, body, ct)
	require.Equal(t, http.StatusTooManyRequests, rec.Code, "all global import slots taken")
	for _, l := range leases {
		l.Release()
	}
	body, ct = upload(t, []byte("x"))
	require.Equal(t, http.StatusBadRequest, h.do(h.admin, http.MethodPost, path, body, ct).Code, "slot free: reaches validation")

	for range 10 {
		body, ct = upload(t, []byte("x"))
		if h.do(h.admin, http.MethodPost, path, body, ct).Code == http.StatusTooManyRequests {
			return
		}
	}
	t.Fatal("per-org import rate limit never kicked in")
}

func TestVerifyStatusUnknownReleaseIs404(t *testing.T) {
	h := setupHTTP(t)
	r := h.ingest(t, h.orgA, archive(t, map[string]string{"a": "alpha"})).Release
	url := "/api/orgs/" + h.orgA + "/content/releases/" + r.ID + "/verify"
	require.Equal(t, http.StatusNotFound, h.do(h.admin, http.MethodGet, url, nil, "").Code, "no job yet")
	other := "/api/orgs/" + h.orgB + "/content/releases/" + r.ID + "/verify"
	require.Equal(t, http.StatusNotFound, h.do(h.otherAdmin, http.MethodGet, other, nil, "").Code, "another org's release")
}
