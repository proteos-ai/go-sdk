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
