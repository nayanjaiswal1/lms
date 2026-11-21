package lint

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/bundle"
)

const okLab = "lab_type: terminal\nenvironment: mindforge/lab-debug:1\nmax_duration: 30\nmax_resets: 3\ntasks:\n  - stable_key: t\n"

func rules(fs []Finding) string {
	var r []string
	for _, f := range fs {
		r = append(r, f.Rule)
	}
	return strings.Join(r, ",")
}

func TestCheck(t *testing.T) {
	const lesson = "modules/01-s/00-a.md"
	const lab = "labs/a/lab.yaml"
	fence := "```html\n<script>alert(1)</script>\n<img src=x onerror=alert(1)>\n```\nand `<iframe src=x>` inline\n"
	quiz := func(prompt string) string {
		return "questions:\n  - stable_key: q\n    prompt: " + prompt + "\n    test_cases:\n      - stdin: '<script>x</script>'\n"
	}
	cases := []struct {
		name   string
		tree   bundle.Tree
		tenant bool
		want   string // comma-joined rules, "" = clean
	}{
		{"clean lesson with code-fenced and inline-coded tags", bundle.Tree{lesson: []byte("# Hi\n" + fence + "![x](img/a.png)")}, false, ""},
		{"script tag", bundle.Tree{lesson: []byte("<script>alert(1)</script>")}, false, "html-tag"},
		{"iframe in i18n", bundle.Tree{"i18n/hi/a.md": []byte("<IFRAME src='x'></iframe>")}, false, "html-tag"},
		{"svg with foreignObject", bundle.Tree{lesson: []byte("<svg><foreignObject>x</foreignObject></svg>")}, false, "html-tag"},
		{"event handler", bundle.Tree{lesson: []byte(`<div onmouseover="x()">hi</div>`)}, true, "html-event-handler"},
		{"event handler is allowed in first-party prose", bundle.Tree{lesson: []byte(`<div onClick={x}>hi</div>`)}, false, ""},
		{"javascript link", bundle.Tree{lesson: []byte("[x](javascript:alert(1))")}, false, "dangerous-url"},
		{"data html href", bundle.Tree{lesson: []byte(`<a href="data:text/html;base64,AAAA">x</a>`)}, false, "dangerous-url"},
		{"external image off allowlist", bundle.Tree{lesson: []byte("![](https://evil.example/a.png)")}, false, "external-image"},
		{"allowlisted image host is fine", bundle.Tree{lesson: []byte("![](https://img.shields.io/badge/a-b-green)")}, false, ""},
		{"tracker query on allowlisted host", bundle.Tree{lesson: []byte("![](https://img.shields.io/a.png?utm_source=x)")}, false, "tracking-image"},
		{"1x1 html image", bundle.Tree{lesson: []byte(`<img src="https://img.shields.io/a.png" width="1" height="1">`)}, false, "tracking-image"},
		{"quiz prompt markup", bundle.Tree{"modules/01-s/01-q.quiz.yaml": []byte(quiz("'<script>x</script>'"))}, false, "html-tag"},
		{"quiz test_cases are not scanned", bundle.Tree{"modules/01-s/01-q.quiz.yaml": []byte(quiz("plain"))}, false, ""},
		{"task text markup", bundle.Tree{"labs/a/tasks/t.md": []byte("<form action=x></form>")}, false, "html-tag"},

		{"private key in setup", bundle.Tree{"labs/a/setup.sh": []byte("-----BEGIN OPENSSH " + "PRIVATE KEY-----\n")}, false, "secret-private-key"},
		{"aws key in grader", bundle.Tree{"labs/a/grader/t.sh": []byte("k=AKI" + "AZ3MSJV4WSEXAMPL9\n")}, false, "secret-aws-key"},
		{"aws docs placeholder allowed", bundle.Tree{"labs/a/grader/t.sh": []byte("k=AKI" + "AIOSFODNN7EXAMPLE\n")}, false, ""},
		{"github token", bundle.Tree{"labs/a/solution/t.sh": []byte("t=ghp_" + strings.Repeat("a1B2", 9) + "\n")}, false, "secret-token"},
		{"slack token", bundle.Tree{"labs/a/setup.sh": []byte("t=xo" + "xb-1234567890-abcdefghij\n")}, false, "secret-token"},
		{"jwt", bundle.Tree{"labs/a/setup.sh": []byte("t=ey" + "JhbGciOiJIUzI1.eyJzdWIiOiIxMjM0.SflKxwRJSMeKKF2Q\n")}, false, "secret-jwt"},
		{"literal password", bundle.Tree{"labs/a/setup.sh": []byte("pass" + "word=Zx9!qWv72Lk\n")}, false, "secret-assigned"},
		{"placeholder and variable passwords allowed", bundle.Tree{"labs/a/setup.sh": []byte("password=changeme\napi_key=$KEY\nsecret=$(cat f)\n")}, false, ""},
		{"starter files and lesson text are not scanned", bundle.Tree{"labs/a/files/.env": []byte("pass" + "word=Zx9!qWv72Lk"), lesson: []byte("pass" + "word=Zx9!qWv72Lk")}, false, ""},

		{"good lab", bundle.Tree{lab: []byte(okLab), "labs/a/grader/t.sh": []byte("true\n")}, true, ""},
		{"untagged image", bundle.Tree{lab: []byte("environment: mindforge/lab-debug\n")}, false, "lab-image-unpinned"},
		{"latest image", bundle.Tree{lab: []byte("environment: mindforge/lab-debug:latest\n")}, false, "lab-image-unpinned"},
		{"tenant image allowlist", bundle.Tree{lab: []byte("lab_type: code\nenvironment: evil/img:1\n")}, true, "lab-image-not-allowed"},
		{"tenant denies nested docker", bundle.Tree{lab: []byte("lab_type: code\nenvironment: mindforge/lab-docker:27\n")}, true, "lab-image-not-allowed"},
		{"first party may use nested docker", bundle.Tree{lab: []byte("lab_type: code\nenvironment: mindforge/lab-docker:27\n")}, false, ""},
		{"dangerous key", bundle.Tree{lab: []byte("environment: mindforge/lab-debug:1\nhost_network: true\n")}, false, "lab-dangerous-key"},
		{"duration cap", bundle.Tree{lab: []byte("max_duration: 9999\n")}, false, "lab-limit"},
		{"resets cap", bundle.Tree{lab: []byte("max_resets: 500\n")}, false, "lab-limit"},
		{"tenant recipe lab", bundle.Tree{lab: []byte("lab_type: code\n"), "labs/a/recipe.yaml": []byte("blocks: []\n")}, true, "lab-recipe"},
		{"tenant lab without grader", bundle.Tree{lab: []byte(okLab)}, true, "lab-ungradable"},
		{"first party lab without grader is a verify skip, not lint", bundle.Tree{lab: []byte(okLab)}, false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Check(c.tree, Profile{Tenant: c.tenant})
			require.Equal(t, c.want, rules(got), "%v", got)
		})
	}
}
