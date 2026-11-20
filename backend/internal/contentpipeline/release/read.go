package release

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
)

// ReadArchive unpacks a bundle tar.gz produced by Build into its folder tree.
// The archive is untrusted: only regular files are accepted, sizes are bounded
// while reading (a gzip bomb never expands past the tree caps), every file is
// checked against manifest.json's sha256/size, no file may be missing from or
// absent in the manifest, and the tree passes bundle.CheckTree.
func ReadArchive(raw []byte) (bundle.Tree, error) {
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("release.ReadArchive: gzip: %w", err)
	}
	defer func() { _ = gz.Close() }() // read-only stream; nothing to flush
	tr := tar.NewReader(gz)
	t := bundle.Tree{}
	var manifest []byte
	var total int64
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("release.ReadArchive: tar: %w", err)
		}
		if h.Typeflag != tar.TypeReg {
			return nil, fmt.Errorf("release.ReadArchive: %s: only regular files are allowed", h.Name)
		}
		if len(t) >= bundle.MaxTreeFiles {
			return nil, fmt.Errorf("release.ReadArchive: more than %d files", bundle.MaxTreeFiles)
		}
		b, err := io.ReadAll(io.LimitReader(tr, bundle.MaxFileBytes+1))
		if err != nil {
			return nil, fmt.Errorf("release.ReadArchive: %s: %w", h.Name, err)
		}
		total += int64(len(b))
		if len(b) > bundle.MaxFileBytes || total > bundle.MaxTreeBytes {
			return nil, fmt.Errorf("release.ReadArchive: %s: exceeds the size limits", h.Name)
		}
		if h.Name == "manifest.json" {
			if manifest != nil {
				return nil, errors.New("release.ReadArchive: duplicate entry manifest.json")
			}
			manifest = b
			continue
		}
		if _, dup := t[h.Name]; dup {
			return nil, fmt.Errorf("release.ReadArchive: duplicate entry %s", h.Name)
		}
		t[h.Name] = b
	}
	if manifest == nil {
		return nil, errors.New("release.ReadArchive: no manifest.json")
	}
	var m Manifest
	if err := json.Unmarshal(manifest, &m); err != nil {
		return nil, fmt.Errorf("release.ReadArchive: manifest: %w", err)
	}
	if len(m.Files) != len(t) {
		return nil, fmt.Errorf("release.ReadArchive: manifest lists %d files, archive holds %d", len(m.Files), len(t))
	}
	for _, f := range m.Files {
		b, ok := t[f.Path]
		sum := sha256.Sum256(b)
		if !ok || len(b) != f.Size || hex.EncodeToString(sum[:]) != f.SHA256 {
			return nil, fmt.Errorf("release.ReadArchive: %s does not match the manifest", f.Path)
		}
	}
	if err := bundle.CheckTree(t); err != nil {
		return nil, fmt.Errorf("release.ReadArchive: %w", err)
	}
	return t, nil
}
