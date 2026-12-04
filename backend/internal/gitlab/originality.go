package gitlab

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

const shingleK = 5

const originalityMatchThreshold = 0.6

func NormalizeSourceLines(src string) []string {
	rawLines := strings.Split(src, "\n")
	out := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isCommentOnlyLine(trimmed) {
			continue
		}
		out = append(out, strings.Join(strings.Fields(trimmed), " "))
	}
	return out
}

func isCommentOnlyLine(trimmed string) bool {
	switch {
	case strings.HasPrefix(trimmed, "//"),
		strings.HasPrefix(trimmed, "#"),
		strings.HasPrefix(trimmed, "--"),
		strings.HasPrefix(trimmed, "/*"),
		strings.HasPrefix(trimmed, "*/"),
		strings.HasPrefix(trimmed, "*"):
		return true
	default:
		return false
	}
}

func Shingles(lines []string, k int) map[string]struct{} {
	set := map[string]struct{}{}
	if len(lines) == 0 {
		return set
	}
	if k <= 0 {
		k = 1
	}
	if len(lines) <= k {
		set[strings.Join(lines, "\n")] = struct{}{}
		return set
	}
	for i := 0; i+k <= len(lines); i++ {
		set[strings.Join(lines[i:i+k], "\n")] = struct{}{}
	}
	return set
}

func IntersectionSize(a, b map[string]struct{}) int {
	small, big := a, b
	if len(big) < len(small) {
		small, big = big, small
	}
	count := 0
	for k := range small {
		if _, ok := big[k]; ok {
			count++
		}
	}
	return count
}

func JaccardSimilarity(a, b map[string]struct{}) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := IntersectionSize(a, b)
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func CompareSource(a, b string) (similarity float64, matchedShingles int) {
	setA := Shingles(NormalizeSourceLines(a), shingleK)
	setB := Shingles(NormalizeSourceLines(b), shingleK)
	return JaccardSimilarity(setA, setB), IntersectionSize(setA, setB)
}

const (
	maxOriginalityFileBytes = 2 * 1024 * 1024

	maxOriginalityFilesPerProject = 600
)

var binaryExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".ico": true, ".svg": true,
	".pdf": true, ".zip": true, ".gz": true, ".tar": true, ".woff": true, ".woff2": true,
	".ttf": true, ".eot": true, ".mp4": true, ".mp3": true, ".wasm": true, ".exe": true,
	".dll": true, ".so": true, ".dylib": true, ".class": true, ".jar": true, ".lock": true,
}

var skipPathSegments = []string{"/.git/", "/node_modules/", "/vendor/", "/dist/", "/build/", "/.next/", "/target/"}

func ExtractSourceFiles(archive []byte) (map[string]string, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("gitlab: open archive gzip stream: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	out := map[string]string{}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("gitlab: read archive entry: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if hdr.Size <= 0 || hdr.Size > maxOriginalityFileBytes {
			continue
		}
		path := stripArchiveRoot(hdr.Name)
		if path == "" || shouldSkipPath(path) || len(out) >= maxOriginalityFilesPerProject {
			continue
		}
		content, err := io.ReadAll(io.LimitReader(tr, maxOriginalityFileBytes))
		if err != nil {
			return nil, fmt.Errorf("gitlab: read archive file %q: %w", hdr.Name, err)
		}
		if !isLikelyText(content) {
			continue
		}
		out[path] = string(content)
	}
	return out, nil
}

func stripArchiveRoot(name string) string {
	parts := strings.SplitN(name, "/", 2)
	if len(parts) != 2 || parts[1] == "" {
		return ""
	}
	return parts[1]
}

func shouldSkipPath(path string) bool {
	if binaryExtensions[strings.ToLower(filepath.Ext(path))] {
		return true
	}
	withSlashes := "/" + path + "/"
	for _, seg := range skipPathSegments {
		if strings.Contains(withSlashes, seg) {
			return true
		}
	}
	return false
}

func isLikelyText(content []byte) bool {
	limit := len(content)
	if limit > 8000 {
		limit = 8000
	}
	for _, b := range content[:limit] {
		if b == 0 {
			return false
		}
	}
	return true
}
