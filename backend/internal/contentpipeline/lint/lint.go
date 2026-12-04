package lint

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
)

type Profile struct {
	Tenant bool
}

type Finding struct {
	Path    string
	Rule    string
	Message string
}

func (f Finding) String() string { return fmt.Sprintf("%s: %s: %s", f.Path, f.Rule, f.Message) }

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
	return slices.Compact(out)
}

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

func labPart(path string) string {
	parts := strings.SplitN(path, "/", 3)
	if len(parts) == 3 && parts[0] == "labs" {
		return parts[2]
	}
	return ""
}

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

func isScriptFile(path string) bool {
	part := labPart(path)
	if part == "" {
		return false
	}
	return part == "setup.sh" || part == "lab.yaml" || part == "recipe.yaml" ||
		strings.HasPrefix(part, "grader/") || strings.HasPrefix(part, "solution/")
}

func isLabYAML(path string) bool { return labPart(path) == "lab.yaml" }
