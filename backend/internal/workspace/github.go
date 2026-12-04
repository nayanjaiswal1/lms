package workspace

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const githubHTTPTimeout = 8 * time.Second

const githubMaxBodyBytes = 1 << 20

func githubUsernameFrom(raw string) string {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "https://")
	trimmed = strings.TrimPrefix(trimmed, "http://")
	trimmed = strings.TrimPrefix(trimmed, "www.")
	trimmed = strings.TrimPrefix(trimmed, "github.com/")
	trimmed = strings.Trim(trimmed, "/")
	if slash := strings.Index(trimmed, "/"); slash >= 0 {
		trimmed = trimmed[:slash]
	}
	return trimmed
}

type githubUser struct {
	PublicRepos int `json:"public_repos"`
	Followers   int `json:"followers"`
}

type githubRepo struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Stars    int    `json:"stargazers_count"`
	Fork     bool   `json:"fork"`
}

type githubAppAuth struct{ clientID, clientSecret string }

func fetchGitHubSignal(ctx context.Context, auth githubAppAuth, rawProfileURL string) string {
	username := githubUsernameFrom(rawProfileURL)
	if username == "" {
		return ""
	}
	client := &http.Client{Timeout: githubHTTPTimeout}

	user, ok := fetchGitHubJSON[githubUser](ctx, client, auth, "https://api.github.com/users/"+url.PathEscape(username))
	if !ok {
		return ""
	}
	repos, _ := fetchGitHubJSON[[]githubRepo](ctx, client, auth, "https://api.github.com/users/"+url.PathEscape(username)+"/repos?sort=pushed&per_page=8")

	langs := map[string]bool{}
	var order []string
	stars, active := 0, 0
	for _, repo := range repos {
		if repo.Fork {
			continue
		}
		active++
		stars += repo.Stars
		if repo.Language != "" && !langs[repo.Language] {
			langs[repo.Language] = true
			order = append(order, repo.Language)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "GitHub: %d public repos, %d followers; %d recently pushed original repos, %d total stars on them.", user.PublicRepos, user.Followers, active, stars)
	if len(order) > 0 {
		fmt.Fprintf(&b, " Languages: %s.", strings.Join(order, ", "))
	}
	return b.String()
}

func fetchGitHubJSON[T any](ctx context.Context, client *http.Client, auth githubAppAuth, apiURL string) (T, bool) {
	var out T
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return out, false
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "mindforge-project-marketplace")
	if auth.clientID != "" && auth.clientSecret != "" {
		req.SetBasicAuth(auth.clientID, auth.clientSecret)
	}

	resp, err := client.Do(req)
	if err != nil {
		return out, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, false
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, githubMaxBodyBytes)).Decode(&out); err != nil {
		return out, false
	}
	return out, true
}
