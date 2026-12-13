package config

import "testing"

func TestResolveLLMModel(t *testing.T) {
	cases := []struct {
		name, provider, model, baseURL, want string
		wantErr                              bool
	}{
		{"gemini default", "gemini", "", "", "gemini-3.8-flash", false},
		{"anthropic default", "anthropic", "", "", "claude-sonnet-4-6", false},
		{"explicit model kept", "gemini", "gemini-3.6-flash", "", "gemini-3.6-flash", false},
		{"claude model sent to gemini falls back", "gemini", "claude-sonnet-5-5", "", "gemini-3.8-flash", true},
		{"gateway may rename models", "gemini", "my-proxy-model", "https://gateway.example.com/v1", "my-proxy-model", false},
		{"disabled ignores model", "disabled", "anything", "", "anything", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveLLMModel(tc.provider, tc.model, tc.baseURL)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("model = %q, want %q", got, tc.want)
			}
		})
	}
}
