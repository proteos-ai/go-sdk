// Package auth provides services for users, roles, organizations, and
// the permissions/role-assignment surface of the Proteos auth API.
package account

import (
	"time"

	"go.proteos.ai/model/common"
)

// AuditFields are the createdAt/updatedAt/createdBy/updatedBy columns
// embedded in every auth resource. createdBy/updatedBy hold the common.UserRef
// ({type, id}) of the user who made the change (the "platform" sentinel id for
// system writes).
type AuditFields struct {
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	CreatedBy common.UserRef `json:"created_by"`
	UpdatedBy common.UserRef `json:"updated_by"`
}

// ListOptions are pagination + sort fields shared across every list endpoint.
// Page and PageSize are always sent (page is 0-indexed; the server treats a
// missing value differently than 0, so we send it explicitly).
type ListOptions struct {
	Page      int    `query:"page"`
	PageSize  int    `query:"page_size"`
	SortBy    string `query:"sort_by,omitempty"`
	SortOrder string `query:"sort_direction,omitempty"`
}

// Permission is the access level granted to a role for an entity.
type Permission string

const (
	PermissionRead   Permission = "read"
	PermissionWrite  Permission = "write"
	PermissionDelete Permission = "delete"
)

// User is a person with access to the platform.
type User struct {
	AuditFields
	ID           string `json:"id"`
	Email        string `json:"email"`
	GivenName    string `json:"given_name"`
	FamilyName   string `json:"family_name"`
	ExternalID   string `json:"external_id"`
	DefaultOrgID string `json:"default_org_id"`
	Locale       string `json:"locale"`
}

// CreateUserRequest is the body for POST /accounts/v1/users.
type CreateUserRequest struct {
	GivenName    string `json:"given_name"`
	FamilyName   string `json:"family_name"`
	Email        string `json:"email"`
	DefaultOrgID string `json:"default_org_id,omitempty"`
}

// UpdateUserRequest is the body for PATCH /accounts/v1/users/{id}.
// Pointer fields distinguish "absent" from "empty"; nil pointers are omitted.
type UpdateUserRequest struct {
	GivenName    *string `json:"given_name,omitempty"`
	FamilyName   *string `json:"family_name,omitempty"`
	DefaultOrgID *string `json:"default_org_id,omitempty"`
	Locale       *string `json:"locale,omitempty"`
}

// ListUsersOptions filters and paginates GET /accounts/v1/users.
type ListUsersOptions struct {
	ListOptions
	ID           string `query:"id,omitempty"`
	GivenName    string `query:"given_name,omitempty"`
	FamilyName   string `query:"family_name,omitempty"`
	Email        string `query:"email,omitempty"`
	DefaultOrgID string `query:"default_org_id,omitempty"`
}

