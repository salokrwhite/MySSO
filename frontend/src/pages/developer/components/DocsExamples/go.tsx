import { API_BASE } from "../../../../api/client";
import { useDeveloperTranslation } from "../../i18n";
import type { TFunction } from "i18next";
import { ExamplePage, type ExamplePageProps } from "./ExamplePage";

export function getGoExampleProps(t: TFunction): ExamplePageProps {
  const issuer = API_BASE.replace(/\/api$/, "");
  const authorizeCode = `package main

import (
  "fmt"
  "net/url"
)

func main() {
  params := url.Values{}
  params.Set("client_id", "your-client-id")
  params.Set("redirect_uri", "https://client.example.com/callback")
  params.Set("response_type", "code")
  params.Set("scope", "openid profile email")
  params.Set("state", "your-random-state")
  params.Set("nonce", "your-random-nonce")
  params.Set("code_challenge", "your-code-challenge")
  params.Set("code_challenge_method", "S256")

  fmt.Println("${issuer}/oauth2/authorize?" + params.Encode())
}`;
  const callbackErrorCode = `package main

import (
  "fmt"
  "net/http"
)

func handleCallback(w http.ResponseWriter, r *http.Request) {
  if errCode := r.URL.Query().Get("error"); errCode != "" {
    errDesc := r.URL.Query().Get("error_description")
    state := r.URL.Query().Get("state")
    fmt.Printf("oidc callback rejected: error=%s description=%s state=%s\\n", errCode, errDesc, state)

    // access_denied may mean the user canceled consent, lost group access,
    // or is banned from the current app.
    http.Error(w, "current account cannot complete authorization", http.StatusForbidden)
    return
  }

  code := r.URL.Query().Get("code")
  _ = code
}`;
  const tokenCode = `package main

import (
  "bytes"
  "encoding/json"
  "fmt"
  "io"
  "net/http"
  "net/url"
)

func exchangeCode(code string, verifier string) (map[string]any, error) {
  form := url.Values{}
  form.Set("grant_type", "authorization_code")
  form.Set("client_id", "your-client-id")
  form.Set("client_secret", "your-client-secret")
  form.Set("code", code)
  form.Set("redirect_uri", "https://client.example.com/callback")
  form.Set("code_verifier", verifier)

  resp, err := http.Post("${issuer}/oauth2/token", "application/x-www-form-urlencoded", bytes.NewBufferString(form.Encode()))
  if err != nil {
    return nil, err
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    body, _ := io.ReadAll(resp.Body)
    return nil, fmt.Errorf("token exchange failed: status=%d body=%s", resp.StatusCode, string(body))
  }

  body, err := io.ReadAll(resp.Body)
  if err != nil {
    return nil, err
  }

  var token map[string]any
  err = json.Unmarshal(body, &token)
  return token, err
}`;
  const verifyIdTokenCode = `package main

import (
  "context"
  "fmt"
  "github.com/coreos/go-oidc/v3/oidc"
)

func verifyIDToken(ctx context.Context, rawIDToken string, clientID string, expectedNonce string) error {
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
  if claims.Nonce != expectedNonce {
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
)

func fetchUserInfo(accessToken string) (map[string]any, error) {
  req, err := http.NewRequest(http.MethodGet, "${issuer}/oauth2/userinfo", nil)
  if err != nil {
    return nil, err
  }
  req.Header.Set("Authorization", "Bearer "+accessToken)

  resp, err := http.DefaultClient.Do(req)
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
  "bytes"
  "encoding/json"
  "fmt"
  "net/http"
  "net/url"
)

func refreshToken(refreshToken string) (map[string]any, error) {
  form := url.Values{}
  form.Set("grant_type", "refresh_token")
  form.Set("client_id", "your-client-id")
  form.Set("client_secret", "your-client-secret")
  form.Set("refresh_token", refreshToken)

  resp, err := http.Post("${issuer}/oauth2/token", "application/x-www-form-urlencoded", bytes.NewBufferString(form.Encode()))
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
  const introspectCode = `package main

import (
  "bytes"
  "encoding/json"
  "fmt"
  "net/http"
  "net/url"
)

func introspectToken(accessToken string) (map[string]any, error) {
  form := url.Values{}
  form.Set("token", accessToken)

  req, err := http.NewRequest(http.MethodPost, "${issuer}/oauth2/introspect", bytes.NewBufferString(form.Encode()))
  if err != nil {
    return nil, err
  }
  req.SetBasicAuth("your-client-id", "your-client-secret")
  req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

  resp, err := http.DefaultClient.Do(req)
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
  "bytes"
  "fmt"
  "net/http"
  "net/url"
)

func revokeToken(token string) error {
  form := url.Values{}
  form.Set("token", token)

  req, err := http.NewRequest(http.MethodPost, "${issuer}/oauth2/revoke", bytes.NewBufferString(form.Encode()))
  if err != nil {
    return err
  }
  req.SetBasicAuth("your-client-id", "your-client-secret")
  req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

  resp, err := http.DefaultClient.Do(req)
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
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "go",
  };
}

export function DeveloperDocsExamplesGo() {
  const { t } = useDeveloperTranslation();
  return <ExamplePage {...getGoExampleProps(t)} />;
}

