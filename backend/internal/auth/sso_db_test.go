package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/crewjam/saml"
	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/nayanjaiswal1/kit/secrets"
)

type ssoWorld struct {
	t      *testing.T
	pool   *pgxpool.Pool
	h      *Handler
	router http.Handler
	org    string
	key    *rsa.PrivateKey
	issuer string
	claims jwt.MapClaims
	pkce   string
}

func newSSOWorld(t *testing.T) *ssoWorld {
	t.Helper()
	vault, err := secrets.New("0123456789abcdef0123456789abcdef", "")
	if err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	w := &ssoWorld{t: t, pool: testdb.New(t), key: key}
	mux := http.NewServeMux()
	idp := httptest.NewServer(mux)
	t.Cleanup(idp.Close)
	w.issuer = idp.URL
	reply := func(v any) http.HandlerFunc {
		return func(rw http.ResponseWriter, _ *http.Request) {
			rw.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(rw).Encode(v)
		}
	}
	mux.HandleFunc("/.well-known/openid-configuration", reply(map[string]any{
		"issuer": idp.URL, "authorization_endpoint": idp.URL + "/authorize", "token_endpoint": idp.URL + "/token", "jwks_uri": idp.URL + "/keys",
		"id_token_signing_alg_values_supported": []string{"RS256"},
	}))
	mux.HandleFunc("/keys", reply(map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "k",
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}}}))
	mux.HandleFunc("/token", func(rw http.ResponseWriter, r *http.Request) {
		sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != w.pkce {
			http.Error(rw, "pkce", http.StatusBadRequest)
			return
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, w.claims)
		tok.Header["kid"] = "k"
		signed, err := tok.SignedString(key)
		if err != nil {
			t.Error(err)
		}
		reply(map[string]any{"access_token": "a", "token_type": "Bearer", "id_token": signed})(rw, r)
	})

	w.scan(&w.org, `INSERT INTO organizations (slug, name) VALUES ('acme', 'Acme') RETURNING id::text`)
	secret, err := vault.Encrypt([]byte("s3cret"))
	if err != nil {
		t.Fatal(err)
	}
	w.exec(`INSERT INTO org_domains (org_id, domain, verified, verification_token) VALUES ($1, 'acme.test', true, 'v')`, w.org)
	w.exec(`INSERT INTO org_auth_config (org_id, sso_enabled, sso_provider, oidc_issuer_url, oidc_client_id, oidc_client_secret_enc, role_claim, role_map)
	        VALUES ($1, true, 'oidc', $2, 'client', $3, 'title', '{"Professor":"instructor","Dean":"admin"}')`, w.org, idp.URL, secret)

	w.h = &Handler{pool: w.pool, vault: vault, ssoHTTP: idp.Client(),
		cfg: &config.Config{BackendURL: "https://api.test", FrontendURL: "https://app.test", DefaultOrgID: "00000000-0000-0000-0000-000000000001"}}
	r := chi.NewRouter()
	r.Get("/api/auth/sso/start", w.h.HandleSSOStart)
	r.Get("/api/auth/sso/{slug}/login", w.h.HandleSSOLogin)
	r.Get("/api/auth/sso/{slug}/callback", w.h.HandleSSOCallback)
	r.Get("/api/auth/sso/{slug}/metadata", w.h.HandleSAMLMetadata)
	r.Post("/api/auth/sso/{slug}/acs", w.h.HandleSAMLACS)
	w.router = r
	return w
}

func (w *ssoWorld) scan(dst any, sql string, args ...any) {
	w.t.Helper()
	if err := w.pool.QueryRow(context.Background(), sql, args...).Scan(dst); err != nil {
		w.t.Fatal(err)
	}
}

func (w *ssoWorld) exec(sql string, args ...any) {
	w.t.Helper()
	if _, err := w.pool.Exec(context.Background(), sql, args...); err != nil {
		w.t.Fatal(err)
	}
}

func (w *ssoWorld) send(req *http.Request) *url.URL {
	w.t.Helper()
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)
	loc, err := url.Parse(rec.Header().Get("Location"))
	if err != nil || rec.Code != http.StatusSeeOther {
		w.t.Fatalf("%s %s: status %d, location %q: %v", req.Method, req.URL.Path, rec.Code, rec.Header().Get("Location"), err)
	}
	return loc
}

