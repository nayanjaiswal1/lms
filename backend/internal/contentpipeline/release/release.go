// Package release builds the immutable, content-addressed artifact of one
// course folder: a manifest (every file with sha256 + size, entity summary),
// a bundle digest over the canonical manifest bytes, and a deterministic
// tar.gz archive. Same folder => identical digest and archive bytes.
//
// The digest is the sha256 of the canonical manifest bytes, NOT of the tgz:
// tar/gzip output is deterministic for one toolchain but its bytes are not
// content-addressed. A consumer verifies a received archive by unpacking it and
// checking every file's sha256/size against the manifest, and the manifest
// bytes against the digest.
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
	"regexp"
	"sort"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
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

// Entity is one stable-key entity of the course with the id the generator
// emits for it (same canonical.ID derivation). Kinds: course, section, module,
// lab, task, question. A task's stable_key is "<lab key>#<task key>", a
// question's "<quiz key>#<question key>"; a section's is "<course>/<section>".
type Entity struct {
	Kind      string `json:"kind"`
	StableKey string `json:"stable_key"`
	ID        string `json:"id"`
}

// LabBlock is a platform lab block version pinned by a recipe.
type LabBlock struct {
	Block string `json:"block"` // "key@version"
	ID    string `json:"id"`    // canonical.LabBlockVersionID
}

// Lab is the runtime a lab declares. Image is the lab.yaml environment, a
// tag; ImageDigest stays empty until a digest is recorded in the model (none
// is today, see Manifest.UnpinnedImages).
type Lab struct {
	StableKey   string `json:"stable_key"`
	Runtime     string `json:"runtime"` // lab_type
	Image       string `json:"image,omitempty"`
	ImageDigest string `json:"image_digest,omitempty"`
}

