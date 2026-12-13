package lint

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/mindforge/backend/internal/labimages"
	"github.com/mindforge/backend/internal/lablimits"
)

const maxLabResets = 20

var dangerousKeys = map[string]bool{
	"privileged": true, "hostnetwork": true, "hostpid": true, "hostipc": true, "hostpath": true,
	"volumes": true, "volumesfrom": true, "mounts": true, "binds": true, "capadd": true,
	"devices": true, "networkmode": true, "securityopt": true, "pid": true, "usernsmode": true,
	"cgroupparent": true, "extrahosts": true, "sysctls": true,
}

func normKey(k string) string {
	return strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(k))
}

type labDoc struct {
	LabType        string `yaml:"lab_type"`
	Environment    string `yaml:"environment"`
	PreviewPort    int    `yaml:"preview_port"`
	MaxDuration    int    `yaml:"max_duration"`
	MaxResets      int    `yaml:"max_resets"`
	HintPenaltyPct int    `yaml:"hint_penalty_pct"`
	Tasks          []struct {
		StableKey            string `yaml:"stable_key"`
		VerifyTimeoutSeconds int    `yaml:"verify_timeout_seconds"`
	} `yaml:"tasks"`
}

func checkLab(tree bundle.Tree, path string, p Profile) []Finding {
	var out []Finding
	add := func(rule, format string, a ...any) {
		out = append(out, Finding{path, rule, fmt.Sprintf(format, a...)})
	}
	var generic any
	var lab labDoc
	raw := tree[path]
	if yaml.Unmarshal(raw, &generic) != nil || yaml.Unmarshal(raw, &lab) != nil {
		return []Finding{{path, "lab-yaml", "lab.yaml is not readable yaml"}}
	}
	walkKeys(generic, func(k string) {
		if dangerousKeys[normKey(k)] {
			add("lab-dangerous-key", "key %q would loosen the sandbox", k)
		}
	})

	if img := lab.Environment; img != "" {
		if msg := unpinned(img); msg != "" {
			add("lab-image-unpinned", "environment %q %s", img, msg)
		}
		if p.Tenant && !labimages.AllowedForTenant(img) {
			add("lab-image-not-allowed", "environment %q is not a lab image available to tenant bundles", img)
		}
	}

	switch {
	case lab.MaxDuration < 0 || lab.MaxDuration > lablimits.MaxSessionDurationCap:
		add("lab-limit", "max_duration %d is outside 0..%d minutes", lab.MaxDuration, lablimits.MaxSessionDurationCap)
	case lab.MaxResets < 0 || lab.MaxResets > maxLabResets:
		add("lab-limit", "max_resets %d is outside 0..%d", lab.MaxResets, maxLabResets)
	case lab.HintPenaltyPct < 0 || lab.HintPenaltyPct > 100:
		add("lab-limit", "hint_penalty_pct %d is outside 0..100", lab.HintPenaltyPct)
	case lab.PreviewPort < 0 || lab.PreviewPort > 65535:
		add("lab-limit", "preview_port %d is not a port", lab.PreviewPort)
	}
	for _, t := range lab.Tasks {
		if t.VerifyTimeoutSeconds < 0 || t.VerifyTimeoutSeconds > canonical.MaxVerifyTimeoutSeconds {
			add("lab-limit", "task %s verify_timeout_seconds %d is outside 0..%d", t.StableKey, t.VerifyTimeoutSeconds, canonical.MaxVerifyTimeoutSeconds)
		}
	}

	if p.Tenant {
		dir := strings.TrimSuffix(path, "lab.yaml")
		if _, ok := tree[dir+"recipe.yaml"]; ok {
			add("lab-recipe", "recipe labs are platform content and not allowed in tenant bundles")
		}

		if lab.LabType != "code" && !hasGrader(tree, dir) {
			add("lab-ungradable", "no task has a grader script, so nothing can be graded")
		}
	}
	return out
}

func hasGrader(tree bundle.Tree, dir string) bool {
	for p, b := range tree {
		if strings.HasPrefix(p, dir+"grader/") && strings.TrimSpace(string(b)) != "" {
			return true
		}
	}
	return false
}

func unpinned(img string) string {
	if strings.Contains(img, "@sha256:") {
		return ""
	}
	last := img[strings.LastIndex(img, "/")+1:]
	_, tag, ok := strings.Cut(last, ":")
	switch {
	case !ok || tag == "":
		return "has no tag; pin an explicit version"
	case tag == "latest":
		return "uses :latest; pin an explicit version"
	}
	return ""
}

func walkKeys(n any, f func(string)) {
	switch v := n.(type) {
	case map[string]any:
		for k, c := range v {
			f(k)
			walkKeys(c, f)
		}
	case []any:
		for _, c := range v {
			walkKeys(c, f)
		}
	}
}
