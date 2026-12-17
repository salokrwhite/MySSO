package admin

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"mysso/backend/internal/domain"
	"mysso/backend/internal/infra/runtimekv"
	"mysso/backend/internal/store"
)

type UpsertAPIResourceInput struct {
	ID          string
	OrgID       string
	Identifier  string
	Name        string
	Description string
	Scopes      []string
	Enabled     bool
}

func (s *AdminService) ListAPIResourcesByOrg(orgID string) ([]domain.APIResource, error) {
	return s.deps.Store.ListAPIResourcesByOrg(strings.TrimSpace(orgID))
}

// ListAvailableAPIResourcesForOrg returns enabled platform API resources + enabled org API resources.
func (s *AdminService) ListAvailableAPIResourcesForOrg(orgID string) ([]domain.APIResource, error) {
	platformItems, err := s.deps.Store.ListAPIResourcesByOrg("")
	if err != nil {
		return nil, err
	}
	out := make([]domain.APIResource, 0, len(platformItems))
	for _, item := range platformItems {
		if item.Enabled {
			out = append(out, item)
		}
	}
	oid := strings.TrimSpace(orgID)
	if oid != "" {
		orgItems, oErr := s.deps.Store.ListAPIResourcesByOrg(oid)
		if oErr != nil {
			return nil, oErr
		}
		for _, item := range orgItems {
			if item.Enabled {
				out = append(out, item)
			}
		}
	}
	return out, nil
}

func (s *AdminService) UpsertAPIResource(actorID string, actorRole domain.Role, input UpsertAPIResourceInput) (domain.APIResource, error) {
	orgID := strings.TrimSpace(input.OrgID)
	identifier := strings.TrimSpace(input.Identifier)
	name := strings.TrimSpace(input.Name)
	if identifier == "" || name == "" {
		return domain.APIResource{}, fmt.Errorf("identifier and name are required")
	}
	if len(identifier) > 255 {
		return domain.APIResource{}, fmt.Errorf("identifier is too long")
	}
	if strings.ContainsAny(identifier, " \t\r\n") {
		return domain.APIResource{}, fmt.Errorf("identifier cannot contain whitespace")
	}
	if strings.Contains(identifier, "://") {
		parsed, err := url.Parse(identifier)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return domain.APIResource{}, fmt.Errorf("identifier URL must be a valid http or https URI")
		}
	}
	now := time.Now().UTC()
	id := strings.TrimSpace(input.ID)
	createdAt := now
	if id != "" {
		existing, err := s.deps.Store.GetAPIResource(id)
		if err == nil {
			if existing.OrgID != orgID {
				return domain.APIResource{}, fmt.Errorf("api resource does not belong to target scope")
			}
			createdAt = existing.CreatedAt
		} else if !errors.Is(err, store.ErrNotFound) {
			return domain.APIResource{}, err
		}
	} else {
		id = "apires_" + uuid.NewString()
	}
	if existingByIdent, err := s.deps.Store.FindAPIResourceByIdentifier(identifier); err == nil && existingByIdent.ID != id {
		return domain.APIResource{}, fmt.Errorf("api resource identifier already exists")
	}
	scopes := make([]string, 0, len(input.Scopes))
	seen := map[string]struct{}{}
	for _, sc := range input.Scopes {
		trimmed := strings.TrimSpace(sc)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; !ok {
			seen[trimmed] = struct{}{}
			scopes = append(scopes, trimmed)
		}
	}
	res := domain.APIResource{
		ID:          id,
		OrgID:       orgID,
		Identifier:  identifier,
		Name:        name,
		Description: strings.TrimSpace(input.Description),
		Scopes:      scopes,
		Enabled:     input.Enabled,
		CreatedAt:   createdAt,
		UpdatedAt:   now,
	}
	if err := s.deps.Store.UpsertAPIResource(res); err != nil {
		return domain.APIResource{}, err
	}
	runtimekv.Default().PublishInvalidation("gateway_all", "")
	s.audit.Record(actorID, actorRole, "api_resource.upsert", res.ID, map[string]any{
		"org_id":     orgID,
		"identifier": res.Identifier,
		"enabled":    res.Enabled,
	})
	return res, nil
}

func (s *AdminService) DeleteAPIResource(actorID string, actorRole domain.Role, orgID, id string) error {
	if err := s.deps.Store.DeleteAPIResourceByOrg(strings.TrimSpace(orgID), strings.TrimSpace(id)); err != nil {
		return err
	}
	runtimekv.Default().PublishInvalidation("gateway_all", "")
	s.audit.Record(actorID, actorRole, "api_resource.delete", strings.TrimSpace(id), map[string]any{
		"org_id": strings.TrimSpace(orgID),
	})
	return nil
}
