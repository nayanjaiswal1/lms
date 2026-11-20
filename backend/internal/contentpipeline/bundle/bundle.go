// Package bundle is the readable folder format for a course and a lossless
// converter between it and the canonical model (canonical -> folder ->
// canonical is deep-equal; `mf build` feeds the second direction to the
// generator so ids and content hashes are unchanged).
//
// Layout, relative to one course folder:
//
//	course.yaml                          course metadata
//	modules/NN-<section>/PP-<key>.md     lesson: yaml frontmatter + markdown body
//	modules/NN-<section>/PP-<key>.quiz.yaml
//	labs/<key>/lab.yaml                  small: ids, flags, task list, hints
//	labs/<key>/setup.sh                  setup_script
//	labs/<key>/files/<path>              starter files, order kept in lab.yaml
//	labs/<key>/tasks/<task>.md           task description
//	labs/<key>/grader/<task>.sh          verification_script
//	labs/<key>/solution/<task>.sh        solution_script (never shipped)
//	labs/<key>/recipe.yaml               recipe spec of a recipe lab
//	i18n/<lang>/<lesson stable_key>.md   translated lesson body, opaque markdown
//
// Every entity keeps its original id_key as stable_key, so ids are never
// regenerated. A lab attached to a lesson lives in labs/<lesson key>/ and
// names that lesson in lab.yaml (lesson: <stable_key>). <key> is the id_key
// with characters outside [A-Za-z0-9._-] replaced by '-'; Output is
// deterministic (field order, sorted map keys, fixed indent).
//
// Translations are carried verbatim (Course.I18n, keyed
// "<lang>/<lesson stable_key>.md"; release.Build requires the key to name an
// existing lesson).
// Not represented: Document.Path (a source-file detail, empty after
// ToCanonical).
package bundle

import (
	"fmt"
	"io/fs"
	"path"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"gopkg.in/yaml.v3"
)

// SchemaVersion is the course.yaml layout version this package reads and writes.
const SchemaVersion = 1

// Tree is a folder as path -> file bytes, slash-separated, relative to the course folder.
type Tree map[string][]byte

// Course is the canonical model of one course folder.
type Course struct {
	Meta canonical.CourseMeta
	Docs []*canonical.Document
	// I18n holds translation files as "<lang>/<lesson stable_key>.md" -> bytes; nil when none.
	I18n Tree
}

var (
	unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

	frontmatterOpts = opts{zero: true}
	labOpts         = opts{zero: true, deep: true}
)

// RecipeMarker is the canonical LabSpec.Recipe value of a bundle lab: the
// recipe file is always the sibling recipe.yaml.
const RecipeMarker = "recipe.yaml"

func stem(key string) string { return unsafeChars.ReplaceAllString(key, "-") }

func (t Tree) put(p string, b []byte) error {
	if _, dup := t[p]; dup {
		return fmt.Errorf("bundle: two entities map to %q (id_keys collide after sanitising)", p)
	}
	t[p] = b
	return nil
}

func (t Tree) putIf(p, content string) error {
	if content == "" {
		return nil
	}
	return t.put(p, []byte(content))
}

// FromCanonical writes the course as a folder tree.
func FromCanonical(c Course) (Tree, error) {
	if !ValidSlug(c.Meta.Slug) {
		return nil, fmt.Errorf("bundle.FromCanonical: invalid course slug %q", c.Meta.Slug)
	}
	t := Tree{}
	c.Meta.SchemaVersion = SchemaVersion
	meta, err := encode(c.Meta, opts{})
	if err != nil {
		return nil, fmt.Errorf("bundle.FromCanonical: course.yaml: %w", err)
	}
	t["course.yaml"] = meta
	for p, b := range c.I18n {
		if err := t.put("i18n/"+p, b); err != nil {
			return nil, fmt.Errorf("bundle.FromCanonical: %w", err)
		}
	}

	for _, doc := range c.Docs {
		if err := t.putDoc(doc); err != nil {
			return nil, fmt.Errorf("bundle.FromCanonical: %w", err)
		}
	}
	return t, nil
}

