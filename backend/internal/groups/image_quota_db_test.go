package groups

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/nayanjaiswal1/kit/storage"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/orgstorage"
)

type memStore struct {
	storage.NoopClient
	objects map[string]bool
}

func (m *memStore) Upload(_ context.Context, key, _ string, _ io.Reader, _ int64) (string, error) {
	m.objects[key] = true
	return "https://files.test/mindforge/" + key, nil
}

func (m *memStore) Delete(_ context.Context, key string) error {
	delete(m.objects, key)
	return nil
}

func TestGroupImageCountsAgainstOrgStorage(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	setLimit := func(n int64) {
		if _, err := f.pool.Exec(ctx, `UPDATE plan_limits SET numeric_value = $1 WHERE tier_id = 'org_starter' AND feature_key = 'storage_bytes'`, n); err != nil {
			t.Fatalf("set limit: %v", err)
		}
	}
	const defaultOrg = "00000000-0000-0000-0000-000000000001"
	ledger := orgstorage.NewLedger(f.pool, entitlements.NewService(entitlements.NewRepo(f.pool), defaultOrg), defaultOrg)
	store := &memStore{objects: map[string]bool{}}
	h := NewHandler(f.svc, store, ledger)
	r := chi.NewRouter()
	r.Post("/{"+URLParamGroup+"}", h.UploadImage)
	r.Delete("/{"+URLParamGroup+"}", h.DeleteImage)

	send := func(method string) int {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, err := form.CreateFormFile("image", "a.png")
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(part, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
			t.Fatal(err)
		}
		_ = form.Close()
		req := httptest.NewRequest(method, "/"+f.root, &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req = req.WithContext(auth.SetClaims(req.Context(), f.claims(f.manager)))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}
	used := func() int64 {
		n, err := ledger.Used(ctx, f.org)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	setLimit(10)
	if code := send(http.MethodPost); code != http.StatusRequestEntityTooLarge || len(store.objects) != 0 {
		t.Fatalf("over the limit: status %d with %d objects stored, want 413 and none", code, len(store.objects))
	}

	setLimit(1 << 20)
	if code := send(http.MethodPost); code != http.StatusOK {
		t.Fatalf("first upload: status %d", code)
	}
	one := used()
	if code := send(http.MethodPost); code != http.StatusOK || one == 0 || used() != one || len(store.objects) != 1 {
		t.Fatalf("replacing an image: status %d, used %d then %d, %d objects", code, one, used(), len(store.objects))
	}
	if code := send(http.MethodDelete); code != http.StatusNoContent || used() != 0 {
		t.Fatalf("after delete: status %d, used %d, want 0", code, used())
	}
}