// Manifest describes a bundle. Its canonical JSON bytes define the digest.
type Manifest struct {
	SchemaVersion    int    `json:"schema_version"`
	GeneratorVersion string `json:"generator_version"`
	// IDNamespace is empty in a built bundle (first-party ids). The ingest
	// service records the tenant namespace it rendered with in the stored copy.
	IDNamespace string            `json:"id_namespace,omitempty"`
	Course      string            `json:"course"`
	Files       []File            `json:"files"`
	Entities    []Entity          `json:"entities"`
	Aliases     []canonical.Alias `json:"aliases"`
	LabBlocks   []LabBlock        `json:"lab_blocks"`
	Labs        []Lab             `json:"labs"`
	// UnpinnedImages lists lab images referenced by tag only: the model holds
	// no digest, so none is invented.
	UnpinnedImages []string `json:"unpinned_images"`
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
	if _, err := generator.Render(c.Docs, c.Meta, generator.Options{}); err != nil {
		return Bundle{}, fmt.Errorf("release.Build: render: %w", err)
	}

	if err := checkI18n(c); err != nil {
		return Bundle{}, fmt.Errorf("release.Build: %w", err)
	}
	// Canonical-form check: fields that never reach SQL (solution_script,
	// source, ordering, comments) would otherwise change the digest without
	// changing the rendered rows. Re-serialising the parsed model must give
	// back exactly the submitted bytes.
	if err := checkCanonicalForm(c, t); err != nil {
		return Bundle{}, fmt.Errorf("release.Build: %w", err)
	}
	m, err := manifestFor(c)
	if err != nil {
		return Bundle{}, fmt.Errorf("release.Build: %w", err)
	}
	m.Files = []File{}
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

// localeRe mirrors module_translations_locale_check.
var localeRe = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$`)

func checkI18n(c bundle.Course) error {
	lessons := map[string]bool{}
	for _, d := range c.Docs {
		if d.Kind == canonical.KindLesson {
			lessons[d.Lesson.IDKey] = true
		}
	}
	var errs []error
	for p, body := range c.I18n {
		lang, rest, ok := strings.Cut(p, "/")
		key := strings.TrimSuffix(rest, ".md")
		if !ok || !localeRe.MatchString(lang) || key == rest || !lessons[key] || len(bytes.TrimSpace(body)) == 0 {
			errs = append(errs, fmt.Errorf("i18n/%s: want i18n/<lang>/<lesson stable_key>.md naming an existing lesson", p))
		}
	}
	sort.Slice(errs, func(i, j int) bool { return errs[i].Error() < errs[j].Error() })
	return errors.Join(errs...)
}

func checkCanonicalForm(c bundle.Course, t bundle.Tree) error {
	back, err := bundle.FromCanonical(c)
	if err != nil {
		return fmt.Errorf("re-serialise: %w", err)
	}
	var bad []string
	for p, b := range t {
		if g, ok := back[p]; !ok || !bytes.Equal(b, g) {
			bad = append(bad, p)
		}
	}
	for p := range back {
		if _, ok := t[p]; !ok {
			bad = append(bad, p)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	sort.Strings(bad)
	if len(bad) > 10 {
		bad = append(bad[:10], "...")
	}
	return fmt.Errorf("bundle is not in canonical form (re-run the converter): %s", strings.Join(bad, ", "))
}

func manifestFor(c bundle.Course) (Manifest, error) {
	slug := c.Meta.Slug
	m := Manifest{
		SchemaVersion: SchemaVersion, GeneratorVersion: generator.Version, Course: slug,
		Entities: []Entity{{"course", slug, canonical.ID(slug, "course")}},
		Aliases:  []canonical.Alias{}, LabBlocks: []LabBlock{}, Labs: []Lab{}, UnpinnedImages: []string{},
	}
	sections := map[string]bool{}
	blocks := map[string]string{}
	images := map[string]bool{}
	add := func(kind, key, idKey, suffix string) {
		m.Entities = append(m.Entities, Entity{kind, key, canonical.ID(idKey, suffix)})
	}
	addLab := func(key string, l *canonical.LabSpec) {
		add("lab", key, key, "lab")
		lab := Lab{StableKey: key, Runtime: l.LabType, Image: l.Environment}
		m.Labs = append(m.Labs, lab)
		if l.Environment != "" {
			images[l.Environment] = true
		}
		for _, t := range l.Tasks {
			add("task", key+"#"+t.IDKey, key, "task:"+t.IDKey)
		}
		if l.RecipeSpec != nil {
			for _, b := range l.RecipeSpec.Blocks {
				k, v, _ := strings.Cut(b.Block, "@")
				blocks[b.Block] = canonical.LabBlockVersionID(k, v)
			}
		}
	}
	for _, d := range c.Docs {
		com := d.Common()
		if sk := slug + "/" + com.Section; !sections[sk] {
			sections[sk] = true
			add("section", sk, sk, "section")
		}
		add("module", com.IDKey, com.IDKey, "module")
		switch d.Kind {
		case canonical.KindLesson:
			if d.Lesson.Lab != nil {
				addLab(com.IDKey, d.Lesson.Lab)
			}
		case canonical.KindLab:
			addLab(com.IDKey, &d.Lab.LabSpec)
		case canonical.KindQuiz:
			for _, q := range d.Quiz.Questions {
				add("question", com.IDKey+"#"+q.IDKey, com.IDKey, "question:"+q.IDKey)
			}
		}
	}
	sort.Slice(m.Entities, func(i, j int) bool {
		a, b := m.Entities[i], m.Entities[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.StableKey < b.StableKey
	})
	sort.Slice(m.Labs, func(i, j int) bool { return m.Labs[i].StableKey < m.Labs[j].StableKey })
	for b, id := range blocks {
		m.LabBlocks = append(m.LabBlocks, LabBlock{Block: b, ID: id})
	}
	sort.Slice(m.LabBlocks, func(i, j int) bool { return m.LabBlocks[i].Block < m.LabBlocks[j].Block })
	for img := range images {
		m.UnpinnedImages = append(m.UnpinnedImages, img)
	}
	sort.Strings(m.UnpinnedImages)

	known := map[string]bool{}
	for _, e := range m.Entities {
		known[e.StableKey] = true
	}
	var errs []error
	from := map[string]bool{}
	for _, a := range c.Meta.Aliases {
		switch {
		case a.FromKey == "" || a.ToKey == "":
			errs = append(errs, fmt.Errorf("alias %+v: from_key and to_key are required", a))
		case known[a.FromKey]:
			errs = append(errs, fmt.Errorf("alias from_key %q still exists", a.FromKey))
		case !known[a.ToKey]:
			errs = append(errs, fmt.Errorf("alias to_key %q does not exist", a.ToKey))
		case from[a.FromKey]:
			errs = append(errs, fmt.Errorf("alias from_key %q is declared twice", a.FromKey))
		}
		from[a.FromKey] = true
	}
	if len(errs) > 0 {
		return Manifest{}, fmt.Errorf("invalid aliases:\n%w", errors.Join(errs...))
	}
	m.Aliases = append(m.Aliases, c.Meta.Aliases...)
	sort.Slice(m.Aliases, func(i, j int) bool { return m.Aliases[i].FromKey < m.Aliases[j].FromKey })
	return m, nil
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

// WithNamespace returns a copy of m recording ns, with every entity id
// re-derived under it (same derivation as manifestFor and the generator).
func (m Manifest) WithNamespace(ns string) Manifest {
	out := m
	out.IDNamespace = ns
	out.Entities = make([]Entity, len(m.Entities))
	for i, e := range m.Entities {
		key, suffix := ns+e.StableKey, e.Kind
		if e.Kind == "task" || e.Kind == "question" {
			parent, child, _ := strings.Cut(e.StableKey, "#")
			key, suffix = ns+parent, e.Kind+":"+child
		}
		e.ID = canonical.ID(key, suffix)
		out.Entities[i] = e
	}
	return out
}
