package canonical

import (
	"strconv"

	"github.com/mindforge/backend/internal/objective"
)

func (q Question) FillBlank() objective.FillBlankContent {
	c := objective.FillBlankContent{Prompt: q.Prompt, Explanation: q.Explanation}
	for _, b := range q.Blanks {
		c.Blanks = append(c.Blanks, objective.Blank(b))
	}
	return c
}

func (q Question) CodeOrder() objective.CodeOrderContent {
	c := objective.CodeOrderContent{Prompt: q.Prompt, Language: q.Language, Explanation: q.Explanation}
	for i, text := range q.Blocks {
		c.Blocks = append(c.Blocks, objective.CodeBlock{ID: ID(q.IDKey, "block:"+strconv.Itoa(i)), Text: text})
	}
	return c
}
