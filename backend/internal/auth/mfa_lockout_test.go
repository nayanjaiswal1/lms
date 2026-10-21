package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-webauthn/webauthn/webauthn"
	"golang.org/x/crypto/bcrypt"

	"github.com/mindforge/backend/internal/ratelimit"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/mindforge/backend/internal/testredis"
)

func seedChallenge(t *testing.T, h *Handler, userID, token string) {
	t.Helper()
	payload, _ := json.Marshal(mfaChallenge{UserID: userID, Method: "password"})
	if err := h.rdb.Set(context.Background(), challengeKey(token), payload, mfaChallengeTTL).Err(); err != nil {
		t.Fatalf("seed challenge: %v", err)
	}
}

func verifyReq(token, code string) *http.Request {
	body, _ := json.Marshal(challengeCodeRequest{Challenge: token, Code: code})
	return httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(body)))
}

// The 24h per-account failure ceiling refuses further verification and kills
// outstanding challenges, however many fresh ones the attacker mints.
func TestMFAAccountFailureCeiling(t *testing.T) {
	h, userID := newMFAHandler(t)
	h.rdb = testredis.New(t)
	h.limiter = ratelimit.New(h.rdb)
	h.cfg.MFAFailMax = 4
	enrol(t, h, userID)
	ctx := context.Background()

	for i := 0; i < 4; i++ {
		if _, err := h.checkSecondFactor(ctx, userID, "000000"); err == nil {
			t.Fatal("bad code accepted")
		}
	}
	rec := httptest.NewRecorder()
	if !h.mfaLimited(rec, httptest.NewRequest(http.MethodPost, "/", nil), userID) {
		t.Fatal("account not locked after MFAFailMax failures")
	}
	seedChallenge(t, h, userID, "tok-new")
	rec = httptest.NewRecorder()
	if _, ok := h.peekChallenge(rec, httptest.NewRequest(http.MethodPost, "/", nil), "tok-new", false); ok {
		t.Fatal("challenge still usable on a locked account")
	}
	if h.rdb.Exists(ctx, challengeKey("tok-new")).Val() != 0 {
		t.Fatal("locked account's challenge not deleted")
	}
}

// Three wrong codes burn the challenge even though the account is not locked.
func TestMFAChallengeDeletedAfterBadCodes(t *testing.T) {
	h, userID := newMFAHandler(t)
	h.rdb = testredis.New(t)
	h.limiter = ratelimit.New(h.rdb)
	enrol(t, h, userID)
	seedChallenge(t, h, userID, "tok")

	for i := 0; i < mfaChallengeFailMax; i++ {
		rec := httptest.NewRecorder()
		h.HandleMFAVerify(rec, verifyReq("tok", "000000"))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: got %d, want 401", i, rec.Code)
		}
	}
	if h.rdb.Exists(context.Background(), challengeKey("tok")).Val() != 0 {
		t.Fatal("challenge survived 3 bad codes")
	}
}

// Passkey registration and TOTP setup demand step-up: no/incorrect password is refused.
func TestSetupEndpointsRequireStepUp(t *testing.T) {
	h, userID := newMFAHandler(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("s3cret-pass"), bcrypt.MinCost)
	if _, err := h.pool.Exec(context.Background(), `UPDATE users SET password_hash = $2 WHERE id = $1`, userID, string(hash)); err != nil {
		t.Fatalf("set password: %v", err)
	}
	h.wa, _ = webauthn.New(&webauthn.Config{RPID: "localhost", RPDisplayName: "t", RPOrigins: []string{"http://localhost"}})

	for name, fn := range map[string]http.HandlerFunc{"mfa setup": h.HandleMFASetup, "passkey register": h.HandleWebAuthnRegisterBegin} {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"password":"wrong"}`))
		req = req.WithContext(SetClaims(req.Context(), &Claims{UserID: userID}))
		rec := httptest.NewRecorder()
		fn(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s with wrong password: got %d, want 403", name, rec.Code)
		}
	}
}

// Login begin is identical for known and unknown emails (no allowCredentials)
// and demands user verification.
func TestWebAuthnLoginBeginDoesNotLeakAccounts(t *testing.T) {
	h, _ := newMFAHandler(t)
	h.rdb = testredis.New(t)
	h.wa, _ = webauthn.New(&webauthn.Config{RPID: "localhost", RPDisplayName: "t", RPOrigins: []string{"http://localhost"}})

	for _, email := range []string{"mfa-user@" + testdomain.Domain, "nobody@example.com"} {
		rec := httptest.NewRecorder()
		h.HandleWebAuthnLoginBegin(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"`+email+`"}`)))
		var out struct {
			Data struct {
				Options struct {
					PublicKey struct {
						AllowCredentials []any  `json:"allowCredentials"`
						UserVerification string `json:"userVerification"`
					} `json:"publicKey"`
				} `json:"options"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode: %v (%s)", err, rec.Body.String())
		}
		if len(out.Data.Options.PublicKey.AllowCredentials) != 0 || out.Data.Options.PublicKey.UserVerification != "required" {
			t.Errorf("%s: %s", email, rec.Body.String())
		}
	}
}
