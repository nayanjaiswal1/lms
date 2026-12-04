package canonical

import (
	"fmt"
	"strings"
)

const frontmatterDelim = "---"

type Document struct {
	Path   string
	Kind   Kind
	Lesson *Lesson
	Quiz   *Quiz
	Lab    *Lab
}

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
