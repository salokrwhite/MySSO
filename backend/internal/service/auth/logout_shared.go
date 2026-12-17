package auth

import (
	"strings"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/service/common/deps"
)

func resolveFirstPartyClientID(dependencies *deps.Deps) string {
	return dependencies.ResolveFirstPartyClientID()
}

// InvalidateSessionAuthStateForClients deletes the browser session cookie record and revokes
// refresh tokens ONLY for the first-party portal client and any explicitly specified clientIDs
// (preserving offline refresh tokens issued to independent third-party OAuth clients).
func InvalidateSessionAuthStateForClients(dependencies *deps.Deps, sessionToken string, clientIDs ...string) (domain.Session, bool, error) {
	sessionToken = strings.TrimSpace(sessionToken)
	if sessionToken == "" {
		return domain.Session{}, false, nil
	}

	session, err := dependencies.Store.GetSession(sessionToken)
	if err == nil {
		if userID := strings.TrimSpace(session.UserID); userID != "" {
			targets := map[string]struct{}{}
			if fpID := resolveFirstPartyClientID(dependencies); fpID != "" {
				targets[fpID] = struct{}{}
			}
			for _, id := range clientIDs {
				if trimmed := strings.TrimSpace(id); trimmed != "" {
					targets[trimmed] = struct{}{}
				}
			}
			for cid := range targets {
				_ = dependencies.Store.RevokeRefreshTokensByUserClient(userID, cid)
			}
			runtimekv.Default().PublishUserEvent(userID, "session_logout", nil)
		}
	}

	if err := dependencies.Store.DeleteSession(sessionToken); err != nil {
		return domain.Session{}, false, nil
	}
	runtimekv.Default().PublishInvalidation("session_token", sessionToken)
	if uid := strings.TrimSpace(session.UserID); uid != "" {
		runtimekv.Default().PublishInvalidation("gateway_user", uid)
	}

	return session, strings.TrimSpace(session.UserID) != "", nil
}

func InvalidateSessionAuthState(dependencies *deps.Deps, sessionToken string) (domain.Session, bool, error) {
	return InvalidateSessionAuthStateForClients(dependencies, sessionToken)
}
