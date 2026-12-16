package appauthz

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"mysso/backend/internal/domain"
)

type UpsertResourceInput struct {
	ID          string                 `json:"id"`
	ParentID    string                 `json:"parent_id"`
	Code        string                 `json:"code"`
	Name        string                 `json:"name"`
	Type        domain.AppResourceType `json:"type"`
	HTTPMethod  string                 `json:"http_method"`
	Path        string                 `json:"path"`
	SortOrder   int                    `json:"sort_order"`
	Enabled     bool                   `json:"enabled"`
	Description string                 `json:"description"`
	MetaJSON    string                 `json:"meta_json"`
}

func normalizeResourceType(raw domain.AppResourceType) (domain.AppResourceType, error) {
	v := domain.AppResourceType(strings.ToLower(strings.TrimSpace(string(raw))))
	switch v {
	case "", domain.AppResourceTypeMenu:
		return domain.AppResourceTypeMenu, nil
	case domain.AppResourceTypeButton:
		return domain.AppResourceTypeButton, nil
	case domain.AppResourceTypeAPI:
		return domain.AppResourceTypeAPI, nil
	default:
		return "", fmt.Errorf("unsupported resource type; must be menu, button, or api")
	}
}

func normalizeHTTPMethod(raw string) (string, error) {
	m := strings.ToUpper(strings.TrimSpace(raw))
	if m == "" {
		return "", nil
	}
	switch m {
	case "ANY", "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return m, nil
	default:
		return "", fmt.Errorf("unsupported http_method: %s", m)
	}
}

func (s *Service) ListResources(orgID, appID string) ([]domain.AppResource, []domain.AppResourceNode, error) {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return nil, nil, err
	}
	items, err := s.store.ListAppResources(app.ID)
	if err != nil {
		return nil, nil, err
	}
	return items, BuildResourceTree(items), nil
}

