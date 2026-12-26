package auth

import (
	"context"
	"testing"

	"github.com/nayanjaiswal1/kit/llm"
)

func TestSetClaimsAttributesAIUsageToTheOrganization(t *testing.T) {
	ctx := SetClaims(context.Background(), &Claims{OrgID: "org-1"})
	if got := llm.OrgFrom(ctx); got != "org-1" {
		t.Fatalf("AI usage org = %q, want org-1", got)
	}
}
