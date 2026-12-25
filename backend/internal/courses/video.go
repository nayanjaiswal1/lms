package courses

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/storage"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/orgstorage"
)

const (
	HandlerVideoSweep = "courses.video_sweep"

	videoUploading = "uploading"
	videoReady     = "ready"
	videoFailed    = "failed"

	videoPlaybackTTL     = 30 * time.Minute
	videoUploadGrace     = time.Hour
	videoFailedRetention = 24 * time.Hour
	videoSweepBatch      = 50
	maxVideoSeconds      = 24 * 60 * 60
)

var ErrVideoStorage = errors.New("courses: video storage unavailable")

type VideoUpload struct {
	ID           string    `json:"id"`
	State        string    `json:"state"`
	ErrorMessage string    `json:"error_message"`
	CreatedAt    time.Time `json:"created_at"`

	orgID       string
	moduleID    *string
	storageKey  string
	contentType string
	size        int64
	duration    int
}

type VideoUploadRequest struct {
	MimeType        string `json:"mime_type"`
	SizeBytes       int64  `json:"size_bytes"`
	DurationSeconds int    `json:"duration_seconds"`
}

type VideoUploadTicket struct {
	UploadID     string            `json:"upload_id"`
	UploadURL    string            `json:"upload_url"`
	UploadFields map[string]string `json:"upload_fields"`
}

type VideoCaption struct {
	Language string `json:"language"`
	Label    string `json:"label"`
}

type LessonVideo struct {
	URL             string         `json:"url"`
	ExpiresAt       time.Time      `json:"expires_at"`
	DurationSeconds *int           `json:"duration_seconds"`
	Captions        []VideoCaption `json:"captions"`
}

type ManagedVideo struct {
	Current        *LessonVideo `json:"current"`
	Upload         *VideoUpload `json:"upload"`
	CaptionsUsable bool         `json:"captions_usable"`
	MaxUploadBytes int64        `json:"max_upload_bytes"`
}

func isVideoKey(key string) bool { return strings.Contains(key, "/videos/") }

func isManagedVideo(m CourseModule) bool {
	return m.StorageKey != nil && isVideoKey(*m.StorageKey)
}

func (s *Service) SetVideoStore(store VideoStore) { s.videos = store }

func (s *Service) videoModule(ctx context.Context, orgID, moduleID string) (CourseModule, error) {
	m, err := s.repo.GetModule(ctx, orgID, moduleID)
	if err != nil {
		return CourseModule{}, err
	}
	if m.Type != ModuleTypeVideo {
		return CourseModule{}, ValidationError{Field: "module", Message: "This lesson is not a video lesson."}
	}
	return m, nil
}

func (s *Service) StartVideoUpload(ctx context.Context, orgID, moduleID string, req VideoUploadRequest) (VideoUploadTicket, error) {
	if s.videos == nil {
		return VideoUploadTicket{}, ErrVideoStorage
	}
	if req.MimeType != "video/mp4" && req.MimeType != "video/webm" {
		return VideoUploadTicket{}, ValidationError{Field: "mime_type", Message: "Upload an MP4 or WebM video."}
	}
	if req.SizeBytes <= 0 || req.SizeBytes > s.cfg.VideoMaxUploadBytes {
		return VideoUploadTicket{}, ValidationError{Field: "size_bytes", Message: fmt.Sprintf("The video must be smaller than %d MB.", s.cfg.VideoMaxUploadBytes>>20)}
	}
	if req.DurationSeconds < 1 || req.DurationSeconds > maxVideoSeconds {
		return VideoUploadTicket{}, ValidationError{Field: "duration_seconds", Message: "The video must be between 1 second and 24 hours long."}
	}
	if _, err := s.videoModule(ctx, orgID, moduleID); err != nil {
		return VideoUploadTicket{}, fmt.Errorf("courses.StartVideoUpload: %w", err)
	}
	key := "orgs/" + orgID + "/videos/" + moduleID + "/" + authtoken.RandomHex(16) + mimeExtension(req.MimeType)
	url, fields, err := s.videos.PresignedPost(ctx, key, req.MimeType, req.SizeBytes)
	if err != nil {
		return VideoUploadTicket{}, fmt.Errorf("courses.StartVideoUpload: %w: %w", ErrVideoStorage, err)
	}
	if err := s.reserve(ctx, orgID, key, req.SizeBytes); err != nil {
		return VideoUploadTicket{}, fmt.Errorf("courses.StartVideoUpload: %w", err)
	}
	id, err := s.repo.insertVideoUpload(ctx, orgID, moduleID, key, req)
	if err != nil {
		s.discard(ctx, orgID, key)
		return VideoUploadTicket{}, err
	}
	return VideoUploadTicket{UploadID: id, UploadURL: url, UploadFields: fields}, nil
}

