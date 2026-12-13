package whatsnew

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCreateRejectsInvalidInput(t *testing.T) {
	valid := Entry{Title: "t", Description: "d", Icon: "sparkles", CTALabel: "Go", CTAHref: "/diary"}

	cases := []struct {
		name string
		e    Entry
	}{
		{"empty title", valid.with(func(e *Entry) { e.Title = "" })},
		{"title too long", valid.with(func(e *Entry) { e.Title = strings.Repeat("x", 121) })},
		{"empty description", valid.with(func(e *Entry) { e.Description = "" })},
		{"empty cta_label", valid.with(func(e *Entry) { e.CTALabel = "" })},
		{"empty cta_href", valid.with(func(e *Entry) { e.CTAHref = "" })},
		{"script cta_href", valid.with(func(e *Entry) { e.CTAHref = "javascript:alert(1)" })},
		{"protocol-relative cta_href", valid.with(func(e *Entry) { e.CTAHref = "//evil.example" })},
		{"unknown icon", valid.with(func(e *Entry) { e.Icon = "not-a-real-icon" })},
	}

	s := NewService(nil)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.Create(context.Background(), tc.e); !errors.Is(err, ErrInvalid) {
				t.Fatalf("Create(%+v) error = %v, want ErrInvalid", tc.e, err)
			}
		})
	}
}

func (e Entry) with(mutate func(*Entry)) Entry {
	mutate(&e)
	return e
}

func TestWithSafeLinksDropsEntriesSavedBeforeValidation(t *testing.T) {
	got := withSafeLinks([]Entry{
		{ID: "a", CTAHref: "/diary"},
		{ID: "b", CTAHref: "javascript:alert(1)"},
		{ID: "c", CTAHref: "//evil.example"},
		{ID: "d", CTAHref: "https://sadhaklab.in/x"},
	})
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "d" {
		t.Fatalf("got %+v, want entries a and d", got)
	}
}
