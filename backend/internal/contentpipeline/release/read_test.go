package release_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/release"
)

type entry struct {
	name string
	typ  byte
	body []byte
}

func reg(name, body string) entry { return entry{name, tar.TypeReg, []byte(body)} }

func manifestFor(files ...entry) entry {
	m := release.Manifest{}
	for _, f := range files {
		sum := sha256.Sum256(f.body)
		m.Files = append(m.Files, release.File{Path: f.name, SHA256: hex.EncodeToString(sum[:]), Size: len(f.body)})
	}
	b, _ := json.Marshal(m)
	return reg("manifest.json", string(b))
}

func pack(t *testing.T, entries ...entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		h := &tar.Header{Name: e.name, Typeflag: e.typ, Mode: 0o644, Size: int64(len(e.body))}
		if e.typ == tar.TypeSymlink {
			h.Linkname, h.Size = "/etc/passwd", 0
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Size > 0 {
			if _, err := tw.Write(e.body); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestReadArchive(t *testing.T) {
	ok := reg("lessons/a.md", "hi")
	big := entry{"big.bin", tar.TypeReg, make([]byte, bundle.MaxFileBytes)}
	bomb := []entry{}
	for i := 0; i <= bundle.MaxTreeBytes/bundle.MaxFileBytes; i++ { // zeros compress to almost nothing
		bomb = append(bomb, entry{"f" + string(rune('a'+i%26)) + string(rune('a'+i/26)), tar.TypeReg, big.body})
	}
	wrongHash := manifestFor(ok)
	wrongHash.body = bytes.Replace(wrongHash.body, []byte(`"size":2`), []byte(`"size":3`), 1)

	cases := map[string]struct {
		archive []byte
		want    string // "" = must succeed
	}{
		"valid":                {pack(t, manifestFor(ok), ok), ""},
		"symlink entry":        {pack(t, manifestFor(ok), ok, entry{"link", tar.TypeSymlink, nil}), "only regular files"},
		"directory entry":      {pack(t, manifestFor(ok), ok, entry{"dir/", tar.TypeDir, nil}), "only regular files"},
		"parent traversal":     {pack(t, manifestFor(reg("../evil", "x")), reg("../evil", "x")), "clean relative path"},
		"absolute path":        {pack(t, manifestFor(reg("/etc/evil", "x")), reg("/etc/evil", "x")), "clean relative path"},
		"hidden segment":       {pack(t, manifestFor(reg(".git/x", "x")), reg(".git/x", "x")), "hidden segment"},
		"gzip bomb":            {pack(t, append([]entry{manifestFor()}, bomb...)...), "size limits"},
		"manifest hash":        {pack(t, manifestFor(reg("lessons/a.md", "HI")), ok), "does not match"},
		"manifest size":        {pack(t, wrongHash, ok), "does not match"},
		"file not in manifest": {pack(t, manifestFor(ok), ok, reg("extra.md", "x")), "manifest lists"},
		"file missing":         {pack(t, manifestFor(ok, reg("gone.md", "x")), ok), "manifest lists"},
		"duplicate entry":      {pack(t, manifestFor(ok), ok, ok), "duplicate entry"},
		"duplicate manifest":   {pack(t, manifestFor(ok), manifestFor(ok), ok), "duplicate entry manifest.json"},
		"no manifest":          {pack(t, ok), "no manifest.json"},
		"not gzip":             {[]byte("plain"), "gzip"},
	}
	for name, tc := range cases {
		_, err := release.ReadArchive(tc.archive)
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: unexpected error %v", name, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%s: err = %v, want containing %q", name, err, tc.want)
		}
	}
}