func (s *Service) CompleteVideoUpload(ctx context.Context, orgID, moduleID, uploadID string) (VideoUpload, error) {
	v, err := s.repo.getVideoUpload(ctx, orgID, moduleID, uploadID)
	if err != nil {
		return VideoUpload{}, err
	}
	return s.finishVideo(ctx, v)
}

func (s *Service) finishVideo(ctx context.Context, v VideoUpload) (VideoUpload, error) {
	if v.State != videoUploading {
		return v, nil
	}
	if s.videos == nil {
		return VideoUpload{}, ErrVideoStorage
	}
	obj, err := s.videos.Probe(ctx, v.storageKey)
	missing := errors.Is(err, storage.ErrObjectNotFound)
	if err != nil && !missing {
		return VideoUpload{}, fmt.Errorf("courses.finishVideo: %w: %w", ErrVideoStorage, err)
	}
	problem := "The upload did not finish. Upload the video again."
	if !missing {
		problem = videoProblem(v, obj)
	}
	done, removeKey, err := s.repo.settleVideoUpload(ctx, v, problem)
	if err != nil {
		return VideoUpload{}, err
	}
	s.DeleteAssetObject(ctx, removeKey)
	return done, nil
}

func videoProblem(v VideoUpload, obj VideoObject) string {
	if obj.Size != v.size {
		return "The stored file does not match the file you picked. Upload the video again."
	}
	if obj.ContentType != v.contentType || !looksLikeVideo(v.contentType, obj.Head) {
		return "This file is not a playable MP4 or WebM video."
	}
	return ""
}

func looksLikeVideo(contentType string, head []byte) bool {
	if contentType == "video/webm" {
		return bytes.HasPrefix(head, []byte{0x1A, 0x45, 0xDF, 0xA3}) && bytes.Contains(head, []byte("webm"))
	}
	return len(head) >= 12 && string(head[4:8]) == "ftyp" && string(head[8:12]) != "qt  "
}

func (s *Service) ManageVideo(ctx context.Context, orgID, moduleID string) (ManagedVideo, error) {
	m, err := s.videoModule(ctx, orgID, moduleID)
	if err != nil {
		return ManagedVideo{}, fmt.Errorf("courses.ManageVideo: %w", err)
	}
	out := ManagedVideo{CaptionsUsable: isManagedVideo(m), MaxUploadBytes: s.cfg.VideoMaxUploadBytes}
	if m.StorageKey != nil && *m.StorageKey != "" {
		video, err := s.signVideo(ctx, m)
		if err != nil {
			return ManagedVideo{}, fmt.Errorf("courses.ManageVideo: %w", err)
		}
		out.Current = &video
	}
	latest, err := s.repo.latestVideoUpload(ctx, orgID, moduleID)
	if err != nil {
		return ManagedVideo{}, err
	}
	if latest != nil && latest.State != videoReady {
		out.Upload = latest
	}
	return out, nil
}

func (s *Service) LessonVideo(ctx context.Context, orgID, userID, moduleID string) (LessonVideo, error) {
	m, err := s.checkEnrolled(ctx, orgID, userID, moduleID)
	if err != nil {
		return LessonVideo{}, fmt.Errorf("courses.LessonVideo: %w", err)
	}
	if m.Type != ModuleTypeVideo || m.StorageKey == nil || *m.StorageKey == "" {
		return LessonVideo{}, ErrNotFound
	}
	return s.signVideo(ctx, m)
}

