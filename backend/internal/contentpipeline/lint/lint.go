// Package lint is the static security check over a bundle folder tree. It is
// the cheap first line of defence for content that carries markup, scripts and
// lab definitions: `mf build` runs it for first-party bundles, `mf lint` runs
// it on demand and tenant ingest runs it with Profile.Tenant on every upload.
// It never executes anything; behavioural checks stay in `mf verify`.
//
// Rules (Finding.Rule):
//
//	html-tag, html-event-handler, dangerous-url, external-image, tracking-image
//	    markup in lessons, quizzes, task text, hints and translations (markup.go)
//	secret-*   credentials in lab scripts and lab.yaml (secrets.go)
//	lab-*      lab sandbox shape: pinned image, dangerous keys, limits, and for
//	           tenants the image allowlist and gradability (lab.go)
package lint

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
)

// Profile selects the rule set: first-party bundles are trusted to use any
// platform image and may quote JSX such as `<div onClick={...}>` in prose they
// wrote themselves, while tenant bundles get the stricter lab and markup rules.
type Profile struct {
	Tenant bool
}

// Finding is one violation: the tree path, the rule that fired and a message.
type Finding struct {
	Path    string
	Rule    string
	Message string
}

func (f Finding) String() string { return fmt.Sprintf("%s: %s: %s", f.Path, f.Rule, f.Message) }

// Check lints the tree and returns findings sorted by path then rule; nil when clean.
func Check(tree bundle.Tree, p Profile) []Finding {
	var out []Finding
	paths := make([]string, 0, len(tree))
	for path := range tree {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		body := string(tree[path])
		switch {
		case strings.HasSuffix(path, ".quiz.yaml"):
			out = append(out, checkQuiz(path, tree[path])...)
		case isMarkupFile(path):
			out = append(out, checkMarkup(path, body)...)
		}
		if !p.Tenant {
			out = slices.DeleteFunc(out, func(f Finding) bool { return f.Rule == "html-event-handler" })
		}
		if isScriptFile(path) {
			// lab.yaml has no env/command fields, only prose hints: it gets the
			// credential shapes but not the name=literal heuristic.
			out = append(out, checkSecrets(path, body, labPart(path) != "lab.yaml")...)
		}
		if isLabYAML(path) {
			out = append(out, checkLab(tree, path, p)...)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Rule < out[j].Rule
	})
	return slices.Compact(out) // identical neighbours: e.g. an opening and a closing tag
}

// Summary renders at most max findings, one per line, for an error message.
func Summary(fs []Finding, max int) string {
	var b strings.Builder
	for i, f := range fs {
		if i == max {
			fmt.Fprintf(&b, "\n... and %d more", len(fs)-max)
			break
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(f.String())
	}
	return b.String()
}

// labPart returns the segment after labs/<key>/ ("" when path is not under a lab).
func labPart(path string) string {
	parts := strings.SplitN(path, "/", 3)
	if len(parts) == 3 && parts[0] == "labs" {
		return parts[2]
	}
	return ""
}

// Lesson/quiz/translation/task-text files carry author prose; lab.yaml holds
// hints. Starter files (labs/<key>/files/) are deliberately not scanned: they
// are student workdir content and security labs plant fake secrets there.
func isMarkupFile(path string) bool {
	part := labPart(path)
	switch {
	case part != "":
		return strings.HasPrefix(part, "tasks/") && strings.HasSuffix(part, ".md") || part == "lab.yaml"
	case strings.HasPrefix(path, "modules/"):
		return strings.HasSuffix(path, ".md") || strings.HasSuffix(path, ".quiz.yaml")
	case strings.HasPrefix(path, "i18n/"):
		return strings.HasSuffix(path, ".md")
	}
	return false
}

// Scripts that run in sandboxes plus the lab's yaml definitions.
func isScriptFile(path string) bool {
	part := labPart(path)
	if part == "" {
		return false
	}
	return part == "setup.sh" || part == "lab.yaml" || part == "recipe.yaml" ||
		strings.HasPrefix(part, "grader/") || strings.HasPrefix(part, "solution/")
}

func isLabYAML(path string) bool { return labPart(path) == "lab.yaml" }
