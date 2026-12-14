import { API_BASE } from "../../../../api/client";
import { useDeveloperTranslation } from "../../i18n";
import type { TFunction } from "i18next";
import { ExamplePage, type ExamplePageProps } from "./ExamplePage";

export function getJavaExampleProps(t: TFunction): ExamplePageProps {
  const issuer = API_BASE.replace(/\/api$/, "");
  const authorizeCode = `import java.net.URLEncoder;
import java.nio.charset.StandardCharsets;

public class OIDCLoginExample {
    public static void main(String[] args) {
        String url = "${issuer}/oauth2/authorize"
            + "?client_id=" + URLEncoder.encode("your-client-id", StandardCharsets.UTF_8)
            + "&redirect_uri=" + URLEncoder.encode("https://client.example.com/callback", StandardCharsets.UTF_8)
            + "&response_type=code"
            + "&scope=" + URLEncoder.encode("openid profile email", StandardCharsets.UTF_8)
            + "&state=" + URLEncoder.encode("your-random-state", StandardCharsets.UTF_8)
            + "&nonce=" + URLEncoder.encode("your-random-nonce", StandardCharsets.UTF_8)
            + "&code_challenge=" + URLEncoder.encode("your-code-challenge", StandardCharsets.UTF_8)
            + "&code_challenge_method=S256";
        System.out.println(url);
    }
}`;
  const callbackErrorCode = `import java.util.Map;

public class OIDCCallbackErrorExample {
    public void handleCallback(Map<String, String> query) {
        if (query.containsKey("error")) {
            String error = query.get("error");
            String description = query.getOrDefault("error_description", "");
            String state = query.getOrDefault("state", "");

            System.out.printf("oidc callback rejected: error=%s description=%s state=%s%n", error, description, state);
            throw new RuntimeException("current account cannot complete authorization");
        }
    }
}`;
  const tokenCode = `import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;

public class OIDCExchangeExample {
    public static void main(String[] args) throws Exception {
        String form = "grant_type=authorization_code"
            + "&client_id=your-client-id"
            + "&client_secret=your-client-secret"
            + "&code=authorization-code"
            + "&redirect_uri=https%3A%2F%2Fclient.example.com%2Fcallback"
            + "&code_verifier=your-code-verifier";

        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/token"))
            .header("Content-Type", "application/x-www-form-urlencoded")
            .POST(HttpRequest.BodyPublishers.ofString(form))
            .build();

        HttpResponse<String> response = HttpClient.newHttpClient()
            .send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("token exchange failed: " + response.statusCode() + " " + response.body());
        }
        System.out.println(response.body());
    }
}`;
  const verifyIdTokenCode = `import com.nimbusds.jose.JWSAlgorithm;
import com.nimbusds.jose.jwk.source.RemoteJWKSet;
import com.nimbusds.jose.proc.JWSAlgorithmFamilyJWSKeySelector;
import com.nimbusds.jose.proc.SecurityContext;
import com.nimbusds.jwt.proc.BadJWTException;
import com.nimbusds.jwt.proc.ConfigurableJWTProcessor;
import com.nimbusds.jwt.proc.DefaultJWTProcessor;

import java.net.URL;

public class OIDCVerifyIdTokenExample {
    public void verify(String rawIdToken, String expectedNonce) throws Exception {
        ConfigurableJWTProcessor<SecurityContext> processor = new DefaultJWTProcessor<>();
        processor.setJWSKeySelector(new JWSAlgorithmFamilyJWSKeySelector<>(
            JWSAlgorithm.Family.RSA,
            new RemoteJWKSet<>(new URL("${issuer}/.well-known/jwks.json"))
        ));
        processor.setJWTClaimsSetVerifier((claims, context) -> {
            if (!"${issuer}".equals(claims.getIssuer())) {
                throw new BadJWTException("invalid issuer");
            }
            if (claims.getAudience() == null || !claims.getAudience().contains("your-client-id")) {
                throw new BadJWTException("invalid audience");
            }
        });

        var claims = processor.process(rawIdToken, null);
        String nonce = (String) claims.getClaim("nonce");
        String sub = claims.getSubject();

        if (!expectedNonce.equals(nonce)) {
            throw new RuntimeException("nonce mismatch");
        }

        System.out.println("stable user id: " + sub);
    }
}`;
  const userInfoCode = `import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;

public class OIDCUserInfoExample {
    public static void main(String[] args) throws Exception {
        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/userinfo"))
            .header("Authorization", "Bearer " + accessToken)
            .GET()
            .build();

        HttpResponse<String> response = HttpClient.newHttpClient()
            .send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("userinfo request failed: " + response.statusCode() + " " + response.body());
        }
        System.out.println(response.body());
    }
}`;
  const refreshCode = `import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;

public class OIDCRefreshExample {
    public static void main(String[] args) throws Exception {
        String form = "grant_type=refresh_token"
            + "&client_id=your-client-id"
            + "&client_secret=your-client-secret"
            + "&refresh_token=your-refresh-token";

        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/token"))
            .header("Content-Type", "application/x-www-form-urlencoded")
            .POST(HttpRequest.BodyPublishers.ofString(form))
            .build();

        HttpResponse<String> response = HttpClient.newHttpClient()
            .send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("refresh failed: " + response.statusCode() + " " + response.body());
        }
        System.out.println(response.body());
    }
}`;
  const introspectCode = `import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.util.Base64;

public class OIDCIntrospectionExample {
    public static void main(String[] args) throws Exception {
        String basic = Base64.getEncoder().encodeToString("your-client-id:your-client-secret".getBytes());
        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/introspect"))
            .header("Authorization", "Basic " + basic)
            .header("Content-Type", "application/x-www-form-urlencoded")
            .POST(HttpRequest.BodyPublishers.ofString("token=access-token"))
            .build();

        HttpResponse<String> response = HttpClient.newHttpClient()
            .send(request, HttpResponse.BodyHandlers.ofString());
        if (response.statusCode() != 200) {
            throw new RuntimeException("introspection failed: " + response.statusCode() + " " + response.body());
        }
        System.out.println(response.body());
    }
}`;
  const revokeCode = `import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.util.Base64;

public class OIDCRevokeExample {
    public static void main(String[] args) throws Exception {
        String basic = Base64.getEncoder().encodeToString("your-client-id:your-client-secret".getBytes());
        HttpRequest request = HttpRequest.newBuilder()
            .uri(URI.create("${issuer}/oauth2/revoke"))
            .header("Authorization", "Basic " + basic)
            .header("Content-Type", "application/x-www-form-urlencoded")
            .POST(HttpRequest.BodyPublishers.ofString("token=refresh-token"))
            .build();

        HttpResponse<Void> response = HttpClient.newHttpClient()
            .send(request, HttpResponse.BodyHandlers.discarding());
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
    introspectCode,
    revokeCode,
    logoutCode,
    notes,
    language: "java",
  };
}

export function DeveloperDocsExamplesJava() {
  const { t } = useDeveloperTranslation();
  return <ExamplePage {...getJavaExampleProps(t)} />;
}

