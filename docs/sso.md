# Single sign-on

Code: `backend/internal/auth/sso.go` (OpenID Connect and account rules), `sso_saml.go` (SAML 2.0), `backend/internal/orgs/sso.go` (settings). Migration `022_sso.sql`.

1. An organization verifies its email domain, saves its identity provider under Organization > Authentication, and turns SSO on (platform staff approve that change).
2. `GET /api/auth/sso/{slug}/login` saves a one-time state on the server for 10 minutes and sends the browser to the provider. OpenID uses PKCE and a nonce. SAML answers go to `POST /api/auth/sso/{slug}/acs`.
3. The callback uses up the state, checks the token or signed assertion, then finds or creates the person. The browser finishes through `/auth/callback`, which must present the cookie set in step 2. A sign-in started in one browser cannot be finished in another.

Rules for accounts:

- The provider must say the email is verified (`email_verified`, or `xms_edov` from Microsoft Entra ID, which has to be added there as an optional claim). The domain must be verified for that organization.
- New people are created in that organization only. Role rules can give learner, mentor or instructor, never an admin role. Rules apply when a person joins; later sign-ins do not change roles.
- An existing account is linked when it is already a member, or belongs to no other organization. Suspended and removed members, members of another organization only, and platform staff are refused.
- "Require single sign-on" refuses password, passkey and social sign-in for the verified domains. It can only be turned on after one SSO sign-in worked. Sessions that are already open stay open.

`auth_events` gets `sso_login`, `sso_jit_create`, `sso_link` and `sso_reject`. The reason for a refusal is in the server log only.