func (s *Service) signVideo(ctx context.Context, m CourseModule) (LessonVideo, error) {
	key := *m.StorageKey
	sign := s.store.PresignedGetURL
	if isVideoKey(key) {
		if s.videos == nil {
			return LessonVideo{}, ErrVideoStorage
		}
		sign = s.videos.PresignedGetURL
	}
	captions, err := s.repo.listCaptions(ctx, key)
	if err != nil {
		return LessonVideo{}, err
	}
	expires := time.Now().UTC().Add(videoPlaybackTTL)
	url, err := sign(ctx, key, videoPlaybackTTL)
	if err != nil {
		return LessonVideo{}, fmt.Errorf("courses.signVideo: %w: %w", ErrVideoStorage, err)
	}
	return LessonVideo{URL: url, ExpiresAt: expires, DurationSeconds: m.DurationSeconds, Captions: captions}, nil
}

type VideoSweep struct{ service *Service }

func NewVideoSweep(s *Service) *VideoSweep { return &VideoSweep{service: s} }

func (h *VideoSweep) Handle(ctx context.Context, _ jobs.Job) error {
	s := h.service
	if s.videos == nil {
		return ErrVideoStorage
	}
	stale, err := s.repo.staleVideoUploads(ctx)
	if err != nil {
		return err
	}
	for _, v := range stale {
		if v.State == videoUploading {
			if _, err := s.finishVideo(ctx, v); err != nil {
				slog.WarnContext(ctx, "courses: finish stale video upload", "video", v.ID, "error", err)
			}
			continue
		}
		if err := s.videos.Delete(ctx, v.storageKey); err != nil {
			slog.WarnContext(ctx, "courses: delete failed video", "video", v.ID, "error", err)
			continue
		}
		if err := s.repo.deleteFailedVideo(ctx, v.ID); err != nil {
			return err
		}
	}
	return nil
}

const videoUploadColumns = `id, state, error_message, created_at, org_id, module_id, storage_key, content_type, size_bytes, duration_seconds`

func scanVideoUpload(row pgx.CollectableRow) (VideoUpload, error) {
	var v VideoUpload
	err := row.Scan(&v.ID, &v.State, &v.ErrorMessage, &v.CreatedAt, &v.orgID, &v.moduleID, &v.storageKey, &v.contentType, &v.size, &v.duration)
	return v, err
}

