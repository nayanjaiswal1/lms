package courses

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/storage"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/orgstorage"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

var fixedTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

type fakeVideos struct {
	objects map[string]VideoObject
	deleted []string
	down    bool
}

func (f *fakeVideos) PresignedPost(_ context.Context, key, _ string, _ int64) (string, map[string]string, error) {
	return "https://store/post", map[string]string{"key": key}, nil
}

func (f *fakeVideos) PresignedGetURL(_ context.Context, key string, _ time.Duration) (string, error) {
	if f.down {
		return "", errors.New("down")
	}
	return "https://store/" + key, nil
}

func (f *fakeVideos) Delete(_ context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	return nil
}

func (f *fakeVideos) Probe(_ context.Context, key string) (VideoObject, error) {
	if f.down {
		return VideoObject{}, errors.New("down")
	}
	obj, ok := f.objects[key]
	if !ok {
		return VideoObject{}, storage.ErrObjectNotFound
	}
	return obj, nil
}

type videoFixture struct {
	t                            *testing.T
	pool                         *pgxpool.Pool
	repo                         *Repo
	svc                          *Service
	store                        *fakeVideos
	ledger                       *orgstorage.Ledger
	orgID, courseID, id, learner string
}

func newVideoFixture(t *testing.T) *videoFixture {
	pool := testdb.New(t)
	ctx := context.Background()
	f := &videoFixture{t: t, pool: pool, repo: NewRepo(pool), store: &fakeVideos{objects: map[string]VideoObject{}}}
	f.orgID, _, f.courseID = seedCourseFixture(t, ctx, pool)
	section := f.scan(`INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'One', 0) RETURNING id`, f.courseID)
	f.id = f.scan(`INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'Clip', 'video', 0) RETURNING id`, f.courseID, section)
	f.learner = f.scan(`INSERT INTO users (email, name) VALUES ('viewer@` + testdomain.Domain + `', 'V') RETURNING id`)
	f.scan(`INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2) RETURNING id`, f.learner, f.courseID)
	f.ledger = orgstorage.NewLedger(pool, entitlements.NewService(entitlements.NewRepo(pool), f.orgID), f.orgID)
	f.svc = NewService(f.repo, &storage.NoopClient{}, nil, &config.Config{VideoMaxUploadBytes: 1 << 30}, nil, f.ledger)
	f.svc.SetVideoStore(f.store)
	return f
}

func (f *videoFixture) scan(sql string, args ...any) string {
	f.t.Helper()
	var v string
	if err := f.pool.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		f.t.Fatalf("%s: %v", sql, err)
	}
	return v
}

func (f *videoFixture) start(size int64) (VideoUploadTicket, string) {
	f.t.Helper()
	ticket, err := f.svc.StartVideoUpload(context.Background(), f.orgID, f.id, VideoUploadRequest{MimeType: "video/mp4", SizeBytes: size, DurationSeconds: 100})
	if err != nil {
		f.t.Fatal(err)
	}
	return ticket, ticket.UploadFields["key"]
}

func (f *videoFixture) upload(size int64) string {
	f.t.Helper()
	ticket, key := f.start(size)
	f.store.objects[key] = VideoObject{Size: size, ContentType: "video/mp4", Head: []byte("\x00\x00\x00\x20ftypisom....")}
	v, err := f.svc.CompleteVideoUpload(context.Background(), f.orgID, f.id, ticket.UploadID)
	if err != nil || v.State != videoReady {
		f.t.Fatalf("complete = %+v, %v", v, err)
	}
	return key
}

func (f *videoFixture) used() int64 {
	f.t.Helper()
	used, err := f.ledger.Used(context.Background(), f.orgID)
	if err != nil {
		f.t.Fatal(err)
	}
	return used
}