// ApiKey is a user-scoped pak_ token. Only display hints (prefix/suffix) are
// readable after creation — the full token appears once in CreatedApiKey.
type ApiKey struct {
	AuditFields
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	OrgID       string     `json:"org_id"`
	Name        string     `json:"name"`
	TokenPrefix string     `json:"token_prefix"`
	TokenSuffix string     `json:"token_suffix"`
	ExpiresAt   *time.Time `json:"expires_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
}

// CreatedApiKey is the create response: the key plus the full token, returned
// exactly once. Store it immediately — it is not retrievable afterwards.
type CreatedApiKey struct {
	ApiKey
	Token string `json:"token"`
}

// CreateApiKeyRequest is the body for POST /accounts/v1/users/{id}/api-keys.
// A nil ExpiresAt creates a key that never expires; an empty OrgID binds the
// key to the user's default org.
type CreateApiKeyRequest struct {
	Name      string     `json:"name"`
	OrgID     string     `json:"org_id,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// Role is a named bundle of permissions in an organization.
type Role struct {
	AuditFields
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	OrgID       string `json:"org_id"`
	Description string `json:"description"`
}

type CreateRoleRequest struct {
	OrgID       string `json:"org_id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type UpdateRoleRequest struct {
	OrgID       *string `json:"org_id,omitempty"`
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type ListRolesOptions struct {
	ListOptions
	OrgID       string `query:"org_id,omitempty"`
	Slug        string `query:"slug,omitempty"`
	Name        string `query:"name,omitempty"`
	Description string `query:"description,omitempty"`
}

// Team is a node in the org's structure, and a principal that can hold access
// anywhere a user can.
//
// Hierarchy rolls UP: a member of a child team counts as a member of every
// ancestor for grants made to that ancestor. The slug is immutable — grants
// reference `team:<orgId>/<slug>`.
type Team struct {
	AuditFields
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	OrgID       string `json:"org_id"`
	Description string `json:"description"`
	// ParentTeamSlug is this team's parent within the same org; empty for a root.
	ParentTeamSlug string `json:"parent_team_slug"`
}

// TeamMember is one user's DIRECT membership of one team. Membership of ancestor
// teams is derived rather than stored.
type TeamMember struct {
	AuditFields
	ID       string `json:"id"`
	OrgID    string `json:"org_id"`
	TeamSlug string `json:"team_slug"`
	UserID   string `json:"user_id"`
}

// EffectiveTeamMembers is everyone who counts as a member of a team: its own
// members plus those of every team nested below it.
type EffectiveTeamMembers struct {
	// TeamSlugs is the team itself, first, then every team nested below it.
	TeamSlugs []string `json:"team_slugs"`
	// UserIDs are the distinct direct members of any team in TeamSlugs.
	UserIDs []string `json:"user_ids"`
}

type CreateTeamRequest struct {
	OrgID       string `json:"org_id,omitempty"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// ParentTeamSlug nests the team under an existing one; empty makes it a root.
	ParentTeamSlug string `json:"parent_team_slug,omitempty"`
}

// UpdateTeamRequest omits Slug deliberately: it is half the primary key and every
// grant references it, so a rename would orphan them. A pointer to an empty
// string promotes the team to a root.
type UpdateTeamRequest struct {
	Name           *string `json:"name,omitempty"`
	Description    *string `json:"description,omitempty"`
	ParentTeamSlug *string `json:"parent_team_slug,omitempty"`
}

type ListTeamsOptions struct {
	ListOptions
	OrgID          string `query:"org_id,omitempty"`
	Slug           string `query:"slug,omitempty"`
	Name           string `query:"name,omitempty"`
	Description    string `query:"description,omitempty"`
	ParentTeamSlug string `query:"parent_team_slug,omitempty"`
}

type AddTeamMemberRequest struct {
	UserID string `json:"user_id"`
}

type ListTeamMembersOptions struct {
	ListOptions
	OrgID    string `query:"org_id,omitempty"`
	TeamSlug string `query:"team_slug,omitempty"`
	UserID   string `query:"user_id,omitempty"`
}

// OrganizationKind says what an organization is for. A production org is a
// customer's org; a staging org and a sandbox org belong to one production
// org, their parent, and are places to deploy to before production.
type OrganizationKind string

const (
	OrganizationKindProduction OrganizationKind = "production"
	OrganizationKindStaging    OrganizationKind = "staging"
	OrganizationKindSandbox    OrganizationKind = "sandbox"
)

// Organization is a tenant in the platform.
type Organization struct {
	AuditFields
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Kind        OrganizationKind `json:"kind"`
	// ParentOrgID is the production org a staging or sandbox org belongs to;
	// empty for a production org.
	ParentOrgID string `json:"parent_org_id,omitempty"`
}

type CreateOrganizationRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Kind defaults to production, which takes a platform admin. An org
	// admin creates a staging or sandbox org under their own org.
	Kind OrganizationKind `json:"kind,omitempty"`
	// ParentOrgID is required for a staging or sandbox org.
	ParentOrgID string `json:"parent_org_id,omitempty"`
}

type UpdateOrganizationRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type ListOrganizationsOptions struct {
	ListOptions
	ID          string `query:"id,omitempty"`
	Name        string `query:"name,omitempty"`
	Description string `query:"description,omitempty"`
	Kind        string `query:"kind,omitempty"`
	ParentOrgID string `query:"parent_org_id,omitempty"`
}

// OrganizationTeardownStage is how far the deletion of an organization is.
type OrganizationTeardownStage string

const (
	// Closing: the org is being closed to its members and API keys.
	OrganizationTeardownStageClosing OrganizationTeardownStage = "closing"
	// Waiting: the org is closed and its data is untouched. A production org
	// waits this way before its data goes, and can be reopened until then.
	OrganizationTeardownStageWaiting OrganizationTeardownStage = "waiting"
	// Reopening: the org's members are being given their access back.
	OrganizationTeardownStageReopening OrganizationTeardownStage = "reopening"
	// Reopened: the org is in use again, and nothing was deleted.
	OrganizationTeardownStageReopened OrganizationTeardownStage = "reopened"
	// Purging: the services are deleting the org's data.
	OrganizationTeardownStagePurging OrganizationTeardownStage = "purging"
	// Removing: the org's memberships and the org itself are being deleted.
	OrganizationTeardownStageRemoving OrganizationTeardownStage = "removing"
	// Done: the org is gone.
	OrganizationTeardownStageDone OrganizationTeardownStage = "done"
)

// OrganizationTeardownServiceState is where one service's deletion of the
// org's data stands.
type OrganizationTeardownServiceState string

const (
	OrganizationTeardownServicePending OrganizationTeardownServiceState = "pending"
	OrganizationTeardownServicePurging OrganizationTeardownServiceState = "purging"
	OrganizationTeardownServiceDone    OrganizationTeardownServiceState = "done"
)

// OrganizationTeardownService is one service the teardown asks to delete the
// org's data. LastError is the failure of its latest call, "" after a call
// that worked; the teardown keeps calling a failing service.
type OrganizationTeardownService struct {
	Name      string                           `json:"name"`
	State     OrganizationTeardownServiceState `json:"state"`
	LastError string                           `json:"last_error,omitempty"`
}

// OrganizationTeardown is the state of one organization's deletion. The org
// is closed first: nobody can act in it and it is in no listing. Its data is
// deleted after that, in the background.
type OrganizationTeardown struct {
	OrgID string                    `json:"org_id"`
	Stage OrganizationTeardownStage `json:"stage"`
	// LastError is the failure of the current stage's latest attempt outside
	// the services, "" when it has none.
	LastError string                        `json:"last_error,omitempty"`
	Services  []OrganizationTeardownService `json:"services"`
	StartedAt time.Time                     `json:"started_at"`
	ClosedAt  *time.Time                    `json:"closed_at,omitempty"`
	// PurgeAt is when the wait of a closed org is over and its data goes, or
	// went. Unset for a deletion that does not wait.
	PurgeAt *time.Time `json:"purge_at,omitempty"`
	// SecondPurgeAt is when the services are asked to delete the org's data
	// once more, for what reached them after the teardown. Unset when none
	// is planned.
	SecondPurgeAt *time.Time `json:"second_purge_at,omitempty"`
}

// DeleteOrganizationOptions is what a delete may ask for. SkipWait deletes a
// production org's data at once instead of after its wait, and ends the wait
// of one that is already waiting; platform admins only.
type DeleteOrganizationOptions struct {
	SkipWait bool `query:"skip_wait,omitempty"`
}

// RoleEntityPermission is a permission granted to a role for a specific entity.
type RoleEntityPermission struct {
	AuditFields
	ID         string     `json:"id"`
	RoleSlug   string     `json:"role_slug"`
	EntitySlug string     `json:"entity_slug"`
	Permission Permission `json:"permission"`
}

// AssignPermissionRequest is the body for assigning a permission to a role.
type AssignPermissionRequest struct {
	EntitySlug string     `json:"entity_slug"`
	Permission Permission `json:"permission"`
}

