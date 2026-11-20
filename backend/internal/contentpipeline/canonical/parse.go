package canonical

import (
	"fmt"
	"strings"
)

const frontmatterDelim = "---"

// Document is the discriminated union of a canonical course (a bundle folder decodes into it): exactly one of
// Lesson, Quiz, or Lab is set, matching Kind.
type Document struct {
	Path   string // source file path for error messages; empty for bundle documents
	Kind   Kind
	Lesson *Lesson // set iff Kind == KindLesson
	Quiz   *Quiz   // set iff Kind == KindQuiz
	Lab    *Lab    // set iff Kind == KindLab
}

// Common returns the shared metadata of whichever document kind d holds (the
// zero Common for an unknown kind).
func (d *Document) Common() Common {
	switch d.Kind {
	case KindLesson:
		return d.Lesson.Common
	case KindQuiz:
		return d.Quiz.Common
	case KindLab:
		return d.Lab.Common
	}
	return Common{}
}

// SplitFrontmatter finds the leading "---" delimiter pair and splits raw into
// the YAML frontmatter between them and the markdown body after the second
// delimiter, trimmed of at most one leading newline (a blank separator line
// between the closing delimiter and the body is conventional but optional).
func SplitFrontmatter(raw []byte) (frontmatter []byte, body string, err error) {
	lines := strings.Split(string(raw), "\n")
	if len(lines) == 0 || strings.TrimRight(lines[0], "\r") != frontmatterDelim {
		return nil, "", fmt.Errorf("canonical.SplitFrontmatter: file does not start with a %q frontmatter delimiter", frontmatterDelim)
	}

	endIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r") == frontmatterDelim {
			endIdx = i
			break
		}
	}
	if endIdx == -1 {
		return nil, "", fmt.Errorf("canonical.SplitFrontmatter: missing closing %q frontmatter delimiter", frontmatterDelim)
	}

	frontmatter = []byte(strings.Join(lines[1:endIdx], "\n"))
	body = strings.Join(lines[endIdx+1:], "\n")
	body = strings.TrimPrefix(body, "\n")
	return frontmatter, body, nil
}
