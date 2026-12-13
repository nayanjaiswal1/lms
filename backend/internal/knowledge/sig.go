package knowledge

import (
	"strings"
	"unicode/utf8"
)

const maxSigWords = 12

var sigOpeners = []string{
	"please", "update", "save", "store", "remember", "tell me", "show me", "help me", "explain", "give me",
	"can you", "could you", "would you", "i want", "i need", "let's", "lets",
}

var sigAssistantWords = []string{"mindforge", "claude", "chatgpt"}

func CleanSig(sig string) string {
	if strings.ContainsAny(sig, "\n\r") {
		return ""
	}
	s := strings.Trim(strings.Join(strings.Fields(sig), " "), " .!?")
	if s == "" {
		return ""
	}
	words := strings.Fields(s)
	if len(words) > maxSigWords || strings.Contains(s, ". ") || strings.Contains(s, "? ") {
		return ""
	}
	lower := strings.ToLower(s)
	for _, w := range sigAssistantWords {
		if strings.Contains(lower, w) {
			return ""
		}
	}
	if len(words) > 1 {
		for _, o := range sigOpeners {
			if lower == o || strings.HasPrefix(lower, o+" ") {
				return ""
			}
		}
	}
	if utf8.RuneCountInString(s) > maxSigRunes {
		return TruncateRunes(s, maxSigRunes)
	}
	return s
}

func cleanRollup(rollup string) string {
	if rollup == "" {
		return ""
	}
	parts := strings.Split(rollup, "; ")
	kept := parts[:0]
	for _, p := range parts {
		if c := CleanSig(p); c != "" {
			kept = append(kept, c)
		}
	}
	return strings.Join(kept, "; ")
}

func MistakeSig(category, subTopic string) string {
	if s := dropGenericPrefix(strings.TrimSpace(subTopic)); s != "" {
		return CleanSig(s)
	}
	if genericCategories[strings.ToLower(strings.TrimSpace(category))] {
		return ""
	}
	return CleanSig(category)
}
