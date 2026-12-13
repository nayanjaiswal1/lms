package config

import (
	"fmt"
	"strings"
)

type llmProviderDefaults struct {
	modelPrefix  string
	defaultModel string
}

var llmProviders = map[string]llmProviderDefaults{
	"anthropic": {modelPrefix: "claude-", defaultModel: "claude-sonnet-4-6"},
	"gemini":    {modelPrefix: "gemini-", defaultModel: "gemini-3.8-flash"},
}

func resolveLLMModel(provider, model, baseURL string) (string, error) {
	p, known := llmProviders[provider]
	if !known {
		return model, nil
	}
	if model == "" {
		return p.defaultModel, nil
	}
	if baseURL == "" && !strings.HasPrefix(model, p.modelPrefix) {
		return p.defaultModel, fmt.Errorf("LLM_MODEL %q is not a %s model (want %s...), using %s instead", model, provider, p.modelPrefix, p.defaultModel)
	}
	return model, nil
}