func (w *ssoWorld) get(path string) *url.URL {
	w.t.Helper()
	return w.send(httptest.NewRequest(http.MethodGet, "https://api.test"+path, nil))
}

func (w *ssoWorld) begin() url.Values {
	w.t.Helper()
	q := w.get("/api/auth/sso/acme/login").Query()
	w.pkce = q.Get("code_challenge")
	return q
}

func (w *ssoWorld) signIn(email string, change func(jwt.MapClaims)) string {
	w.t.Helper()
	q := w.begin()
	w.claims = jwt.MapClaims{"iss": w.issuer, "aud": "client", "sub": "sub-" + email, "nonce": q.Get("nonce"), "email": email, "email_verified": true,
		"name": "Person", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Minute).Unix()}
	if change != nil {
		change(w.claims)
	}
	return w.get("/api/auth/sso/acme/callback?code=c&state=" + q.Get("state")).Query().Get("error")
}

func (w *ssoWorld) user(email string) (id string) {
	w.t.Helper()
	w.scan(&id, `INSERT INTO users (email, name, email_verified) VALUES ($1, 'U', true) RETURNING id::text`, email)
	return id
}

func (w *ssoWorld) role(email string) (role string) {
	w.t.Helper()
	w.scan(&role, `SELECT COALESCE((SELECT m.role FROM org_members m JOIN users u ON u.id = m.user_id WHERE u.email = $1 AND m.org_id = $2), '')`, email, w.org)
	return role
}

func (w *ssoWorld) events(event string) (n int) {
	w.t.Helper()
	w.scan(&n, `SELECT count(*) FROM auth_events WHERE event = $1`, event)
	return n
}

func TestSSOCreatesMembersInThatOrganizationOnly(t *testing.T) {
	w := newSSOWorld(t)
	for email, c := range map[string]struct {
		title any
		role  string
	}{
		"prof@acme.test":  {[]string{"Staff", "Professor"}, "instructor"},
		"dean@acme.test":  {"Dean", "learner"},
		"plain@acme.test": {nil, "learner"},
	} {
		if code := w.signIn(email, func(m jwt.MapClaims) { m["title"] = c.title }); code != "" {
			t.Fatalf("%s: %s", email, code)
		}
		if got := w.role(email); got != c.role {
			t.Errorf("%s has role %q, want %q", email, got, c.role)
		}
	}
	var others int
	w.scan(&others, `SELECT count(*) FROM org_members m JOIN users u ON u.id = m.user_id WHERE u.email LIKE '%@acme.test' AND (m.org_id <> $1 OR u.platform_role <> 'user')`, w.org)
	if others != 0 || w.events("sso_jit_create") != 3 || w.events("sso_login") != 3 {
		t.Fatalf("others = %d, created = %d, logins = %d", others, w.events("sso_jit_create"), w.events("sso_login"))
	}
}

func TestSSORejectsBadIdentities(t *testing.T) {
	w := newSSOWorld(t)
	for name, change := range map[string]func(jwt.MapClaims){
		"replayed nonce":   func(m jwt.MapClaims) { m["nonce"] = "from-an-older-sign-in" },
		"wrong issuer":     func(m jwt.MapClaims) { m["iss"] = "https://evil.test" },
		"wrong audience":   func(m jwt.MapClaims) { m["aud"] = "other" },
		"expired":          func(m jwt.MapClaims) { m["exp"] = time.Now().Add(-10 * time.Minute).Unix() },
		"unverified email": func(m jwt.MapClaims) { m["email_verified"] = false },
		"unknown domain":   func(m jwt.MapClaims) { m["email"] = "x@acme.test@other.test" },
	} {
		if code := w.signIn("new@acme.test", change); code != "sso_rejected" {
			t.Errorf("%s: error = %q, want sso_rejected", name, code)
		}
	}
	var users int
	w.scan(&users, `SELECT count(*) FROM users WHERE email LIKE '%acme.test%'`)
	if users != 0 {
		t.Fatalf("%d users were created", users)
	}

	w.exec(`UPDATE org_domains SET verified = false`)
	if code := w.signIn("new@acme.test", nil); code != "sso_rejected" {
		t.Errorf("unverified domain: %q", code)
	}
	w.exec(`UPDATE org_auth_config SET sso_enabled = false`)
	if code := w.get("/api/auth/sso/acme/login").Query().Get("error"); code != "sso_unavailable" {
		t.Errorf("sso turned off: %q", code)
	}
}

