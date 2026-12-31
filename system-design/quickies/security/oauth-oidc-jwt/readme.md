# OAuth, OpenID Connect and JWT from login to logout

**Say it aloud** — The browser brings back a code. The web server trades it for tokens. The ID token tells the web server who signed in. The access token goes to the API. The refresh token goes back to Keycloak.

Imagine clicking **My alerts** in a dashboard. The dashboard has a server-side backend (a confidential client). A separate Go API owns the alerts. Keycloak handles sign-in. This is the authorization code flow with PKCE.

| Term | Job |
| --- | --- |
| OAuth 2.0 | Lets the dashboard obtain limited access to the API on your behalf. |
| OpenID Connect (OIDC) | Adds login to OAuth. The client requests the `openid` scope and receives an ID token. |
| JWT | A token format. The ID token is a JWT. Here the access token is also a JWT, though OAuth allows opaque access tokens. |
| Bearer | Whoever holds this access token can use it. Send it over TLS and keep it out of logs. |

## Follow one request

```mermaid
sequenceDiagram
    participant B as Browser
    participant W as Dashboard backend
    participant K as Keycloak
    participant A as Go API
    B->>W: GET /alerts
    W-->>B: Redirect to Keycloak with PKCE challenge
    B->>K: Authorization request
    K-->>B: Sign in or reuse SSO, then redirect
    B->>W: GET /callback with code and state
    W->>K: Code, verifier and client authentication
    K-->>W: ID, access and optional refresh tokens
    W->>W: Validate ID token and create session
    W-->>B: Set session cookie and redirect to /alerts
    B->>W: GET /alerts with cookie
    W->>A: GET /alerts with bearer access token
    A->>A: Validate token and check permissions
    A-->>W: Authorized alerts
    W-->>B: Render dashboard
    opt Access token expires and refresh is available
        W->>K: Refresh token and client authentication
        K-->>W: New access token and possibly new refresh token
    end
    B->>W: Sign out
    W->>W: End local session and clear cookie
```

### 1. Set up trust before anyone logs in

Register client `dashboard` in Keycloak with the exact redirect URI `https://app.example.com/callback`. Configure the API audience `alerts-api` and scope `alerts:read`. Those names are examples. Make sure Keycloak actually includes them in the access token.

Start from the configured realm issuer, for example `https://id.example.com/realms/demo`. Its `/.well-known/openid-configuration` document lists the authorization endpoint, token endpoint and public signing key set (JWKS). Verify the issuer matches your configuration.

### 2. Start login

No session cookie? The backend saves the return path and three fresh values in a short-lived login transaction bound to this browser.

| Value | Where it goes | What it checks |
| --- | --- | --- |
| `state` | Out in the request, back on the callback | Does this response belong to the login we started? |
| `nonce` | Out in the request, back inside the signed ID token | Does this ID token belong to this login attempt? |
| PKCE verifier | Stays on the server until the code exchange | Can the party redeeming the code prove it started the exchange? |

The server redirects the browser to Keycloak with these parameters (shown decoded).

```text
response_type=code
client_id=dashboard
redirect_uri=https://app.example.com/callback
scope=openid profile alerts:read
state=<random state>
nonce=<random nonce>
code_challenge=<base64url without padding of SHA256(verifier)>
code_challenge_method=S256
```

### 3. Return through the browser

Keycloak checks the client and redirect URI. It authenticates the user, possibly using an existing SSO session, and asks for consent if required. The dashboard never handles the password.

Keycloak sends the browser back to `/callback?code=...&state=...`. The backend checks the browser binding and state, consumes the transaction once and handles any authorization error. A mismatch stops the flow.

### 4. Exchange the code server to server

The backend authenticates as the registered client and POSTs form data to the token endpoint with `grant_type=authorization_code`, the short-lived single-use code, the same redirect URI and the original `code_verifier`. Keycloak checks the verifier against the challenge and returns tokens directly to the backend.

**Why both checks?** Client authentication identifies the dashboard. PKCE ties this particular code to this particular login attempt.

### 5. Create the local session

Use an OIDC library to validate the ID token, including signature, expected issuer, audience `dashboard`, expiry and nonce. Check the authorized party when applicable. Identify the user by issuer plus subject (`iss`, `sub`).

Create a fresh server-side session. Store tokens there and give the browser only an opaque session cookie with Secure, HttpOnly and an appropriate SameSite policy. Redirect to the saved local path. Protect state-changing requests against CSRF.

### 6. Call the Go API

The browser presents the cookie to the dashboard. The dashboard calls the API with `Authorization: Bearer <access_token>`.

A signed JWT has three parts, `header.payload.signature`. The first two are readable. Decoding them proves nothing about who issued them.

| Go API check | What to look for |
| --- | --- |
| Signature | Use a JWT library, allowed algorithms and keys from the trusted issuer. The header's `kid` selects a cached public key. Refresh keys on rotation with bounded retries. |
| Token purpose | Enforce the issuer's access-token profile. Reject ID tokens. |
| Claims | Require the expected issuer, audience containing `alerts-api` and a valid expiration. Honor `nbf` if present. |
| Authorization | Require `alerts:read` and restrict results to the user's permitted tenant and resources. |

Missing, invalid or expired bearer token? **401**. Valid token without permission? **403**. A valid signature alone never grants access to someone else's alerts.

### 7. Refresh or sign in again

Before expiry, the backend can authenticate to the token endpoint with `grant_type=refresh_token` and its refresh token. Reuse the new access token. If Keycloak rotates refresh tokens, replace the old one atomically. Coordinate concurrent refreshes per session so five browser tabs do not race. If refresh is rejected with `invalid_grant`, end the session and restart login. A 403 calls for a permission check.

### 8. Log out

Invalidate the server session and expire the cookie. Revoke the refresh token when supported. For SSO logout, also redirect the browser to Keycloak's end-session endpoint with an ID token hint and registered post-logout redirect URI as appropriate.

**Interview twist** — A copied access JWT can still pass local checks until expiry. The Go API can verify signatures offline, so it may never hear about logout. Short lifetimes limit that window. For immediate cutoff, design an online revocation check or shared revocation state.

## Test yourself

1. Which two browser redirects carry the challenge and the code respectively?
2. Which server sees the verifier? Which server needs only public signing keys to validate the access JWT?
3. The user logged out of the dashboard and immediately got back in without a password. Which session might still exist?
4. What changes for a browser-only SPA? It is a public client, cannot keep a client secret, and performs the code exchange with PKCE itself.

## References

- [Keycloak OIDC endpoints](https://www.keycloak.org/securing-apps/oidc-layers)
- [OpenID Connect Core, authorization code flow](https://openid.net/specs/openid-connect-core-1_0.html#CodeFlowAuth)
- [PKCE, RFC 7636](https://www.rfc-editor.org/rfc/rfc7636.html)
- [OAuth security best practices, RFC 9700](https://www.rfc-editor.org/rfc/rfc9700.html)
- [JWT access token profile, RFC 9068](https://www.rfc-editor.org/rfc/rfc9068.html)
- [OIDC logout](https://openid.net/specs/openid-connect-rpinitiated-1_0.html)

[Back to system design](../../readme.md)
