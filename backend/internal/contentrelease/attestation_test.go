package contentrelease

import (
	"errors"
	"strings"
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/verify"
)

// The publish gate: only skips another stage covers are attested, and the labs must have run on the served images.
func TestAttestationCheck(t *testing.T) {
	const digest = "sha256:d"
	ran := verify.LabResult{Key: "ran"}
	images := map[string]string{"img:1": "sha256:a"}
	for _, tc := range []struct {
		name string
		att  Attestation
		want string // substring of the refusal, "" = accepted
	}{
		{"served image matches", Attestation{Result: &verify.Result{Digest: digest, Images: images, Labs: []verify.LabResult{ran}}, ServedImages: images}, ""},
		{"served image differs", Attestation{Result: &verify.Result{Digest: digest, Images: images, Labs: []verify.LabResult{ran}},
			ServedImages: map[string]string{"img:1": "sha256:b"}}, "the platform serves"},
		{"image not served", Attestation{Result: &verify.Result{Digest: digest, Images: images, Labs: []verify.LabResult{ran}},
			ServedImages: map[string]string{}}, "the platform serves"},
		{"result without image ids", Attestation{Result: &verify.Result{Digest: digest, Labs: []verify.LabResult{ran}}, ServedImages: images}, "does not record the images"},
		{"recipe skip covered by blocks verify", Attestation{BlocksVerified: true,
			Result: &verify.Result{Digest: digest, Labs: []verify.LabResult{{Key: "r", Skipped: "s", SkipKind: verify.SkipRecipe}}}}, ""},
		{"code skip needs blocks verified", Attestation{
			Result: &verify.Result{Digest: digest, Labs: []verify.LabResult{{Key: "c", Skipped: "s", SkipKind: verify.SkipCode}}}}, "blocks-verified"},
		{"ungraded lab is never covered", Attestation{BlocksVerified: true,
			Result: &verify.Result{Digest: digest, Labs: []verify.LabResult{{Key: "n", Skipped: "s", SkipKind: verify.SkipNoGrader}}}}, "no other check covers it"},
		{"skip without a kind fails closed", Attestation{BlocksVerified: true,
			Result: &verify.Result{Digest: digest, Labs: []verify.LabResult{{Key: "u", Skipped: "s"}}}}, "no other check covers it"},
	} {
		err := tc.att.check(digest)
		if tc.want == "" {
			if err != nil {
				t.Errorf("%s: %v", tc.name, err)
			}
			continue
		}
		if !errors.Is(err, ErrNotVerified) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", tc.name, err, tc.want)
		}
	}
}