func TestSSOStateIsRandomAndSingleUse(t *testing.T) {
	w := newSSOWorld(t)
	if code := w.get("/api/auth/sso/acme/callback?code=c&state=forged").Query().Get("error"); code != "state_mismatch" {
		t.Fatalf("forged state: %q", code)
	}
	if code := w.signIn("one@acme.test", nil); code != "" {
		t.Fatal(code)
	}
	q := w.begin()
	w.claims["nonce"] = q.Get("nonce")
	callback := "/api/auth/sso/acme/callback?code=c&state=" + q.Get("state")
	if code := w.get(callback).Query().Get("error"); code != "" {
		t.Fatal(code)
	}
	if code := w.get(callback).Query().Get("error"); code != "state_mismatch" {
		t.Fatalf("replayed state: %q", code)
	}
}

func TestSSOLinksOnlyAccountsOfThisOrganization(t *testing.T) {
	w := newSSOWorld(t)
	var rival string
	w.scan(&rival, `INSERT INTO organizations (slug, name) VALUES ('rival', 'Rival') RETURNING id::text`)
	member, outsider, gone, staff := w.user("member@acme.test"), w.user("outsider@acme.test"), w.user("gone@acme.test"), w.user("staff@acme.test")
	w.user("solo@acme.test")
	w.exec(`INSERT INTO org_members (org_id, user_id, role) VALUES ($1, $2, 'admin')`, w.org, member)
	w.exec(`INSERT INTO org_members (org_id, user_id) VALUES ($1, $2)`, rival, outsider)
	w.exec(`INSERT INTO org_members (org_id, user_id, status) VALUES ($1, $2, 'suspended')`, w.org, gone)
	w.exec(`UPDATE users SET platform_role = 'platform_admin' WHERE id = $1`, staff)

	for email, want := range map[string]string{
		"member@acme.test": "", "solo@acme.test": "", "outsider@acme.test": "sso_rejected", "gone@acme.test": "sso_rejected", "staff@acme.test": "sso_rejected",
	} {
		if code := w.signIn(email, nil); code != want {
			t.Errorf("%s: error = %q, want %q", email, code, want)
		}
	}
	if w.role("member@acme.test") != "admin" || w.role("solo@acme.test") != "learner" || w.role("outsider@acme.test") != "" {
		t.Error("roles changed for a linked or refused account")
	}
	if n := w.events("sso_link"); n != 2 {
		t.Errorf("sso_link events = %d, want 2", n)
	}
	w.exec(`UPDATE org_members SET status = 'removed' WHERE user_id = $1`, member)
	if code := w.signIn("member@acme.test", nil); code != "sso_rejected" {
		t.Errorf("a removed member signed in: %q", code)
	}
	w.exec(`UPDATE organizations SET seat_limit = 1 WHERE id = $1`, w.org)
	if code := w.signIn("late@acme.test", nil); code != "sso_seats" {
		t.Errorf("no free seat: %q", code)
	}
}

func TestRequiredSSORefusesOtherSignInsForItsDomainsOnly(t *testing.T) {
	w := newSSOWorld(t)
	w.exec(`UPDATE org_auth_config SET require_sso = true`)
	for email, want := range map[string]int{"a@acme.test": http.StatusForbidden, "a@" + testdomain.Domain: http.StatusOK} {
		rec := httptest.NewRecorder()
		w.h.ssoGate(rec, httptest.NewRequest(http.MethodPost, "/", nil), email)
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d", email, rec.Code, want)
		}
	}
	if loc := w.get("/api/auth/sso/start?email=A%40ACME.test"); loc.Path != "/api/auth/sso/acme/login" {
		t.Errorf("start led to %s", loc)
	}
	w.exec(`UPDATE org_domains SET verified = false`)
	if required, err := w.h.ssoRequired(context.Background(), "a@acme.test"); err != nil || required {
		t.Errorf("an unverified domain was enforced: %v %v", required, err)
	}
}

type samlIDP struct {
	session *saml.Session
	sp      *saml.EntityDescriptor
}

func (s samlIDP) GetSession(http.ResponseWriter, *http.Request, *saml.IdpAuthnRequest) *saml.Session {
	return s.session
}

