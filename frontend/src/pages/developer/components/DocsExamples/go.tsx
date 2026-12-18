import { getPreferredBackendOrigin } from "../../../../api/client";
import type { TFunction } from "i18next";
import type { ExamplePageProps } from "./ExamplePage";

export function getGoExampleProps(t: TFunction): ExamplePageProps {
  const issuer = getPreferredBackendOrigin();
  const authorizeCode = `package main

import (
  "crypto/rand"
  "crypto/sha256"
  "encoding/base64"
  "fmt"
  "net/url"
)

func randomBase64URL(n int) (string, error) {
  buf := make([]byte, n)
  if _, err := rand.Read(buf); err != nil {
    return "", err
  }
  return base64.RawURLEncoding.EncodeToString(buf), nil
}

func main() {
  codeVerifier, err := randomBase64URL(32)
  if err != nil {
    panic(err)
  }
  sum := sha256.Sum256([]byte(codeVerifier))
  codeChallenge := base64.RawURLEncoding.EncodeToString(sum[:])

  state, err := randomBase64URL(32)
  if err != nil {
    panic(err)
  }
  nonce, err := randomBase64URL(32)
  if err != nil {
    panic(err)
  }

  // Persist state, nonce, and codeVerifier in server session (HttpOnly cookie / Redis)
  // before redirecting the browser.

  params := url.Values{}
  params.Set("client_id", "your-client-id")
  params.Set("redirect_uri", "https://client.example.com/callback")
  params.Set("response_type", "code")
  params.Set("scope", "openid profile email")
  params.Set("state", state)
  params.Set("nonce", nonce)
  params.Set("code_challenge", codeChallenge)
  params.Set("code_challenge_method", "S256")

  fmt.Println("${issuer}/oauth2/authorize?" + params.Encode())
}`;
  const callbackErrorCode = `package main

import (
  "crypto/subtle"
  "fmt"
  "net/http"
)

func handleCallback(w http.ResponseWriter, r *http.Request, expectedState string) {
  state := r.URL.Query().Get("state")
  if expectedState == "" || subtle.ConstantTimeCompare([]byte(state), []byte(expectedState)) != 1 {
    http.Error(w, "invalid state", http.StatusBadRequest)
    return
  }

  if errCode := r.URL.Query().Get("error"); errCode != "" {
    errDesc := r.URL.Query().Get("error_description")
    fmt.Printf("oidc callback rejected: error=%s description=%s state=%s\\n", errCode, errDesc, state)

    switch errCode {
    case "login_required", "consent_required", "interaction_required":
      // Returned on silent prompt=none checks; restart interactive login without prompt=none.
      http.Redirect(w, r, "/login", http.StatusFound)
    case "access_denied":
      // User canceled consent, lost group/app access, or is banned from the current app.
      http.Error(w, "current account cannot complete authorization", http.StatusForbidden)
    default:
      http.Error(w, "authorization failed", http.StatusBadRequest)
    }
    return
  }

  code := r.URL.Query().Get("code")
  if code == "" {
    http.Error(w, "missing authorization code", http.StatusBadRequest)
    return
  }
  _ = code
}`;
  const tokenCode = `package main

import (
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "net/url"
  "strings"
  "time"
)

func exchangeCode(code string, verifier string) (map[string]any, error) {
  form := url.Values{}
  form.Set("grant_type", "authorization_code")
  form.Set("client_id", "your-client-id")
  form.Set("client_secret", "your-client-secret")
  form.Set("code", code)
  form.Set("redirect_uri", "https://client.example.com/callback")
  form.Set("code_verifier", verifier)

  req, err := http.NewRequest(http.MethodPost, "${issuer}/oauth2/token", strings.NewReader(form.Encode()))
  if err != nil {
    return nil, err
  }
  req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

  client := &http.Client{Timeout: 10 * time.Second}
  resp, err := client.Do(req)
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()

  body, err := io.ReadAll(resp.Body)
  if err != nil {
    return nil, err
  }
  if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("token exchange failed: status=%d body=%s", resp.StatusCode, string(body))
  }

  var token map[string]any
  err = json.Unmarshal(body, &token)
  return token, err
}`;
  const verifyIdTokenCode = `package main

import (
  "context"
  "crypto/subtle"
  "fmt"
  "net/http"
  "time"

  "github.com/coreos/go-oidc/v3/oidc"
)

func verifyIDToken(ctx context.Context, rawIDToken string, clientID string, expectedNonce string) error {
  ctx = oidc.ClientContext(ctx, &http.Client{Timeout: 10 * time.Second})

  provider, err := oidc.NewProvider(ctx, "${issuer}")
  if err != nil {
    return err
  }

  verifier := provider.Verifier(&oidc.Config{ClientID: clientID})
  token, err := verifier.Verify(ctx, rawIDToken)
  if err != nil {
    return err
  }

  var claims struct {
    Nonce string \`json:"nonce"\`
    Sub   string \`json:"sub"\`
  }
  if err := token.Claims(&claims); err != nil {
    return err
  }
  if expectedNonce == "" || subtle.ConstantTimeCompare([]byte(claims.Nonce), []byte(expectedNonce)) != 1 {
    return fmt.Errorf("nonce mismatch")
  }

  fmt.Println("stable user id:", claims.Sub)
  return nil
}`;
  const userInfoCode = `package main

import (
  "encoding/json"
  "fmt"
  "net/http"
  "time"
)

func fetchUserInfo(accessToken string) (map[string]any, error) {
  req, err := http.NewRequest(http.MethodGet, "${issuer}/oauth2/userinfo", nil)
  if err != nil {
    return nil, err
  }
  req.Header.Set("Authorization", "Bearer "+accessToken)

  client := &http.Client{Timeout: 10 * time.Second}
  resp, err := client.Do(req)
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("userinfo request failed: status=%d", resp.StatusCode)
  }

  var profile map[string]any
  err = json.NewDecoder(resp.Body).Decode(&profile)
  return profile, err
}`;
  const refreshCode = `package main

import (
  "encoding/json"
  "fmt"
  "net/http"
  "net/url"
  "strings"
  "time"
)

func refreshToken(refreshToken string) (map[string]any, error) {
  form := url.Values{}
  form.Set("grant_type", "refresh_token")
  form.Set("client_id", "your-client-id")
  form.Set("client_secret", "your-client-secret")
  form.Set("refresh_token", refreshToken)

  req, err := http.NewRequest(http.MethodPost, "${issuer}/oauth2/token", strings.NewReader(form.Encode()))
  if err != nil {
    return nil, err
  }
  req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

  client := &http.Client{Timeout: 10 * time.Second}
  resp, err := client.Do(req)
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("refresh failed: status=%d", resp.StatusCode)
  }

  var token map[string]any
  err = json.NewDecoder(resp.Body).Decode(&token)
  return token, err
}`;
  const m2mCode = `package main

import (
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "net/url"
  "strings"
  "time"
)

// expires_in is 900 (15 minutes). Cache the M2M access_token in memory/Redis
// and refresh it ~60 seconds before expiry instead of requesting a new token per call.
func fetchM2MToken() (map[string]any, error) {
  form := url.Values{}
  form.Set("grant_type", "client_credentials")
  form.Set("audience", "https://api.example.com/orders")
  form.Set("scope", "orders:read")

  req, err := http.NewRequest(http.MethodPost, "${issuer}/oauth2/token", strings.NewReader(form.Encode()))
  if err != nil {
    return nil, err
  }
  req.SetBasicAuth("your-client-id", "your-client-secret")
  req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

  client := &http.Client{Timeout: 10 * time.Second}
  resp, err := client.Do(req)
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()

  body, err := io.ReadAll(resp.Body)
  if err != nil {
    return nil, err
  }
  if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("m2m token request failed: status=%d body=%s", resp.StatusCode, string(body))
  }

  var token map[string]any
  err = json.Unmarshal(body, &token)
  return token, err
}`;
  const appPermissionsCode = `package main

import (
  "encoding/json"
  "fmt"
  "net/http"
  "net/url"
  "time"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

// 1. User-context query: inspect the signed-in user's permissions in this app.
func fetchCurrentUserPermissions(userAccessToken string) (map[string]any, error) {
  req, err := http.NewRequest(http.MethodGet, "${issuer}/api/app/permissions", nil)
  if err != nil {
    return nil, err
  }
  req.Header.Set("Authorization", "Bearer "+userAccessToken)

  resp, err := httpClient.Do(req)
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("app permissions query failed: status=%d", resp.StatusCode)
  }

  var result map[string]any
  err = json.NewDecoder(resp.Body).Decode(&result)
  return result, err
}

// 2. Server-side / M2M query (also used as fallback when Gateway returns
// X-MySSO-App-Permissions-Truncated: true).
// Basic auth or X-Client-Id + X-Client-Secret headers are also supported.
func fetchUserPermissionsAsApp(m2mAccessToken string, userID string) (map[string]any, error) {
  endpoint := "${issuer}/api/app/users/" + url.PathEscape(userID) + "/permissions"
  req, err := http.NewRequest(http.MethodGet, endpoint, nil)
  if err != nil {
    return nil, err
  }
  req.Header.Set("Authorization", "Bearer "+m2mAccessToken)

  resp, err := httpClient.Do(req)
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("app user permissions query failed: status=%d", resp.StatusCode)
  }

  var result map[string]any
  err = json.NewDecoder(resp.Body).Decode(&result)
  return result, err
}`;
  const introspectCode = `package main

import (
  "encoding/json"
  "fmt"
  "net/http"
  "net/url"
  "strings"
  "time"
)

func introspectToken(accessToken string) (map[string]any, error) {
  form := url.Values{}
  form.Set("token", accessToken)

  req, err := http.NewRequest(http.MethodPost, "${issuer}/api/gateway/introspect", strings.NewReader(form.Encode()))
  if err != nil {
    return nil, err
  }
  req.SetBasicAuth("your-client-id", "your-client-secret")
  req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

  client := &http.Client{Timeout: 10 * time.Second}
  resp, err := client.Do(req)
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    return nil, fmt.Errorf("introspection failed: status=%d", resp.StatusCode)
  }

  var result map[string]any
  err = json.NewDecoder(resp.Body).Decode(&result)
  return result, err
}`;
  const revokeCode = `package main

import (
  "fmt"
  "net/http"
  "net/url"
  "strings"
  "time"
)

func revokeToken(token string) error {
  form := url.Values{}
  form.Set("token", token)

  req, err := http.NewRequest(http.MethodPost, "${issuer}/oauth2/revoke", strings.NewReader(form.Encode()))
  if err != nil {
    return err
  }
  req.SetBasicAuth("your-client-id", "your-client-secret")
  req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

  client := &http.Client{Timeout: 10 * time.Second}
  resp, err := client.Do(req)
  if err != nil {
    return err
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
    return fmt.Errorf("revoke failed: status=%d", resp.StatusCode)
  }

  return nil
}`;
  const logoutCode = `package main

import (
  "fmt"
  "net/url"
)

func browserLogout(idTokenHint string) string {
  return fmt.Sprintf(
    "${issuer}/oauth2/logout?id_token_hint=%s&post_logout_redirect_uri=%s",
    url.QueryEscape(idTokenHint),
    url.QueryEscape("https://client.example.com/logout/callback"),
  )
}`;
  const notes = (
    ["backendOnly", "verifyIdToken", "useSub", "handleAccessDenied", "planForRevocation"] as const
  ).map((item) =>
    t(`docsExamples.notes.${item}`),
  );

  return {
    title: t("docsExamples.pages.go.title"),
    description: t("docsExamples.pages.go.desc"),
    authorizeCode,
    callbackErrorCode,
    tokenCode,
    verifyIdTokenCode,
    userInfoCode,
    refreshCode,
    m2mCode,
    appPermissionsCode,
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "go",
  };
}