func (t Tree) putDoc(doc *canonical.Document) error {
	switch doc.Kind {
	case canonical.KindLesson:
		l := *doc.Lesson
		lab := l.Lab
		l.Lab = nil
		fm, err := encode(&l, frontmatterOpts)
		if err != nil {
			return fmt.Errorf("lesson %s: %w", l.IDKey, err)
		}
		body := "---\n" + string(fm) + "---\n\n" + l.Body
		if err := t.put(docPath(l.Common, ".md"), []byte(body)); err != nil {
			return err
		}
		if lab != nil {
			return t.putLab("labs/"+stem(l.IDKey), l.IDKey, canonical.Lab{LabSpec: *lab})
		}
	case canonical.KindQuiz:
		b, err := encodeQuiz(doc.Quiz)
		if err != nil {
			return fmt.Errorf("quiz %s: %w", doc.Quiz.IDKey, err)
		}
		return t.put(docPath(doc.Quiz.Common, ".quiz.yaml"), b)
	case canonical.KindLab:
		return t.putLab("labs/"+stem(doc.Lab.IDKey), "", *doc.Lab)
	default:
		return fmt.Errorf("unknown document kind %q", doc.Kind)
	}
	return nil
}

// Quiz zero scalars are kept: starter_code is a free-form map where an
// empty-string value is meaningful. Options is the one list authors write as
// an explicit `options: []` (subjective questions), which must stay distinct
// from absent.
var quizOpts = opts{deep: true, keep: "options"}

func encodeQuiz(q *canonical.Quiz) ([]byte, error) {
	o := quizOpts
	o.pre = func(n *yaml.Node) {
		for i, v := range sequenceAt(n, "questions") {
			if q.Questions[i].Options == nil {
				dropKey(v, "options")
			}
		}
	}
	return encode(q, o)
}

func sequenceAt(n *yaml.Node, key string) []*yaml.Node {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1].Content
		}
	}
	return nil
}

// encodeRecipe keeps params verbatim (free-form), omitting only a nil map,
// which would otherwise read back as an empty one.
func encodeRecipe(r *canonical.RecipeSpec) ([]byte, error) {
	return encode(r, opts{raw: true, pre: func(n *yaml.Node) {
		for i, blk := range sequenceAt(n, "blocks") {
			if r.Blocks[i].Params == nil {
				dropKey(blk, "params")
			}
		}
	}})
}

func docPath(c canonical.Common, ext string) string {
	return fmt.Sprintf("modules/%02d-%s/%02d-%s%s", c.SectionPosition, stem(c.Section), c.Position, stem(c.IDKey), ext)
}

// labYAML is lab.yaml: a standalone lab (Common set) or a lesson's lab
// (Lesson set, Common empty and therefore omitted).
type labYAML struct {
	Lesson        string `yaml:"lesson"`
	canonical.Lab `yaml:",inline"`
}

func (t Tree) putLab(dir, lesson string, lab canonical.Lab) error {
	if err := t.putIf(dir+"/setup.sh", lab.SetupScript); err != nil {
		return err
	}
	lab.SetupScript = ""

	files := make([]canonical.LabFile, len(lab.Files))
	for i, f := range lab.Files {
		if !fs.ValidPath(f.Path) {
			return fmt.Errorf("lab %s: invalid file path %q", dir, f.Path)
		}
		if err := t.put(dir+"/files/"+f.Path, []byte(f.Content)); err != nil {
			return err
		}
		files[i] = canonical.LabFile{Path: f.Path}
	}
	lab.Files = files

	tasks := make([]canonical.Task, len(lab.Tasks))
	for i, task := range lab.Tasks {
		s := stem(task.IDKey)
		for p, content := range map[string]string{
			dir + "/grader/" + s + ".sh":   task.VerificationScript,
			dir + "/solution/" + s + ".sh": task.SolutionScript,
			dir + "/tasks/" + s + ".md":    task.Description,
		} {
			if err := t.putIf(p, content); err != nil {
				return err
			}
		}
		task.VerificationScript, task.SolutionScript, task.Description = "", "", ""
		tasks[i] = task
	}
	lab.Tasks = tasks

	// The recipe lives in recipe.yaml; its presence replaces lab.yaml's
	// `recipe:` path (a source-file detail), which readLab rederives.
	if (lab.Recipe != "") != (lab.RecipeSpec != nil) {
		return fmt.Errorf("lab %s: recipe path and loaded recipe disagree", dir)
	}
	lab.Recipe = ""
	if lab.RecipeSpec != nil {
		b, err := encodeRecipe(lab.RecipeSpec)
		if err != nil {
			return fmt.Errorf("lab %s recipe: %w", dir, err)
		}
		if err := t.put(dir+"/recipe.yaml", b); err != nil {
			return err
		}
	}

	b, err := encode(labYAML{Lesson: lesson, Lab: lab}, labOpts)
	if err != nil {
		return fmt.Errorf("lab %s: %w", dir, err)
	}
	return t.put(dir+"/lab.yaml", b)
}