func (s samlIDP) GetServiceProvider(_ *http.Request, id string) (*saml.EntityDescriptor, error) {
	if id != s.sp.EntityID {
		return nil, os.ErrNotExist
	}
	return s.sp, nil
}

var formValue = regexp.MustCompile(`name="(SAMLResponse|RelayState)" value="([^"]*)"`)

func TestSAMLSignIn(t *testing.T) {
	w := newSSOWorld(t)
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "idp"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, w.key.Public(), w.key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://api.test/api/auth/sso/acme/metadata", nil))
	sp := &saml.EntityDescriptor{}
	if err := xml.Unmarshal(rec.Body.Bytes(), sp); err != nil {
		t.Fatalf("metadata: %v: %s", err, rec.Body)
	}
	backend := samlIDP{sp: sp, session: &saml.Session{ID: "s", CreateTime: time.Now(), ExpireTime: time.Now().Add(time.Hour), Index: "1",
		NameID: "employee-7", UserEmail: "saml@acme.test", UserCommonName: "Sam",
		CustomAttributes: []saml.Attribute{{Name: "title", Values: []saml.AttributeValue{{Type: "xs:string", Value: "Professor"}}}}}}
	idp := &saml.IdentityProvider{Key: w.key, Certificate: cert, MetadataURL: url.URL{Scheme: "https", Host: "idp.test", Path: "/metadata"},
		SSOURL: url.URL{Scheme: "https", Host: "idp.test", Path: "/sso"}, SessionProvider: backend, ServiceProviderProvider: backend}
	metadata, err := xml.Marshal(idp.Metadata())
	if err != nil {
		t.Fatal(err)
	}
	w.exec(`UPDATE org_auth_config SET sso_provider = 'saml', saml_metadata_xml = $1`, string(metadata))

	respond := func() url.Values {
		t.Helper()
		loc := w.get("/api/auth/sso/acme/login")
		out := httptest.NewRecorder()
		idp.ServeSSO(out, httptest.NewRequest(http.MethodGet, loc.String(), nil))
		form := url.Values{}
		for _, m := range formValue.FindAllSubmatch(bytes.ReplaceAll(out.Body.Bytes(), []byte("&#43;"), []byte("+")), -1) {
			form.Set(string(m[1]), string(m[2]))
		}
		if form.Get("SAMLResponse") == "" {
			t.Fatalf("idp answered %d: %s", out.Code, out.Body)
		}
		return form
	}
	post := func(form url.Values) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "https://api.test/api/auth/sso/acme/acs", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return w.send(req).Query().Get("error")
	}

	first := respond()
	if code := post(first); code != "" {
		t.Fatalf("sign-in failed: %s", code)
	}
	if role := w.role("saml@acme.test"); role != "instructor" {
		t.Fatalf("role = %q, want instructor", role)
	}
	if code := post(first); code != "state_mismatch" {
		t.Errorf("replayed form: %q", code)
	}
	second := respond()
	if code := post(url.Values{"SAMLResponse": first["SAMLResponse"], "RelayState": second["RelayState"]}); code != "sso_rejected" {
		t.Errorf("old assertion with a new state: %q", code)
	}
	third := respond()
	raw, err := base64.StdEncoding.DecodeString(third.Get("SAMLResponse"))
	if err != nil {
		t.Fatal(err)
	}
	third.Set("SAMLResponse", base64.StdEncoding.EncodeToString(bytes.ReplaceAll(raw, []byte("saml@acme.test"), []byte("boss@acme.test"))))
	if code := post(third); code != "sso_rejected" {
		t.Errorf("changed assertion: %q", code)
	}

	store := assertionStore{ctx: context.Background(), pool: w.pool, orgID: w.org}
	if err := store.Consume("id-1", time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := store.Consume("id-1", time.Now().Add(time.Minute)); err != saml.ErrAssertionReplayed {
		t.Errorf("replayed assertion id: %v", err)
	}
}

func TestSSOExchangeKeepsTheBrowserBinding(t *testing.T) {
	w := newSSOWorld(t)
	id := w.user("bind@acme.test")
	token, err := w.h.newExchangeToken(context.Background(), id, authtoken.Hash("mine"), ssoMethod)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	w.h.HandleSocialExchange(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"token":"`+token+`","nonce":"theirs"}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("another browser finished the sign-in: %d", rec.Code)
	}
}
