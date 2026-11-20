// Package release builds the immutable, content-addressed artifact of one
// course folder: a manifest (every file with sha256 + size, entity summary),
// a bundle digest over the canonical manifest bytes, and a deterministic
// tar.gz archive. Same folder => identical digest and archive bytes.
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
	"sort"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/generator"
)

// SchemaVersion is the manifest/bundle layout version.
const SchemaVersion = bundle.SchemaVersion

// File is one manifest file entry.
type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int    `json:"size"`
}

// Entity is one stable-key entity of the course.
type Entity struct {
	Kind      string `json:"kind"`
	StableKey string `json:"stable_key"`
}

// Manifest describes a bundle. Its canonical JSON bytes define the digest.
type Manifest struct {
	SchemaVersion int      `json:"schema_version"`
	Course        string   `json:"course"`
	Files         []File   `json:"files"`
	Entities      []Entity `json:"entities"`
}

// Bundle is the result of Build.
type Bundle struct {
	Manifest      Manifest
	ManifestBytes []byte // canonical JSON the digest is computed over
	Digest        string // "sha256:<hex>"
	Archive       []byte // deterministic tar.gz
}

// Build validates the folder (it must convert to the canonical model and
// render through the generator) and packs it. Any validation error fails the build.
func Build(t bundle.Tree) (Bundle, error) {
	c, err := bundle.ToCanonical(t)
	if err != nil {
		return Bundle{}, fmt.Errorf("release.Build: %w", err)
	}
	if len(c.Docs) == 0 {
		return Bundle{}, fmt.Errorf("release.Build: bundle has no documents")
	}
	var errs []error
	for _, d := range c.Docs {
		com := d.Common()
		if err := d.Validate(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", com.IDKey, err))
		}
		if com.Course != c.Meta.Slug {
			errs = append(errs, fmt.Errorf("%s: course %q does not match course.yaml slug %q", com.IDKey, com.Course, c.Meta.Slug))
		}
	}
	if err := generator.ValidateSectionGroups(c.Docs); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return Bundle{}, fmt.Errorf("release.Build: invalid bundle:\n%w", errors.Join(errs...))
	}
	if _, err := generator.Render(c.Docs, c.Meta); err != nil {
		return Bundle{}, fmt.Errorf("release.Build: render: %w", err)
	}

	m := Manifest{SchemaVersion: SchemaVersion, Course: c.Meta.Slug, Files: []File{}, Entities: []Entity{}}
	for _, d := range c.Docs {
		m.Entities = append(m.Entities, Entity{Kind: string(d.Kind), StableKey: d.Common().IDKey})
	}
	sort.Slice(m.Entities, func(i, j int) bool {
		a, b := m.Entities[i], m.Entities[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.StableKey < b.StableKey
	})
	paths := make([]string, 0, len(t))
	for p := range t {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		sum := sha256.Sum256(t[p])
		m.Files = append(m.Files, File{Path: p, SHA256: hex.EncodeToString(sum[:]), Size: len(t[p])})
	}

	mb, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Bundle{}, fmt.Errorf("release.Build: manifest: %w", err)
	}
	mb = append(mb, '\n')
	sum := sha256.Sum256(mb)
	arch, err := archive(t, paths, mb)
	if err != nil {
		return Bundle{}, err
	}
	return Bundle{Manifest: m, ManifestBytes: mb, Digest: "sha256:" + hex.EncodeToString(sum[:]), Archive: arch}, nil
}

// archive packs manifest.json first, then files in sorted order, with zeroed
// metadata and a fixed gzip header.
func archive(t bundle.Tree, paths []string, manifest []byte) ([]byte, error) {
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("release.Build: gzip: %w", err)
	}
	gz.Header = gzip.Header{OS: 255} // zero ModTime, no name
	tw := tar.NewWriter(gz)
	add := func(name string, b []byte) error {
		h := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(b)), Typeflag: tar.TypeReg, Format: tar.FormatPAX}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		_, err := tw.Write(b)
		return err
	}
	if err := add("manifest.json", manifest); err != nil {
		return nil, fmt.Errorf("release.Build: tar: %w", err)
	}
	for _, p := range paths {
		if err := add(p, t[p]); err != nil {
			return nil, fmt.Errorf("release.Build: tar %s: %w", p, err)
		}
	}
	if err := tw.Close(); err != nil {
		return nil, fmt.Errorf("release.Build: tar: %w", err)
	}
	if err := gz.Close(); err != nil {
		return nil, fmt.Errorf("release.Build: gzip: %w", err)
	}
	return buf.Bytes(), nil
}
