package domain

import "time"

type AppResourceType string

const (
	AppResourceTypeMenu   AppResourceType = "menu"
	AppResourceTypeButton AppResourceType = "button"
	AppResourceTypeAPI    AppResourceType = "api"
)

type AppResource struct {
	ID          string          `json:"id"`
	AppID       string          `json:"app_id"`
	ParentID    string          `json:"parent_id"`
	Code        string          `json:"code"`
	Name        string          `json:"name"`
	Type        AppResourceType `json:"type"`
	HTTPMethod  string          `json:"http_method,omitempty"`
	Path        string          `json:"path,omitempty"`
	SortOrder   int             `json:"sort_order"`
	Enabled     bool            `json:"enabled"`
	Description string          `json:"description,omitempty"`
	MetaJSON    string          `json:"meta_json,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type AppResourceNode struct {
	AppResource
	Children []AppResourceNode `json:"children,omitempty"`
}

type AppRole struct {
	ID          string    `json:"id"`
	AppID       string    `json:"app_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Enabled     bool      `json:"enabled"`
	ResourceIDs []string  `json:"resource_ids,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AppRoleSubjectType string

const (
	AppRoleSubjectUser       AppRoleSubjectType = "user"
	AppRoleSubjectGroup      AppRoleSubjectType = "group"
	AppRoleSubjectDepartment AppRoleSubjectType = "department"
)

type AppRoleBinding struct {
	ID                    string             `json:"id"`
	AppID                 string             `json:"app_id"`
	RoleID                string             `json:"role_id"`
	RoleCode              string             `json:"role_code,omitempty"`
	RoleName              string             `json:"role_name,omitempty"`
	SubjectType           AppRoleSubjectType `json:"subject_type"`
	SubjectID             string             `json:"subject_id"`
	SubjectName           string             `json:"subject_name,omitempty"`
	SubjectEmail          string             `json:"subject_email,omitempty"`
	IncludeSubDepartments bool               `json:"include_sub_departments"`
	CreatedBy             string             `json:"created_by,omitempty"`
	CreatedAt             time.Time          `json:"created_at"`
}

type AppRoleSummary struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type UserAppPermissionsResult struct {
	AppID        string            `json:"app_id"`
	ClientID     string            `json:"client_id"`
	UserID       string            `json:"user_id"`
	Roles        []AppRoleSummary  `json:"roles"`
	Permissions  []string          `json:"permissions"`
	ResourceTree []AppResourceNode `json:"resource_tree"`
}
