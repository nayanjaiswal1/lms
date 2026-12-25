package courses

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nayanjaiswal1/kit/storage"
)

func TestProbeURLReadsSizeAndTellsMissingFromOutage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		case "/down":
			w.WriteHeader(http.StatusBadGateway)
		default:
			w.Header().Set("Content-Type", "video/mp4")
			http.ServeContent(w, r, "", fixedTime, strings.NewReader(strings.Repeat("x", 4096)))
		}
	}))
	defer srv.Close()
	obj, err := probeURL(context.Background(), srv.Client(), srv.URL+"/ok")
	if err != nil || obj.Size != 4096 || len(obj.Head) != videoHeadBytes || obj.ContentType != "video/mp4" {
		t.Fatalf("probe = %+v, %v", obj, err)
	}
	if _, err := probeURL(context.Background(), srv.Client(), srv.URL+"/missing"); !errors.Is(err, storage.ErrObjectNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := probeURL(context.Background(), srv.Client(), srv.URL+"/down"); err == nil || errors.Is(err, storage.ErrObjectNotFound) {
		t.Fatalf("outage: %v", err)
	}
}

func TestLooksLikeVideo(t *testing.T) {
	for name, c := range map[string]struct {
		mime, head string
		want       bool
	}{
		"mp4":           {"video/mp4", "\x00\x00\x00\x20ftypisom....", true},
		"quicktime":     {"video/mp4", "\x00\x00\x00\x20ftypqt  ....", false},
		"html as mp4":   {"video/mp4", "<!DOCTYPE html><html>", false},
		"webm":          {"video/webm", "\x1a\x45\xdf\xa3....\x42\x82\x84webm", true},
		"mkv as webm":   {"video/webm", "\x1a\x45\xdf\xa3....\x42\x82\x88matroska", false},
		"mp4 as webm":   {"video/webm", "\x00\x00\x00\x20ftypisom....", false},
		"truncated mp4": {"video/mp4", "\x00\x00", false},
	} {
		if got := looksLikeVideo(c.mime, []byte(c.head)); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestNormalizeVTT(t *testing.T) {
	ok, err := normalizeVTT("\uFEFFWEBVTT - Lesson\r\n\r\nNOTE hi\r\n\r\n1\r\n00:01.000 --> 00:04.000 align:start\r\nHello\r\n\r\n01:00:00.000 --> 01:00:01.500\r\nBye\r\n")
	if err != nil || strings.Contains(ok, "\r") || !strings.HasPrefix(ok, "WEBVTT") {
		t.Fatalf("valid file: %q, %v", ok, err)
	}
	for name, body := range map[string]string{
		"srt":       "1\n00:00:01,000 --> 00:00:04,000\nHello\n",
		"no cues":   "WEBVTT\n\nNOTE nothing\n",
		"backwards": "WEBVTT\n\n00:04.000 --> 00:01.000\nHello\n",
		"bad time":  "WEBVTT\n\n00:01 --> 00:04\nHello\n",
		"not utf-8": "WEBVTT\n\n00:01.000 --> 00:04.000\n\xff\xfe\n",
		"too big":   "WEBVTT\n\n00:01.000 --> 00:04.000\n" + strings.Repeat("a", maxCaptionBytes),
	} {
		var invalid ValidationError
		if _, err := normalizeVTT(body); !errors.As(err, &invalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