func TestVideoUploadLifecycle(t *testing.T) {
	f := newVideoFixture(t)
	ctx := context.Background()

	ticket, bad := f.start(500)
	f.store.down = true
	if _, err := f.svc.CompleteVideoUpload(ctx, f.orgID, f.id, ticket.UploadID); !errors.Is(err, ErrVideoStorage) {
		t.Fatalf("storage outage: %v", err)
	}
	f.store.down = false
	f.store.objects[bad] = VideoObject{Size: 500, ContentType: "video/mp4", Head: []byte("<!DOCTYPE html>")}
	v, err := f.svc.CompleteVideoUpload(ctx, f.orgID, f.id, ticket.UploadID)
	if err != nil || v.State != videoFailed || v.ErrorMessage == "" || f.used() != 0 || !slices.Contains(f.store.deleted, bad) {
		t.Fatalf("fake video = %+v, %v, used %d", v, err, f.used())
	}

	first := f.upload(1000)
	if err := f.svc.SaveCaption(ctx, f.orgID, f.id, VideoCaption{Language: "en", Label: "English"}, "WEBVTT\n\n00:01.000 --> 00:02.000\nHi\n"); err != nil {
		t.Fatal(err)
	}
	managed, err := f.svc.ManageVideo(ctx, f.orgID, f.id)
	if err != nil || managed.Upload != nil || managed.Current == nil || len(managed.Current.Captions) != 1 {
		t.Fatalf("managed = %+v, %v", managed, err)
	}
	if _, _, err := f.repo.UpdateModule(ctx, f.orgID, CourseModule{ID: f.id, Title: "Renamed", Type: ModuleTypeVideo}); err != nil {
		t.Fatal(err)
	}
	if got := f.scan(`SELECT storage_key FROM course_modules WHERE id = $1`, f.id); got != first {
		t.Fatalf("renaming the lesson dropped its video: %q", got)
	}

	_, abandoned := f.start(700)
	second := f.upload(2000)
	if f.used() != 2000 || !slices.Contains(f.store.deleted, first) {
		t.Fatalf("used %d, deleted %v", f.used(), f.store.deleted)
	}
	if n := f.scan(`SELECT count(*)::text FROM lesson_videos WHERE storage_key = $1`, first); n != "0" {
		t.Fatal("the replaced video record stayed")
	}

	if _, err := f.pool.Exec(ctx, `UPDATE lesson_videos SET updated_at = now() - interval '2 days'`); err != nil {
		t.Fatal(err)
	}
	if err := NewVideoSweep(f.svc).Handle(ctx, jobs.Job{}); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(f.store.deleted, abandoned) || slices.Contains(f.store.deleted, second) {
		t.Fatalf("sweep deleted %v", f.store.deleted)
	}
	if left := f.scan(`SELECT string_agg(storage_key, ',') FROM lesson_videos`); left != second {
		t.Fatalf("left = %s", left)
	}
}

func TestVideoPlaybackNeedsAccess(t *testing.T) {
	f := newVideoFixture(t)
	ctx := context.Background()
	f.upload(1000)
	if v, err := f.svc.LessonVideo(ctx, f.orgID, f.learner, f.id); err != nil || !strings.Contains(v.URL, "/videos/") {
		t.Fatalf("enrolled learner: %+v, %v", v, err)
	}
	stranger := f.scan(`INSERT INTO users (email, name) VALUES ('stranger@` + testdomain.Domain + `', 'S') RETURNING id`)
	if _, err := f.svc.LessonVideo(ctx, f.orgID, stranger, f.id); !errors.Is(err, ErrForbidden) {
		t.Fatalf("stranger: %v", err)
	}
	if _, err := f.svc.CaptionBody(ctx, f.orgID, stranger, f.id, "en"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("stranger captions: %v", err)
	}
	other := f.scan(`INSERT INTO organizations (slug, name) VALUES ('other-org', 'Other') RETURNING id`)
	if _, err := f.svc.LessonVideo(ctx, other, f.learner, f.id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other tenant: %v", err)
	}
	if _, err := f.svc.ManageVideo(ctx, other, f.id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other tenant's author: %v", err)
	}
	f.store.down = true
	if _, err := f.svc.LessonVideo(ctx, f.orgID, f.learner, f.id); !errors.Is(err, ErrVideoStorage) {
		t.Fatalf("outage: %v", err)
	}
}

func TestRecordWatchCapsTimeAndCompletes(t *testing.T) {
	f := newVideoFixture(t)
	ctx := context.Background()
	f.upload(1000)
	beat := func(watched, position, furthest int) WatchState {
		t.Helper()
		s, err := f.svc.RecordWatch(ctx, f.orgID, f.learner, f.id, WatchBeat{WatchedSeconds: watched, PositionSeconds: position, FurthestSeconds: furthest})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := beat(20, 20, 20); s.WatchedSeconds != 20 || s.Completed {
		t.Fatalf("first beat = %+v", s)
	}
	if s := beat(5000, 95, 95); s.WatchedSeconds > 22 || s.FurthestSeconds != 95 || s.Completed {
		t.Fatalf("a forged beat counted: %+v", s)
	}
	if _, err := f.pool.Exec(ctx, `UPDATE lesson_watch SET updated_at = now() - interval '30 seconds'`); err != nil {
		t.Fatal(err)
	}
	if s := beat(30, 500, 10); !s.Completed || s.FurthestSeconds != 95 {
		t.Fatalf("watched enough = %+v", s)
	}
	beat(1, 12, 12)
	if got := f.scan(`SELECT status || ':' || last_position_seconds FROM module_progress WHERE user_id = $1`, f.learner); got != "completed:12" {
		t.Fatalf("progress = %s", got)
	}

	videos, total, err := f.repo.VideoDropOff(ctx, f.orgID, f.courseID, 10, 0)
	if err != nil || total != 1 || len(videos) != 1 {
		t.Fatalf("drop-off = %+v, %d, %v", videos, total, err)
	}
	if v := videos[0]; v.Viewers != 1 || !slices.Equal(v.Reached, []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}) {
		t.Fatalf("drop-off = %+v", v)
	}
}
