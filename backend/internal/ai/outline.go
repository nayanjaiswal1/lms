package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/nayanjaiswal1/kit/llm"
)

const (
	DefaultOutlineLevel = "intermediate"

	DefaultOutlineModuleCount = 8

	MaxOutlineModuleCount = 30

	MaxOutlineTopicChars = 200

	outlineMaxTokens = 2048
)

var (
	ErrOutlineTopicRequired = errors.New("ai: outline topic is required")

	ErrOutlineUnparsable = errors.New("ai: outline response was not valid JSON")
)

type OutlineParams struct {
	Topic       string
	Level       string
	ModuleCount int
}

func (p OutlineParams) Normalize() (OutlineParams, error) {
	p.Topic = llm.SanitizeTopic(p.Topic, MaxOutlineTopicChars)
	if p.Topic == "" {
		return OutlineParams{}, ErrOutlineTopicRequired
	}
	if p.Level == "" {
		p.Level = DefaultOutlineLevel
	}
	if p.ModuleCount <= 0 {
		p.ModuleCount = DefaultOutlineModuleCount
	}
	if p.ModuleCount > MaxOutlineModuleCount {
		p.ModuleCount = MaxOutlineModuleCount
	}
	return p, nil
}

type CourseOutline struct {
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Sections    []CourseOutlineSection `json:"sections"`
}

type CourseOutlineSection struct {
	Title      string                `json:"title"`
	GroupTitle *string               `json:"group_title"`
	Modules    []CourseOutlineModule `json:"modules"`
}

type CourseOutlineModule struct {
	Title            string `json:"title"`
	Type             string `json:"type"`
	Description      string `json:"description"`
	EstimatedMinutes int    `json:"estimated_minutes"`
}

func OutlineUserPrompt(p OutlineParams) string {
	return fmt.Sprintf("Topic: %s\nDifficulty: %s\nNumber of modules: %d", p.Topic, p.Level, p.ModuleCount)
}

func GenerateOutline(ctx context.Context, provider llm.LLMProvider, p OutlineParams) (CourseOutline, string, error) {
	normalized, err := p.Normalize()
	if err != nil {
		return CourseOutline{}, "", fmt.Errorf("ai.GenerateOutline: %w", err)
	}

	resp, err := provider.Complete(ctx, llm.CompletionRequest{
		SystemPrompt: CourseOutlineSystemPrompt,
		UserPrompt:   OutlineUserPrompt(normalized),
		MaxTokens:    outlineMaxTokens,
		JSONMode:     true,
		Feature:      "ai.GenerateOutline",
	})
	if err != nil {
		return CourseOutline{}, "", fmt.Errorf("ai.GenerateOutline: %w", err)
	}

	var outline CourseOutline
	if err := json.Unmarshal([]byte(resp.Content), &outline); err != nil {
		return CourseOutline{}, "", fmt.Errorf("%w: %w", ErrOutlineUnparsable, err)
	}
	return outline, resp.Model, nil
}
