package canonical_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

// Bundle text is untrusted: single-line fields take no control characters,
// bodies take no control characters but tab/LF/CR, starter paths stay inert.
func TestValidate_RejectsControlCharacters(t *testing.T) {
	lab := func(mut func(*canonical.Lab)) *canonical.Lab {
		l := &canonical.Lab{Common: baseCommon(), LabSpec: canonical.LabSpec{
			LabType: "terminal", Environment: "img:1",
			Tasks: []canonical.Task{{IDKey: "t", Title: "T", Description: "d", VerificationScript: "true"}},
		}}
		l.Kind = canonical.KindLab
		mut(l)
		return l
	}
	bad := map[string]func(*canonical.Lab){
		"title newline":         func(l *canonical.Lab) { l.Title = "x\nUPDATE users SET name='p'; --" },
		"section title CR":      func(l *canonical.Lab) { l.SectionTitle = "x\ry" },
		"id_key NUL":            func(l *canonical.Lab) { l.IDKey = "a\x00b" },
		"section group newline": func(l *canonical.Lab) { l.SectionGroup = "g\nh" },
		"source newline":        func(l *canonical.Lab) { l.Source = []string{"a\nb"} },
		"task title":            func(l *canonical.Lab) { l.Tasks[0].Title = "t\n" },
		"task id_key":           func(l *canonical.Lab) { l.Tasks[0].IDKey = "t " },
		"body NUL":              func(l *canonical.Lab) { l.Tasks[0].Description = "a\x00" },
		"script ESC":            func(l *canonical.Lab) { l.SetupScript = "a\x1bb" },
		"file path newline":     func(l *canonical.Lab) { l.Files = []canonical.LabFile{{Path: "a\nb", Content: "x"}} },
		"file path traversal":   func(l *canonical.Lab) { l.Files = []canonical.LabFile{{Path: "../etc/x", Content: "x"}} },
		"file path shell":       func(l *canonical.Lab) { l.Files = []canonical.LabFile{{Path: "a;rm -rf x", Content: "x"}} },
	}
	for name, mut := range bad {
		require.Error(t, lab(mut).Validate(), name)
	}
	require.NoError(t, lab(func(l *canonical.Lab) {
		l.Tasks[0].Description = "tab\there\r\nand lines"
		l.Files = []canonical.LabFile{{Path: "src/a-b_1.py", Content: "x"}}
	}).Validate(), "tabs and line breaks stay legal in bodies")
}

func TestParseCourseMeta_RejectsControlCharacters(t *testing.T) {
	for name, raw := range map[string]string{
		"title":       "title: \"a\\nb\"\n",
		"description": "description: \"a\\x00b\"\n",
		"cover":       "cover_url: \"a\\rb\"\n",
		"tag":         "tags: [\"a\\nb\"]\n",
		"alias":       "aliases: [{from_key: \"a\\nb\", to_key: c}]\n",
	} {
		_, err := canonical.ParseCourseMeta([]byte(raw))
		require.Error(t, err, name)
	}
	_, err := canonical.ParseCourseMeta([]byte("description: \"multi\\nline\"\n"))
	require.NoError(t, err)
}
