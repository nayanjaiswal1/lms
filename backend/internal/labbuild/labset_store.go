package labbuild

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/mindforge/backend/internal/storage"
)

const LabsetKeyPrefix = "labsets/"

const platformLabKind = "debug"

var ErrLabsetNotPublished = errors.New("labbuild: no labset has been published for this lab runtime")

func LabsetKey(runtimeID string) string { return LabsetKeyPrefix + runtimeID + ".tar.gz" }

func PublishLabset(ctx context.Context, store storage.PrivateStore, dir string) (key string, m *Labset, err error) {
	m, err = ReadLabset(dir)
	if err != nil {
		return "", nil, fmt.Errorf("labbuild.PublishLabset: %w", err)
	}
	var entries []tarEntry
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil || d.IsDir() {
			return werr
		}
		rel, rerr := filepath.Rel(dir, p)
		if rerr != nil {
			return rerr
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		entries = append(entries, tarEntry{Name: filepath.ToSlash(rel), Data: data, Mode: 0o600})
		return nil
	})
	if err != nil {
		return "", nil, fmt.Errorf("labbuild.PublishLabset: read %s: %w", dir, err)
	}
	tgz, err := packTarGz(entries)
	if err != nil {
		return "", nil, fmt.Errorf("labbuild.PublishLabset: %w", err)
	}
	key = LabsetKey(m.RuntimeID)
	if err := store.Upload(ctx, key, "application/gzip", bytes.NewReader(tgz), int64(len(tgz))); err != nil {
		return "", nil, fmt.Errorf("labbuild.PublishLabset: upload: %w", err)
	}
	return key, m, nil
}

func (s *Service) ImportPublishedLabset(ctx context.Context) (*ImportResult, string, error) {
	runtimeID, err := s.runtimeID(ctx, platformLabKind)
	if err != nil {
		return nil, "", fmt.Errorf("labbuild.ImportPublishedLabset: %w", err)
	}
	data, err := s.store.Download(ctx, LabsetKey(runtimeID))
	if err != nil {
		slog.Warn("labbuild: no published labset", "runtime_id", runtimeID, "error", err)
		return nil, runtimeID, fmt.Errorf("%w (this environment's runtime id is %s)", ErrLabsetNotPublished, runtimeID)
	}
	files, err := readTar(data)
	if err != nil {
		return nil, runtimeID, fmt.Errorf("%w: %v", ErrLabsetCorrupt, err)
	}
	tmp, err := os.MkdirTemp("", "mf-labset-")
	if err != nil {
		return nil, runtimeID, fmt.Errorf("labbuild.ImportPublishedLabset: %w", err)
	}
	defer os.RemoveAll(tmp)
	for name, content := range files {
		dst := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return nil, runtimeID, fmt.Errorf("labbuild.ImportPublishedLabset: %w", err)
		}
		if err := os.WriteFile(dst, content, 0o600); err != nil {
			return nil, runtimeID, fmt.Errorf("labbuild.ImportPublishedLabset: %w", err)
		}
	}
	res, err := s.ImportLabset(ctx, tmp, ImportOptions{ExpectRuntimeID: runtimeID})
	return res, runtimeID, err
}
