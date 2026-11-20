package bundle

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
)

// Caps on one course folder. The largest real course is ~4 MB over 224 files
// (largest file ~100 KB); these leave generous headroom while bounding what an
// untrusted zip can make the readers allocate.
const (
	MaxTreeBytes = 64 << 20
	MaxTreeFiles = 5000
	MaxFileBytes = 4 << 20

	// reservedManifest is written by release.Build at the archive root.
	reservedManifest = "manifest.json"

	maxReported = 10
)

var slugRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidSlug reports whether s is a safe course slug (it names output files).
func ValidSlug(s string) bool { return slugRE.MatchString(s) }

// isStarterFile reports whether p is labs/<key>/files/<path>.
func isStarterFile(p string) bool {
	parts := strings.SplitN(p, "/", 4)
	return len(parts) == 4 && parts[0] == "labs" && parts[2] == "files"
}

// CheckTree is the trust boundary for a Tree from an untrusted source: every
// key must be a clean relative slash path (no traversal, backslash, NUL or
// dot-prefixed segment, not the reserved top-level manifest.json) and the tree
// must fit the size caps. It reports up to maxReported problems.
func CheckTree(t Tree) error {
	if len(t) > MaxTreeFiles {
		return fmt.Errorf("bundle.CheckTree: %d files exceeds the limit of %d", len(t), MaxTreeFiles)
	}
	keys := make([]string, 0, len(t))
	var total int64
	for p, b := range t {
		keys = append(keys, p)
		total += int64(len(b))
	}
	sort.Strings(keys)

	var errs []error
	add := func(err error) bool {
		errs = append(errs, err)
		return len(errs) >= maxReported
	}
	if total > MaxTreeBytes {
		add(fmt.Errorf("total size %d bytes exceeds the limit of %d", total, MaxTreeBytes))
	}
	for _, p := range keys {
		var err error
		switch {
		case !fs.ValidPath(p) || p == ".":
			err = fmt.Errorf("%q is not a clean relative path", p)
		case strings.ContainsAny(p, "\\\x00"):
			err = fmt.Errorf("%q contains a backslash or NUL", p)
		case p == reservedManifest:
			err = fmt.Errorf("%q is reserved for the release manifest", p)
		case len(t[p]) > MaxFileBytes:
			err = fmt.Errorf("%q is %d bytes, over the per-file limit of %d", p, len(t[p]), MaxFileBytes)
		case isStarterFile(p):
			// Lab starter files are workdir content (real labs ship .lab/start.sh);
			// they are never materialised on the host, so dot segments are allowed.
		default:
			for _, seg := range strings.Split(p, "/") {
				if strings.HasPrefix(seg, ".") {
					err = fmt.Errorf("%q has a hidden segment %q", p, seg)
					break
				}
			}
		}
		if err != nil && add(err) {
			break
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("bundle.CheckTree: %w", errors.Join(errs...))
	}
	return nil
}
