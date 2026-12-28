// Package conversation provides services for managing conversation-service
// resources over the platform API at /conversations/v1. Currently: conversation
// types — the per-org taxonomy the pre-summary classifier reads, deployable via
// `pro module deploy` (conversation-types/<key>.json); conversation tag
// definitions + tag sets — WHAT the tag evaluator asks of a conversation and
// WHERE/WHEN it asks it, deployable the same way
// (conversation-tag-definitions/<key>.json, conversation-tag-sets/<key>.json);
// conversation objective definitions — WHAT a conversation should achieve,
// deployable too (conversation-objective-definitions/<key>.json) — and the
// read-only conversation objectives they stand for; contact groups; and the contact ↔ record binding resolve data-service calls
// on record writes.
//
// Resource shapes come from go.proteos.ai/model/conversation; the wire-format
// request types from go.proteos.ai/model/conversation/api are reused directly.
// Only the list-options types (query-tagged for the SDK's query encoder) are
// defined locally.
//
// conversation-service returns BARE single objects (no {data} envelope); only
// list responses wrap. The methods below decode accordingly.
package conversation

// ListOptions are the pagination + sort fields of the conversation-service
// list endpoints. Pages are 0-indexed.
type ListOptions struct {
	Page      int    `query:"page"`
	PageSize  int    `query:"page_size"`
	SortBy    string `query:"sort_by,omitempty"`
	SortOrder string `query:"sort_direction,omitempty"`
}

type ListConversationTypesOptions struct {
	ListOptions
	Search     string `query:"search,omitempty"`
	ModuleSlug string `query:"module_slug,omitempty"`
}

// ListConversationTagDefinitionsOptions — ModuleSlug is what `pro module`
// remote-state discovery filters on; never remove it.
type ListConversationTagDefinitionsOptions struct {
	ListOptions
	Search     string `query:"search,omitempty"`
	ModuleSlug string `query:"module_slug,omitempty"`
}

// ListConversationTagSetsOptions — ModuleSlug is what `pro module` remote-state
// discovery filters on; never remove it.
type ListConversationTagSetsOptions struct {
	ListOptions
	Search     string `query:"search,omitempty"`
	ModuleSlug string `query:"module_slug,omitempty"`
}

// ListConversationObjectiveDefinitionsOptions — ModuleSlug is what `pro module`
// remote-state discovery filters on; never remove it.
type ListConversationObjectiveDefinitionsOptions struct {
	ListOptions
	Search     string `query:"search,omitempty"`
	ModuleSlug string `query:"module_slug,omitempty"`
	TypeKey    string `query:"type_key,omitempty"`
	PhaseKey   string `query:"phase_key,omitempty"`
	IsEnabled  *bool  `query:"is_enabled"`
}

// ListContactGroupsOptions — ModuleSlug is what makes `pro module` remote-state
// discovery possible; never remove it.
type ListContactGroupsOptions struct {
	ListOptions
	Search     string `query:"search,omitempty"`
	ModuleSlug string `query:"module_slug,omitempty"`
}

// ListMessageTemplatesOptions — ModuleSlug is what makes `pro module`
// remote-state discovery possible; never remove it. Archived templates are
// left out unless IsArchived is set.
type ListMessageTemplatesOptions struct {
	ListOptions
	Kind       string `query:"kind,omitempty"`
	Channel    string `query:"channel,omitempty"`
	Search     string `query:"search,omitempty"`
	ModuleSlug string `query:"module_slug,omitempty"`
	IsArchived bool   `query:"is_archived,omitempty"`
}

type ListMessagesOptions struct {
	ListOptions
	Direction string `query:"direction,omitempty"`
	Status    string `query:"status,omitempty"`
}

type ListChannelActionsOptions struct {
	ListOptions
	Channel      string `query:"channel,omitempty"`
	ConnectionId string `query:"connection_id,omitempty"`
	ActionType   string `query:"action_type,omitempty"`
	Direction    string `query:"direction,omitempty"`
	Status       string `query:"status,omitempty"`
	ContactId    string `query:"contact_id,omitempty"`
}

// ListConversationsOptions — UpdatedAfter is an RFC3339 instant. Include
// names extra projections to load, comma-separated.
type ListConversationsOptions struct {
	ListOptions
	Channel              string `query:"channel,omitempty"`
	Status               string `query:"status,omitempty"`
	ConnectionId         string `query:"connection_id,omitempty"`
	RoomId               string `query:"room_id,omitempty"`
	ParentConversationId string `query:"parent_conversation_id,omitempty"`
	TypeKey              string `query:"type_key,omitempty"`
	CalendarEventIcalUid string `query:"calendar_event_ical_uid,omitempty"`
	BriefId              string `query:"brief_id,omitempty"`
	UpdatedAfter         string `query:"updated_after,omitempty"`
	OutcomeKey           string `query:"outcome_key,omitempty"`
	ContactId            string `query:"contact_id,omitempty"`
	SenderAddressId      string `query:"sender_address_id,omitempty"`
	Include              string `query:"include,omitempty"`
	TagKey               string `query:"tag_key,omitempty"`
	TagValue             string `query:"tag_value,omitempty"`
	ConversationScope    string `query:"conversation_scope,omitempty"`
}

// ListConnectionsOptions — Permission ("read" or "write") keeps only the
// connections the caller holds that permission on.
type ListConnectionsOptions struct {
	ListOptions
	ConnectorKey string `query:"connector_key,omitempty"`
	Channel      string `query:"channel,omitempty"`
	Scope        string `query:"scope,omitempty"`
	OwnerId      string `query:"owner_id,omitempty"`
	Status       string `query:"status,omitempty"`
	Permission   string `query:"permission,omitempty"`
}

type SearchContactsOptions struct {
	ListOptions
	Q              string `query:"q,omitempty"`
	Status         string `query:"status,omitempty"`
	GroupKey       string `query:"group_key,omitempty"`
	PlatformUserId string `query:"platform_user_id,omitempty"`
}

type ResolveToneProfileOptions struct {
	OwnedById string `query:"owned_by_id"`
	Channel   string `query:"channel,omitempty"`
	ContactId string `query:"contact_id,omitempty"`
}