func (r *Repo) insertVideoUpload(ctx context.Context, orgID, moduleID, key string, req VideoUploadRequest) (string, error) {
	var id string
	err := r.tx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`UPDATE lesson_videos SET state = $3, error_message = 'Replaced by a newer upload.', updated_at = now()
			 WHERE org_id = $1 AND module_id = $2 AND state = $4 RETURNING storage_key`,
			orgID, moduleID, videoFailed, videoUploading)
		if err != nil {
			return fmt.Errorf("supersede uploads: %w", err)
		}
		replaced, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("supersede uploads: %w", err)
		}
		for _, old := range replaced {
			if err := orgstorage.Release(ctx, tx, orgID, old); err != nil {
				return err
			}
		}
		return tx.QueryRow(ctx,
			`INSERT INTO lesson_videos (org_id, module_id, storage_key, content_type, size_bytes, duration_seconds)
			 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			orgID, moduleID, key, req.MimeType, req.SizeBytes, req.DurationSeconds).Scan(&id)
	})
	if err != nil {
		return "", fmt.Errorf("courses: insert video upload: %w", err)
	}
	return id, nil
}

func (r *Repo) getVideoUpload(ctx context.Context, orgID, moduleID, uploadID string) (VideoUpload, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+videoUploadColumns+` FROM lesson_videos
		WHERE id = $1 AND org_id = $2 AND module_id = $3`, uploadID, orgID, moduleID)
	if err != nil {
		return VideoUpload{}, fmt.Errorf("courses: get video upload: %w", err)
	}
	v, err := pgx.CollectExactlyOneRow(rows, scanVideoUpload)
	if errors.Is(err, pgx.ErrNoRows) {
		return VideoUpload{}, ErrNotFound
	}
	if err != nil {
		return VideoUpload{}, fmt.Errorf("courses: get video upload: %w", err)
	}
	return v, nil
}

func (r *Repo) latestVideoUpload(ctx context.Context, orgID, moduleID string) (*VideoUpload, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+videoUploadColumns+` FROM lesson_videos
		WHERE org_id = $1 AND module_id = $2 ORDER BY created_at DESC LIMIT 1`, orgID, moduleID)
	if err != nil {
		return nil, fmt.Errorf("courses: latest video upload: %w", err)
	}
	found, err := pgx.CollectRows(rows, scanVideoUpload)
	if err != nil {
		return nil, fmt.Errorf("courses: latest video upload: %w", err)
	}
	if len(found) == 0 {
		return nil, nil
	}
	return &found[0], nil
}

func (r *Repo) settleVideoUpload(ctx context.Context, v VideoUpload, problem string) (VideoUpload, string, error) {
	removeKey := ""
	err := r.tx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT state, error_message FROM lesson_videos WHERE id = $1 FOR UPDATE`, v.ID).
			Scan(&v.State, &v.ErrorMessage); err != nil {
			return fmt.Errorf("lock upload: %w", err)
		}
		if v.State != videoUploading {
			return nil
		}
		var oldKey *string
		if problem == "" {
			err := tx.QueryRow(ctx,
				`SELECT cm.storage_key FROM course_modules cm JOIN courses c ON c.id = cm.course_id
				 WHERE cm.id = $1 AND c.org_id = $2 AND cm.type = $3 AND cm.deleted_at IS NULL FOR UPDATE OF cm`,
				v.moduleID, v.orgID, ModuleTypeVideo).Scan(&oldKey)
			if errors.Is(err, pgx.ErrNoRows) {
				problem = "The lesson was removed or is no longer a video lesson."
			} else if err != nil {
				return fmt.Errorf("lock module: %w", err)
			}
		}
		v.State, v.ErrorMessage = videoReady, problem
		if problem != "" {
			v.State, removeKey = videoFailed, v.storageKey
			if err := orgstorage.Release(ctx, tx, v.orgID, v.storageKey); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE lesson_videos SET state = $2, error_message = $3, updated_at = now() WHERE id = $1`,
			v.ID, v.State, v.ErrorMessage); err != nil {
			return fmt.Errorf("set upload state: %w", err)
		}
		if problem != "" {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE course_modules SET storage_key = $2, duration_seconds = $3, updated_at = now() WHERE id = $1`,
			v.moduleID, v.storageKey, v.duration); err != nil {
			return fmt.Errorf("attach video: %w", err)
		}
		if oldKey == nil || *oldKey == "" {
			return nil
		}
		var err error
		removeKey, err = releaseModuleAsset(ctx, tx, v.orgID, *v.moduleID, *oldKey, false)
		return err
	})
	if err != nil {
		return VideoUpload{}, "", fmt.Errorf("courses: settle video upload: %w", err)
	}
	return v, removeKey, nil
}

func (r *Repo) staleVideoUploads(ctx context.Context) ([]VideoUpload, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+videoUploadColumns+` FROM lesson_videos
		WHERE (state = $1 AND updated_at < now() - make_interval(secs => $2))
		   OR (state = $3 AND updated_at < now() - make_interval(secs => $4))
		ORDER BY updated_at LIMIT $5`,
		videoUploading, videoUploadGrace.Seconds(), videoFailed, videoFailedRetention.Seconds(), videoSweepBatch)
	if err != nil {
		return nil, fmt.Errorf("courses: stale video uploads: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanVideoUpload)
	if err != nil {
		return nil, fmt.Errorf("courses: stale video uploads: %w", err)
	}
	return out, nil
}

func (r *Repo) deleteFailedVideo(ctx context.Context, id string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM lesson_videos WHERE id = $1 AND state = $2`, id, videoFailed); err != nil {
		return fmt.Errorf("courses: delete failed video: %w", err)
	}
	return nil
}