func (s *Service) UpsertResource(orgID, appID string, input UpsertResourceInput) (domain.AppResource, error) {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return domain.AppResource{}, err
	}
	code := strings.TrimSpace(input.Code)
	if !validCodePattern.MatchString(code) {
		return domain.AppResource{}, fmt.Errorf("resource code must be 1-128 chars of letters, digits, ., _, :, /, -")
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || len(name) > 128 {
		return domain.AppResource{}, fmt.Errorf("resource name is required (max 128 chars)")
	}
	resType, err := normalizeResourceType(input.Type)
	if err != nil {
		return domain.AppResource{}, err
	}
	httpMethod, err := normalizeHTTPMethod(input.HTTPMethod)
	if err != nil {
		return domain.AppResource{}, err
	}
	if resType != domain.AppResourceTypeAPI {
		httpMethod = ""
	}
	resPath := strings.TrimSpace(input.Path)
	if len(resPath) > 255 {
		return domain.AppResource{}, fmt.Errorf("resource path is too long")
	}
	if utf8.RuneCountInString(strings.TrimSpace(input.Description)) > 500 {
		return domain.AppResource{}, fmt.Errorf("resource description is too long (max 500 chars)")
	}
	metaJSON := strings.TrimSpace(input.MetaJSON)
	if metaJSON != "" && (len(metaJSON) > 4096 || !json.Valid([]byte(metaJSON))) {
		return domain.AppResource{}, fmt.Errorf("meta_json must be valid JSON (max 4096 bytes)")
	}
	parentID := strings.TrimSpace(input.ParentID)
	allResources, err := s.store.ListAppResources(app.ID)
	if err != nil {
		return domain.AppResource{}, err
	}
	byID := make(map[string]domain.AppResource, len(allResources))
	for _, r := range allResources {
		byID[r.ID] = r
	}
	if parentID != "" {
		if _, ok := byID[parentID]; !ok {
			return domain.AppResource{}, fmt.Errorf("parent resource not found in this application")
		}
	}

	now := time.Now().UTC()
	id := strings.TrimSpace(input.ID)
	if id != "" {
		existing, ok := byID[id]
		if !ok {
			return domain.AppResource{}, fmt.Errorf("resource not found in this application")
		}
		if parentID == id {
			return domain.AppResource{}, fmt.Errorf("resource cannot be its own parent")
		}
		// Cycle detection: walk ancestors of parentID to ensure id is not an ancestor.
		curr := parentID
		visited := map[string]struct{}{}
		for curr != "" {
			if curr == id {
				return domain.AppResource{}, fmt.Errorf("cannot move resource under its own descendant")
			}
			if _, seen := visited[curr]; seen {
				break
			}
			visited[curr] = struct{}{}
			if p, exists := byID[curr]; exists {
				curr = p.ParentID
			} else {
				break
			}
		}
		existing.ParentID = parentID
		existing.Code = code
		existing.Name = name
		existing.Type = resType
		existing.HTTPMethod = httpMethod
		existing.Path = resPath
		existing.SortOrder = input.SortOrder
		existing.Enabled = input.Enabled
		existing.Description = strings.TrimSpace(input.Description)
		existing.MetaJSON = strings.TrimSpace(input.MetaJSON)
		existing.UpdatedAt = now
		if err := s.store.UpdateAppResource(existing); err != nil {
			return domain.AppResource{}, err
		}
		s.publishAppInvalidation(app.ID)
		return existing, nil
	}

	created := domain.AppResource{
		ID:          "ares_" + uuid.NewString(),
		AppID:       app.ID,
		ParentID:    parentID,
		Code:        code,
		Name:        name,
		Type:        resType,
		HTTPMethod:  httpMethod,
		Path:        resPath,
		SortOrder:   input.SortOrder,
		Enabled:     input.Enabled,
		Description: strings.TrimSpace(input.Description),
		MetaJSON:    strings.TrimSpace(input.MetaJSON),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateAppResource(created); err != nil {
		return domain.AppResource{}, err
	}
	s.publishAppInvalidation(app.ID)
	return created, nil
}

func (s *Service) DeleteResource(orgID, appID, resourceID string) error {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return err
	}
	rid := strings.TrimSpace(resourceID)
	if rid == "" {
		return fmt.Errorf("resource id is required")
	}
	all, err := s.store.ListAppResources(app.ID)
	if err != nil {
		return err
	}
	for _, r := range all {
		if r.ParentID == rid {
			return fmt.Errorf("cannot delete resource while it still has child resources")
		}
	}
	if err := s.store.DeleteAppResource(app.ID, rid); err != nil {
		return err
	}
	s.publishAppInvalidation(app.ID)
	return nil
}

func BuildResourceTree(items []domain.AppResource) []domain.AppResourceNode {
	if len(items) == 0 {
		return []domain.AppResourceNode{}
	}
	childrenMap := make(map[string][]domain.AppResource, len(items))
	exists := make(map[string]struct{}, len(items))
	for _, r := range items {
		exists[r.ID] = struct{}{}
	}
	roots := make([]domain.AppResource, 0)
	for _, r := range items {
		if r.ParentID == "" {
			roots = append(roots, r)
		} else if _, ok := exists[r.ParentID]; !ok {
			// Orphaned child (e.g. parent disabled in filtered view): promote to root.
			roots = append(roots, r)
		} else {
			childrenMap[r.ParentID] = append(childrenMap[r.ParentID], r)
		}
	}

	var build func(list []domain.AppResource, depth int) []domain.AppResourceNode
	build = func(list []domain.AppResource, depth int) []domain.AppResourceNode {
		if depth > 20 || len(list) == 0 {
			return nil
		}
		out := make([]domain.AppResourceNode, 0, len(list))
		for _, item := range list {
			node := domain.AppResourceNode{
				AppResource: item,
			}
			if kids := childrenMap[item.ID]; len(kids) > 0 {
				node.Children = build(kids, depth+1)
			}
			out = append(out, node)
		}
		return out
	}
	res := build(roots, 0)
	if res == nil {
		return []domain.AppResourceNode{}
	}
	return res
}
