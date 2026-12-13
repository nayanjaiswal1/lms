package whatsnew

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

type Service struct {
	repo *Repo
}

func NewService(repo *Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListPublished(ctx context.Context) ([]Entry, error) {
	entries, err := s.repo.ListPublished(ctx)
	if err != nil {
		return nil, err
	}
	return withSafeLinks(entries), nil
}

func withSafeLinks(entries []Entry) []Entry {
	out := entries[:0]
	for _, e := range entries {
		if safeLink(strings.TrimSpace(e.CTAHref)) {
			out = append(out, e)
		}
	}
	return out
}

func (s *Service) ListAll(ctx context.Context) ([]Entry, error) {
	return s.repo.ListAll(ctx)
}

func validate(e *Entry) error {
	e.Title = strings.TrimSpace(e.Title)
	e.Description = strings.TrimSpace(e.Description)
	e.CTALabel = strings.TrimSpace(e.CTALabel)
	e.CTAHref = strings.TrimSpace(e.CTAHref)

	if e.Title == "" || len(e.Title) > 120 {
		return fmt.Errorf("%w: title must be 1-120 characters", ErrInvalid)
	}
	if e.Description == "" || len(e.Description) > 500 {
		return fmt.Errorf("%w: description must be 1-500 characters", ErrInvalid)
	}
	if e.CTALabel == "" || len(e.CTALabel) > 40 {
		return fmt.Errorf("%w: cta_label must be 1-40 characters", ErrInvalid)
	}
	if e.CTAHref == "" {
		return fmt.Errorf("%w: cta_href is required", ErrInvalid)
	}
	if !safeLink(e.CTAHref) {
		return fmt.Errorf("%w: cta_href must be a path starting with / or an http(s) link", ErrInvalid)
	}
	if _, ok := AllowedIcons[e.Icon]; !ok {
		return fmt.Errorf("%w: icon must be one of the platform's supported icons", ErrInvalid)
	}
	return nil
}

func safeLink(href string) bool {
	if strings.HasPrefix(href, "/") {
		return !strings.HasPrefix(href, "//") && !strings.HasPrefix(href, "/\\")
	}
	u, err := url.Parse(href)
	if err != nil {
		return false
	}
	return (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func (s *Service) Create(ctx context.Context, e Entry) (Entry, error) {
	if err := validate(&e); err != nil {
		return Entry{}, err
	}
	return s.repo.Create(ctx, e)
}

func (s *Service) Update(ctx context.Context, id string, e Entry, actorID string) (Entry, error) {
	if err := validate(&e); err != nil {
		return Entry{}, err
	}
	return s.repo.Update(ctx, id, e, actorID)
}

func (s *Service) Delete(ctx context.Context, id, actorID string) error {
	return s.repo.Delete(ctx, id, actorID)
}
