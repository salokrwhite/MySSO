package appauthz

import (
	"strings"
)

type SubjectOption struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

type AppSubjectsResult struct {
	OrgID       string          `json:"org_id,omitempty"`
	Users       []SubjectOption `json:"users"`
	Groups      []SubjectOption `json:"groups"`
	Departments []SubjectOption `json:"departments"`
}

// ListSubjectsForApp returns searchable users, groups, and departments scoped to the target app.
// This allows both Platform Admins (for any app) and Delegated App Managers (without org.members:read)
// to bind subjects and preview effective permissions cleanly.
func (s *Service) ListSubjectsForApp(orgID, appID, keyword string) (AppSubjectsResult, error) {
	app, err := s.verifyAppScope(orgID, appID)
	if err != nil {
		return AppSubjectsResult{}, err
	}
	appOrgID := strings.TrimSpace(app.OrgID)
	kw := strings.TrimSpace(keyword)
	out := AppSubjectsResult{
		OrgID:       appOrgID,
		Users:       []SubjectOption{},
		Groups:      []SubjectOption{},
		Departments: []SubjectOption{},
	}

	if appOrgID != "" {
		members, _, mErr := s.store.ListOrgMembers(appOrgID, 1, 50, kw, "active", "")
		if mErr == nil && len(members) > 0 {
			userIDs := make([]string, 0, len(members))
			for _, m := range members {
				userIDs = append(userIDs, m.UserID)
			}
			usersMap, _ := s.store.GetUsersByIDs(userIDs)
			for _, m := range members {
				u := usersMap[m.UserID]
				name := strings.TrimSpace(u.DisplayName)
				if name == "" {
					name = u.Email
				}
				if name == "" {
					name = m.UserID
				}
				out.Users = append(out.Users, SubjectOption{
					ID:    m.UserID,
					Name:  name,
					Email: u.Email,
				})
			}
		}
		if groups, gErr := s.store.ListOrgGroupsByOrg(appOrgID); gErr == nil {
			for _, g := range groups {
				out.Groups = append(out.Groups, SubjectOption{
					ID:   g.ID,
					Name: g.Name,
				})
			}
		}
		if depts, dErr := s.store.ListOrgDepartments(appOrgID); dErr == nil {
			for _, d := range depts {
				out.Departments = append(out.Departments, SubjectOption{
					ID:   d.ID,
					Name: d.Name,
				})
			}
		}
		return out, nil
	}

	// Platform app: search platform users
	users, _, uErr := s.store.ListUsersPaginated(1, 50, kw, "active", "", "")
	if uErr == nil {
		for _, u := range users {
			name := strings.TrimSpace(u.DisplayName)
			if name == "" {
				name = u.Email
			}
			out.Users = append(out.Users, SubjectOption{
				ID:    u.ID,
				Name:  name,
				Email: u.Email,
			})
		}
	}
	return out, nil
}