// ToCanonical parses a folder tree back into the canonical model. Documents
// are ordered by (section position, position, id_key). The tree is checked
// with CheckTree first and every file must be consumed: an unrecognized file
// is an error, never silently ignored.
func ToCanonical(t Tree) (Course, error) {
	if err := CheckTree(t); err != nil {
		return Course{}, fmt.Errorf("bundle.ToCanonical: %w", err)
	}
	raw, ok := t["course.yaml"]
	if !ok {
		return Course{}, fmt.Errorf("bundle.ToCanonical: course.yaml is required")
	}
	meta, err := canonical.ParseCourseMeta(raw)
	if err != nil {
		return Course{}, fmt.Errorf("bundle.ToCanonical: course.yaml: %w", err)
	}
	if meta.SchemaVersion != SchemaVersion {
		return Course{}, fmt.Errorf("bundle.ToCanonical: course.yaml: schema_version %d unsupported, want %d", meta.SchemaVersion, SchemaVersion)
	}
	if !ValidSlug(meta.Slug) {
		return Course{}, fmt.Errorf("bundle.ToCanonical: course.yaml: invalid slug %q", meta.Slug)
	}
	c := Course{Meta: meta}
	consumed := map[string]bool{"course.yaml": true}

	paths := make([]string, 0, len(t))
	for p := range t {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	lessons := map[string]*canonical.Lesson{}
	var labPaths []string
	for _, p := range paths {
		var err error
		switch {
		case strings.HasPrefix(p, "i18n/"):
			if c.I18n == nil {
				c.I18n = Tree{}
			}
			c.I18n[strings.TrimPrefix(p, "i18n/")] = t[p]
			consumed[p] = true
		case strings.HasPrefix(p, "modules/") && strings.HasSuffix(p, ".md"):
			consumed[p] = true
			err = c.readLesson(t, p, lessons)
		case strings.HasPrefix(p, "modules/") && strings.HasSuffix(p, ".quiz.yaml"):
			consumed[p] = true
			err = c.readQuiz(t, p)
		case strings.HasPrefix(p, "labs/") && strings.Count(p, "/") == 2 && path.Base(p) == "lab.yaml":
			consumed[p] = true
			labPaths = append(labPaths, p)
		}
		if err != nil {
			return Course{}, fmt.Errorf("bundle.ToCanonical: %s: %w", p, err)
		}
	}
	for _, p := range labPaths {
		if err := c.readLab(t, p, lessons, consumed); err != nil {
			return Course{}, fmt.Errorf("bundle.ToCanonical: %s: %w", p, err)
		}
	}

	var unknown []string
	for _, p := range paths {
		if !consumed[p] {
			unknown = append(unknown, p)
		}
	}
	if len(unknown) > 0 {
		if len(unknown) > maxReported {
			unknown = append(unknown[:maxReported], "...")
		}
		return Course{}, fmt.Errorf("bundle.ToCanonical: unrecognized files: %s", strings.Join(unknown, ", "))
	}

	seen := map[string]bool{}
	for _, d := range c.Docs {
		k := d.Common().IDKey
		if seen[k] {
			return Course{}, fmt.Errorf("bundle.ToCanonical: duplicate id_key %q", k)
		}
		seen[k] = true
	}
	sort.Slice(c.Docs, func(i, j int) bool {
		a, b := c.Docs[i].Common(), c.Docs[j].Common()
		if a.SectionPosition != b.SectionPosition {
			return a.SectionPosition < b.SectionPosition
		}
		if a.Position != b.Position {
			return a.Position < b.Position
		}
		return a.IDKey < b.IDKey
	})
	return c, nil
}

func (c *Course) readLesson(t Tree, p string, lessons map[string]*canonical.Lesson) error {
	fm, body, err := canonical.SplitFrontmatter(t[p])
	if err != nil {
		return err
	}
	var l canonical.Lesson
	if err := decode(fm, &l, frontmatterOpts); err != nil {
		return err
	}
	if _, dup := lessons[l.IDKey]; dup {
		return fmt.Errorf("duplicate lesson id_key %q", l.IDKey)
	}
	l.Body = body
	lessons[l.IDKey] = &l
	c.Docs = append(c.Docs, &canonical.Document{Kind: canonical.KindLesson, Lesson: &l})
	return nil
}

func (c *Course) readQuiz(t Tree, p string) error {
	var q canonical.Quiz
	if err := decode(t[p], &q, quizOpts); err != nil {
		return err
	}
	c.Docs = append(c.Docs, &canonical.Document{Kind: canonical.KindQuiz, Quiz: &q})
	return nil
}

func (c *Course) readLab(t Tree, p string, lessons map[string]*canonical.Lesson, consumed map[string]bool) error {
	dir := path.Dir(p)
	var ly labYAML
	if err := decode(t[p], &ly, labOpts); err != nil {
		return err
	}
	lab := ly.Lab
	if lab.Recipe != "" {
		return fmt.Errorf("lab.yaml must not set recipe: it is derived from recipe.yaml")
	}
	read := func(rel string) string {
		consumed[dir+"/"+rel] = true
		return string(t[dir+"/"+rel])
	}
	lab.SetupScript = read("setup.sh")
	for i, f := range lab.Files {
		if !fs.ValidPath(f.Path) {
			return fmt.Errorf("invalid starter file path %q", f.Path)
		}
		if _, ok := t[dir+"/files/"+f.Path]; !ok {
			return fmt.Errorf("missing starter file %q", f.Path)
		}
		lab.Files[i].Content = read("files/" + f.Path)
	}
	for i, task := range lab.Tasks {
		s := stem(task.IDKey)
		lab.Tasks[i].VerificationScript = read("grader/" + s + ".sh")
		lab.Tasks[i].SolutionScript = read("solution/" + s + ".sh")
		lab.Tasks[i].Description = read("tasks/" + s + ".md")
	}
	if raw, ok := t[dir+"/recipe.yaml"]; ok {
		var r canonical.RecipeSpec
		if err := decode(raw, &r, opts{raw: true}); err != nil {
			return fmt.Errorf("recipe.yaml: %w", err)
		}
		consumed[dir+"/recipe.yaml"] = true
		lab.RecipeSpec = &r
		lab.Recipe = RecipeMarker
	}

	if ly.Lesson != "" {
		if !reflect.DeepEqual(ly.Common, canonical.Common{}) {
			return fmt.Errorf("a lesson's lab.yaml must not set document fields (kind, id_key, course, ...)")
		}
		l, ok := lessons[ly.Lesson]
		if !ok {
			return fmt.Errorf("lab names unknown lesson %q", ly.Lesson)
		}
		if l.Lab != nil {
			return fmt.Errorf("lesson %q already has a lab", ly.Lesson)
		}
		spec := lab.LabSpec
		l.Lab = &spec
		return nil
	}
	c.Docs = append(c.Docs, &canonical.Document{Kind: canonical.KindLab, Lab: &lab})
	return nil
}
