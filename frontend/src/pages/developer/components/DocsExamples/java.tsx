import { getPreferredBackendOrigin } from "../../../../api/client";
import type { TFunction } from "i18next";
import type { ExamplePageProps } from "./ExamplePage";

export function getJavaExampleProps(t: TFunction): ExamplePageProps {
  const issuer = getPreferredBackendOrigin();
  const authorizeCode = `import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.util.Base64;

public class OIDCLoginExample {
    private static String randomBase64Url(SecureRandom random, int numBytes) {
        byte[] bytes = new byte[numBytes];
        random.nextBytes(bytes);
        return Base64.getUrlEncoder().withoutPadding().encodeToString(bytes);
    }

    public static void main(String[] args) throws Exception {
        SecureRandom random = new SecureRandom();
        String codeVerifier = randomBase64Url(random, 32);
        byte[] digest = MessageDigest.getInstance("SHA-256")
            .digest(codeVerifier.getBytes(StandardCharsets.US_ASCII));
        String codeChallenge = Base64.getUrlEncoder().withoutPadding().encodeToString(digest);
        String state = randomBase64Url(random, 32);
        String nonce = randomBase64Url(random, 32);

        // Persist state, nonce, and codeVerifier in server session (HttpOnly cookie / Redis)
        // before redirecting the browser.

        String url = "${issuer}/oauth2/authorize"
            + "?client_id=" + URLEncoder.encode("your-client-id", StandardCharsets.UTF_8)
            + "&redirect_uri=" + URLEncoder.encode("https://client.example.com/callback", StandardCharsets.UTF_8)
            + "&response_type=code"
            + "&scope=" + URLEncoder.encode("openid profile email", StandardCharsets.UTF_8)
            + "&state=" + URLEncoder.encode(state, StandardCharsets.UTF_8)
            + "&nonce=" + URLEncoder.encode(nonce, StandardCharsets.UTF_8)
            + "&code_challenge=" + URLEncoder.encode(codeChallenge, StandardCharsets.UTF_8)
            + "&code_challenge_method=S256";
        System.out.println(url);
    }
}`;
  const callbackErrorCode = `import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.Map;

public class OIDCCallbackErrorExample {
    public String handleCallback(Map<String, String> query, String expectedState) {
        String state = query.getOrDefault("state", "");
        if (expectedState == null || expectedState.isEmpty()
            || !MessageDigest.isEqual(
                state.getBytes(StandardCharsets.UTF_8),
                expectedState.getBytes(StandardCharsets.UTF_8))) {
            throw new SecurityException("invalid state");
        }

        if (query.containsKey("error")) {
            String error = query.get("error");
            String description = query.getOrDefault("error_description", "");
            System.out.printf("oidc callback rejected: error=%s description=%s state=%s%n", error, description, state);

            switch (error) {
                case "login_required":
                case "consent_required":
                case "interaction_required":
                    // Returned on silent prompt=none checks; restart interactive login without prompt=none.
                    throw new IllegalStateException("interactive login required: " + error);
                case "access_denied":
                    // User canceled consent, lost group/app access, or is banned from the current app.
                    throw new SecurityException("current account cannot complete authorization");
                default:
                    throw new RuntimeException("authorization failed: " + error);
            }
        }

        String code = query.getOrDefault("code", "");
        if (code.isEmpty()) {
            throw new IllegalArgumentException("missing authorization code");
        }
        return code;
    }
}`;
  const tokenCode = `import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;

public class OIDCExchangeExample {
    private static final HttpClient CLIENT = HttpClient.newBuilder()
        .connectTimeout(Duration.ofSeconds(5))
        .build();

    public static String exchangeCode(String code, String codeVerifier) throws Exception {
        String form = "grant_type=authorization_code"
            + "&client_id=" + URLEncoder.encode("your-client-id", StandardCharsets.UTF_8)
            + "&client_secret=" + URLEncoder.encode("your-client-secret", StandardCharsets.UTF_8)
            + "&code=" + URLEncoder.encode(code, StandardCharsets.UTF_8)
            + "&redirect_uri=" + URLEncoder.encode("https://client.example.com/callback", StandardCharsets.UTF_8)
            + "&code_verifier=" + URLEncoder.encode(codeVerifier, StandardCharsets.UTF_8);

        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/token"))
            .timeout(Duration.ofSeconds(10))
            .header("Content-Type", "application/x-www-form-urlencoded")
            .POST(HttpRequest.BodyPublishers.ofString(form))
            .build();

        HttpResponse<String> response = CLIENT.send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("token exchange failed: " + response.statusCode() + " " + response.body());
        }
        return response.body();
    }
}`;
  const verifyIdTokenCode = `import com.nimbusds.jose.JWSAlgorithm;
import com.nimbusds.jose.jwk.source.RemoteJWKSet;
import com.nimbusds.jose.proc.JWSAlgorithmFamilyJWSKeySelector;
import com.nimbusds.jose.proc.SecurityContext;
import com.nimbusds.jwt.JWTClaimsSet;
import com.nimbusds.jwt.proc.BadJWTException;
import com.nimbusds.jwt.proc.ConfigurableJWTProcessor;
import com.nimbusds.jwt.proc.DefaultJWTClaimsVerifier;
import com.nimbusds.jwt.proc.DefaultJWTProcessor;

import java.net.URI;
import java.util.Set;

public class OIDCVerifyIdTokenExample {
    public String verify(String rawIdToken, String expectedNonce) throws Exception {
        ConfigurableJWTProcessor<SecurityContext> processor = new DefaultJWTProcessor<>();
        processor.setJWSKeySelector(new JWSAlgorithmFamilyJWSKeySelector<>(
            JWSAlgorithm.Family.RSA,
            new RemoteJWKSet<>(URI.create("${issuer}/.well-known/jwks.json").toURL())
        ));

        String expectedAudience = "your-client-id";
        JWTClaimsSet exactMatchClaims = new JWTClaimsSet.Builder()
            .issuer("${issuer}")
            .build();
        Set<String> requiredClaims = Set.of("sub", "exp", "nonce");

        // DefaultJWTClaimsVerifier enforces exp/nbf, iss, aud, and required claims.
        processor.setJWTClaimsSetVerifier(
            new DefaultJWTClaimsVerifier<>(expectedAudience, exactMatchClaims, requiredClaims)
        );

        JWTClaimsSet claims = processor.process(rawIdToken, null);
        String nonce = claims.getStringClaim("nonce");
        if (expectedNonce == null || !expectedNonce.equals(nonce)) {
            throw new BadJWTException("nonce mismatch");
        }

        String sub = claims.getSubject();
        System.out.println("stable user id: " + sub);
        return sub;
    }
}`;
  const userInfoCode = `import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;

public class OIDCUserInfoExample {
    private static final HttpClient CLIENT = HttpClient.newBuilder()
        .connectTimeout(Duration.ofSeconds(5))
        .build();

    public static String fetchUserInfo(String accessToken) throws Exception {
        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/userinfo"))
            .timeout(Duration.ofSeconds(10))
            .header("Authorization", "Bearer " + accessToken)
            .GET()
            .build();

        HttpResponse<String> response = CLIENT.send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("userinfo request failed: " + response.statusCode() + " " + response.body());
        }
        return response.body();
    }
}`;
  const refreshCode = `import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;

public class OIDCRefreshExample {
    private static final HttpClient CLIENT = HttpClient.newBuilder()
        .connectTimeout(Duration.ofSeconds(5))
        .build();

    public static String refreshToken(String refreshToken) throws Exception {
        String form = "grant_type=refresh_token"
            + "&client_id=" + URLEncoder.encode("your-client-id", StandardCharsets.UTF_8)
            + "&client_secret=" + URLEncoder.encode("your-client-secret", StandardCharsets.UTF_8)
            + "&refresh_token=" + URLEncoder.encode(refreshToken, StandardCharsets.UTF_8);

        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/token"))
            .timeout(Duration.ofSeconds(10))
            .header("Content-Type", "application/x-www-form-urlencoded")
            .POST(HttpRequest.BodyPublishers.ofString(form))
            .build();

        HttpResponse<String> response = CLIENT.send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("refresh failed: " + response.statusCode() + " " + response.body());
        }
        return response.body();
    }
}`;
  const m2mCode = `import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.Base64;

public class OIDCM2MExample {
    private static final HttpClient CLIENT = HttpClient.newBuilder()
        .connectTimeout(Duration.ofSeconds(5))
        .build();

    // expires_in is 900 (15 minutes). Cache the M2M access_token in memory/Redis
    // and refresh it ~60 seconds before expiry instead of requesting a new token per call.
    public static String fetchM2MToken() throws Exception {
        String basic = Base64.getEncoder().encodeToString(
            "your-client-id:your-client-secret".getBytes(StandardCharsets.UTF_8)
        );
        String form = "grant_type=client_credentials"
            + "&audience=" + URLEncoder.encode("https://api.example.com/orders", StandardCharsets.UTF_8)
            + "&scope=" + URLEncoder.encode("orders:read", StandardCharsets.UTF_8);

        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/token"))
            .timeout(Duration.ofSeconds(10))
            .header("Authorization", "Basic " + basic)
            .header("Content-Type", "application/x-www-form-urlencoded")
            .POST(HttpRequest.BodyPublishers.ofString(form))
            .build();

        HttpResponse<String> response = CLIENT.send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("m2m token request failed: " + response.statusCode() + " " + response.body());
        }
        return response.body();
    }
}`;
  const appPermissionsCode = `import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;

public class AppPermissionsExample {
    private static final HttpClient CLIENT = HttpClient.newBuilder()
        .connectTimeout(Duration.ofSeconds(5))
        .build();

    // 1. User-context query: inspect the signed-in user's permissions in this app.
    public static String fetchCurrentUserPermissions(String userAccessToken) throws Exception {
        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/api/app/permissions"))
            .timeout(Duration.ofSeconds(10))
            .header("Authorization", "Bearer " + userAccessToken)
            .GET()
            .build();

        HttpResponse<String> response = CLIENT.send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("app permissions query failed: " + response.statusCode() + " " + response.body());
        }
        return response.body();
    }

    // 2. Server-side / M2M query (also used as fallback when Gateway returns
    // X-MySSO-App-Permissions-Truncated: true).
    // Basic auth or X-Client-Id + X-Client-Secret headers are also supported.
    public static String fetchUserPermissionsAsApp(String m2mAccessToken, String userId) throws Exception {
        String encodedUserId = URLEncoder.encode(userId, StandardCharsets.UTF_8).replace("+", "%20");
        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/api/app/users/" + encodedUserId + "/permissions"))
            .timeout(Duration.ofSeconds(10))
            .header("Authorization", "Bearer " + m2mAccessToken)
            .GET()
            .build();

        HttpResponse<String> response = CLIENT.send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("app user permissions query failed: " + response.statusCode() + " " + response.body());
        }
        return response.body();
    }
}`;
  const introspectCode = `import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.Base64;

public class OIDCIntrospectionExample {
    private static final HttpClient CLIENT = HttpClient.newBuilder()
        .connectTimeout(Duration.ofSeconds(5))
        .build();

    public static String introspectToken(String accessToken) throws Exception {
        String basic = Base64.getEncoder().encodeToString(
            "your-client-id:your-client-secret".getBytes(StandardCharsets.UTF_8)
        );
        String form = "token=" + URLEncoder.encode(accessToken, StandardCharsets.UTF_8);

        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/api/gateway/introspect"))
            .timeout(Duration.ofSeconds(10))
            .header("Authorization", "Basic " + basic)
            .header("Content-Type", "application/x-www-form-urlencoded")
            .POST(HttpRequest.BodyPublishers.ofString(form))
            .build();

        HttpResponse<String> response = CLIENT.send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("introspection failed: " + response.statusCode() + " " + response.body());
        }
        return response.body();
    }
}`;
  const revokeCode = `import java.net.URI;
import java.net.URLEncoder;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.Base64;

public class OIDCRevokeExample {
    private static final HttpClient CLIENT = HttpClient.newBuilder()
        .connectTimeout(Duration.ofSeconds(5))
        .build();

    public static void revokeToken(String token) throws Exception {
        String basic = Base64.getEncoder().encodeToString(
            "your-client-id:your-client-secret".getBytes(StandardCharsets.UTF_8)
        );
        String form = "token=" + URLEncoder.encode(token, StandardCharsets.UTF_8);

        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/revoke"))
            .timeout(Duration.ofSeconds(10))
            .header("Authorization", "Basic " + basic)
            .header("Content-Type", "application/x-www-form-urlencoded")
            .POST(HttpRequest.BodyPublishers.ofString(form))
            .build();

        HttpResponse<Void> response = CLIENT.send(request, HttpResponse.BodyHandlers.discarding());
        if (response.statusCode() != 200 && response.statusCode() != 204) {
            throw new RuntimeException("revoke failed: " + response.statusCode());
        }
    }
}`;
  const logoutCode = `String logoutUrl = "${issuer}/oauth2/logout"
    + "?id_token_hint=" + URLEncoder.encode(idToken, StandardCharsets.UTF_8)
    + "&post_logout_redirect_uri="
    + URLEncoder.encode("https://client.example.com/logout/callback", StandardCharsets.UTF_8);`;
  const notes = (
    ["backendOnly", "verifyIdToken", "useSub", "handleAccessDenied", "planForRevocation"] as const
  ).map((item) =>
    t(`docsExamples.notes.${item}`),
  );

  return {
    title: t("docsExamples.pages.java.title"),
    description: t("docsExamples.pages.java.desc"),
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
    language: "java",
  };
}