// ListRolePermissionsOptions filters role permissions.
type ListRolePermissionsOptions struct {
	ListOptions
	ID         string     `query:"id,omitempty"`
	EntitySlug string     `query:"entity_slug,omitempty"`
	Permission Permission `query:"permission,omitempty"`
}

// UserRoleAssignment links a user to a role.
type UserRoleAssignment struct {
	AuditFields
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	RoleSlug string `json:"role_slug"`
	OrgID    string `json:"org_id"`
}

// AssignRoleRequest is the body for POST /accounts/v1/users/{id}/roles.
type AssignRoleRequest struct {
	RoleSlug string `json:"role_slug"`
	// OrgID optionally targets the org the assignment lands in. Honored only for
	// platform admins (and the system); a regular caller's value is ignored and
	// pinned to their token org. Empty = use the token org.
	OrgID string `json:"org_id,omitempty"`
}

// ListUserRoleAssignmentsOptions filters user role assignments.
type ListUserRoleAssignmentsOptions struct {
	ListOptions
	ID       string `query:"id,omitempty"`
	RoleSlug string `query:"role_slug,omitempty"`
}

// Profile is the org's user-type: ONE per user per org (unlike roles). It owns
// the defaults keyed by subject alone — the app opened after login and the
// app-switcher allowlist — and is the key metadata app configurations bind
// per-app defaults (home, menu, agents, record pages) to.
type Profile struct {
	AuditFields
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	OrgID       string `json:"org_id"`
	Description string `json:"description"`
	// ModuleSlug attributes the profile to the module that shipped it.
	ModuleSlug string `json:"module_slug"`
	// DefaultAppSlug is the app opened after login (clients fail open to the
	// first visible app when it names none).
	DefaultAppSlug string `json:"default_app_slug"`
	// AppSlugs is the app-switcher allowlist; empty = every app.
	AppSlugs []string `json:"app_slugs"`
	// PlatformFeatures is the platform-feature allowlist (areas and
	// Configuration parts the profile shows); empty = every feature.
	PlatformFeatures []string `json:"platform_features"`
}

type CreateProfileRequest struct {
	Slug             string   `json:"slug"`
	Name             string   `json:"name"`
	Description      string   `json:"description,omitempty"`
	ModuleSlug       string   `json:"module_slug,omitempty"`
	DefaultAppSlug   string   `json:"default_app_slug,omitempty"`
	AppSlugs         []string `json:"app_slugs,omitempty"`
	PlatformFeatures []string `json:"platform_features,omitempty"`
}

type UpdateProfileRequest struct {
	Name             *string   `json:"name,omitempty"`
	Description      *string   `json:"description,omitempty"`
	ModuleSlug       *string   `json:"module_slug,omitempty"`
	DefaultAppSlug   *string   `json:"default_app_slug,omitempty"`
	AppSlugs         *[]string `json:"app_slugs,omitempty"`
	PlatformFeatures *[]string `json:"platform_features,omitempty"`
}

type ListProfilesOptions struct {
	ListOptions
	Slug           string `query:"slug,omitempty"`
	Name           string `query:"name,omitempty"`
	ModuleSlug     string `query:"module_slug,omitempty"`
	DefaultAppSlug string `query:"default_app_slug,omitempty"`
}

// UserProfileAssignment binds a user to their one profile in an org.
type UserProfileAssignment struct {
	AuditFields
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	ProfileSlug string `json:"profile_slug"`
	OrgID       string `json:"org_id"`
}

// SetProfileRequest is the body for PUT /accounts/v1/users/{id}/profile — it
// replaces the user's profile in the token org.
type SetProfileRequest struct {
	ProfileSlug string `json:"profile_slug"`
}

// ListUserProfileAssignmentsOptions filters the org-wide profile-assignment
// listing (GET /accounts/v1/user-profile-assignments).
type ListUserProfileAssignmentsOptions struct {
	ListOptions
	ID          string `query:"id,omitempty"`
	UserID      string `query:"user_id,omitempty"`
	ProfileSlug string `query:"profile_slug,omitempty"`
}
