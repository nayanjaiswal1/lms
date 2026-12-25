package courses

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/nayanjaiswal1/kit/storage"
)

const (
	videoBucketSuffix = "-videos"
	videoProbeTTL     = 5 * time.Minute
	videoProbeTimeout = 30 * time.Second
	videoHeadBytes    = 512
)

type VideoObject struct {
	Size        int64
	ContentType string
	Head        []byte
}

type VideoStore interface {
	PresignedPost(ctx context.Context, key, mimeType string, maxBytes int64) (string, map[string]string, error)
	PresignedGetURL(ctx context.Context, key string, ttl time.Duration) (string, error)
	Delete(ctx context.Context, key string) error
	Probe(ctx context.Context, key string) (VideoObject, error)
}

type bucketVideoStore struct {
	*storage.MinioClient
	internal *storage.MinioClient
	http     *http.Client
}

func NewVideoStore(ctx context.Context, cfg storage.Config) (VideoStore, error) {
	bucket := cfg.Bucket + videoBucketSuffix
	cfg.Bucket, cfg.PrivateBucket = bucket, bucket
	public, err := storage.NewMinioClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("courses: video store: %w", err)
	}
	private, err := storage.NewPrivateMinioClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("courses: video store: %w", err)
	}
	cfg.PublicEndpoint, cfg.PublicUseSSL = cfg.Endpoint, cfg.UseSSL
	internal, err := storage.NewMinioClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("courses: video store: %w", err)
	}
	if err := private.EnsureBucket(ctx); err != nil {
		slog.ErrorContext(ctx, "courses: video bucket is not ready, video uploads will fail", "bucket", bucket, "error", err)
	}
	return &bucketVideoStore{MinioClient: public, internal: internal, http: &http.Client{Timeout: videoProbeTimeout}}, nil
}

func (s *bucketVideoStore) Probe(ctx context.Context, key string) (VideoObject, error) {
	url, err := s.internal.PresignedGetURL(ctx, key, videoProbeTTL)
	if err != nil {
		return VideoObject{}, err
	}
	return probeURL(ctx, s.http, url)
}

func probeURL(ctx context.Context, client *http.Client, url string) (VideoObject, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return VideoObject{}, errors.New("courses: probe video: invalid object URL")
	}
	req.Header.Set("Range", "bytes=0-"+strconv.Itoa(videoHeadBytes-1))
	resp, err := client.Do(req)
	if err != nil {
		return VideoObject{}, errors.New("courses: probe video: storage did not answer")
	}
	defer func() { _ = resp.Body.Close() }()
	switch resp.StatusCode {
	case http.StatusOK, http.StatusPartialContent:
	case http.StatusNotFound:
		return VideoObject{}, storage.ErrObjectNotFound
	default:
		return VideoObject{}, fmt.Errorf("courses: probe video: storage answered %d", resp.StatusCode)
	}
	obj := VideoObject{Size: resp.ContentLength, ContentType: resp.Header.Get("Content-Type")}
	if resp.StatusCode == http.StatusPartialContent {
		_, total, _ := strings.Cut(resp.Header.Get("Content-Range"), "/")
		if obj.Size, err = strconv.ParseInt(total, 10, 64); err != nil {
			return VideoObject{}, fmt.Errorf("courses: probe video: read object size: %w", err)
		}
	}
	if obj.Head, err = io.ReadAll(io.LimitReader(resp.Body, videoHeadBytes)); err != nil {
		return VideoObject{}, fmt.Errorf("courses: probe video: %w", err)
	}
	return obj, nil
}
