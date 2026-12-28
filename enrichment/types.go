package enrichment

import (
	"encoding/json"
	"time"

	"go.proteos.ai/model/common"
	metamodel "go.proteos.ai/model/meta"
)

// Outcome is how an attribute, or one provider call, ended.
type Outcome string

const (
	OutcomePending Outcome = "pending"
	OutcomeHit     Outcome = "hit"
	OutcomeMiss    Outcome = "miss"
	OutcomeError   Outcome = "error"
	OutcomeSkipped Outcome = "skipped"
)

// Confidence is the trust in a returned value.
type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

// Applied is what a run over records did with a value it found.
type Applied string

const (
	AppliedFilled             Applied = "filled"
	AppliedSuggested          Applied = "suggested"
	AppliedUnchanged          Applied = "unchanged"
	AppliedPreviouslyRejected Applied = "previously_rejected"
)

type RunKind string

const (
	RunKindSingle RunKind = "single"
	RunKindBatch  RunKind = "batch"
)

type RunStatus string

const (
	RunStatusRunning   RunStatus = "running"
	RunStatusCompleted RunStatus = "completed"
	RunStatusFailed    RunStatus = "failed"
	RunStatusCancelled RunStatus = "cancelled"
)

type ItemStatus string

const (
	ItemStatusPending   ItemStatus = "pending"
	ItemStatusRunning   ItemStatus = "running"
	ItemStatusWaiting   ItemStatus = "waiting"
	ItemStatusCompleted ItemStatus = "completed"
	ItemStatusFailed    ItemStatus = "failed"
	ItemStatusCancelled ItemStatus = "cancelled"
)

// The triggers and apply levels of a mapping block.
const (
	TriggerOnCreate   = "on_create"
	TriggerOnUpdate   = "on_update"
	TriggerOnSchedule = "on_schedule"

	ApplySuggest   = "suggest"
	ApplyFillEmpty = "fill_empty"
	ApplyFill      = "fill"
)

// Attribute is a value to fill, defined inline in a request.
type Attribute struct {
	Name        string                  `json:"name"`
	Type        metamodel.AttributeType `json:"type"`
	Description string                  `json:"description,omitempty"`
	Meta        any                     `json:"meta,omitempty"`
	// EnrichmentType is the vendor meaning (work_email, …); Path picks one
	// property when the type returns an object. Without them the attribute
	// is researched on the web from its name, type and description.
	EnrichmentType string `json:"enrichment_type,omitempty"`
	Path           string `json:"path,omitempty"`
	// WaterfallId pins a waterfall, ahead of every default.
	WaterfallId string `json:"waterfall_id,omitempty"`
	// Transform maps what was found onto the attribute's type; with it, the
	// path may be of any type.
	Transform *Transform `json:"transform,omitempty"`
	// DeriveFrom names other attributes the value is worked out from, by
	// Transform, without a provider call.
	DeriveFrom []string `json:"derive_from,omitempty"`
}

// Transform says how a found value becomes the attribute's. In mode
// when_needed (the default) a value that fits as it is (an enum label, a
// number in text) is taken and anything else is mapped by a model; in mode
// always every value is, to filter or reformat it.
type Transform struct {
	// Mode is TransformModeWhenNeeded (also when empty) or TransformModeAlways.
	Mode         string `json:"mode,omitempty"`
	Instructions string `json:"instructions,omitempty"`
	// ModelId is the model that maps; empty is the platform's default.
	ModelId string `json:"model_id,omitempty"`
}

// Transform modes: when the model maps a found value.
const (
	TransformModeWhenNeeded = "when_needed"
	TransformModeAlways     = "always"
)

// Mapping methods: the value fit as it was (exact), or a model mapped it.
const (
	MappingMethodExact = "exact"
	MappingMethodModel = "model"
)

// ValueMapping is how a found value became the attribute's.
type ValueMapping struct {
	// From is the value that was found; for a derived attribute, the values
	// it was worked out from, by attribute.
	From    any    `json:"from"`
	Method  string `json:"method"`
	ModelId string `json:"model_id,omitempty"`
}

// EnrichAttribute is one entry of EnrichRequest.Attributes: the name of a
// mapped target of the request's entity (Definition nil), or an attribute
// defined inline.
type EnrichAttribute struct {
	Name       string
	Definition *Attribute
}

// Named are entries that name mapped targets of the request's entity.
func Named(names ...string) []EnrichAttribute {
	entries := make([]EnrichAttribute, 0, len(names))
	for _, name := range names {
		entries = append(entries, EnrichAttribute{Name: name})
	}
	return entries
}

// Inline are entries that define their attributes in the request.
func Inline(attributes ...Attribute) []EnrichAttribute {
	entries := make([]EnrichAttribute, 0, len(attributes))
	for _, attribute := range attributes {
		entries = append(entries, EnrichAttribute{Name: attribute.Name, Definition: &attribute})
	}
	return entries
}

func (attribute EnrichAttribute) MarshalJSON() ([]byte, error) {
	if attribute.Definition == nil {
		return json.Marshal(attribute.Name)
	}
	return json.Marshal(attribute.Definition)
}

// EnrichRequest is the body of POST /enrich. The subject is described by
// Input, or by a record (EntitySlug and RecordId) whose values are read
// through the entity's enrichment mapping. Without Attributes, every mapped
// target of EntitySlug is filled.
type EnrichRequest struct {
	Input      map[string]string `json:"input,omitempty"`
	EntitySlug string            `json:"entity_slug,omitempty"`
	RecordId   string            `json:"record_id,omitempty"`
	Attributes []EnrichAttribute `json:"attributes,omitempty"`
}

// EnrichResponse returns the values. Nothing is written to a record.
type EnrichResponse struct {
	EnrichmentRunId  string                     `json:"enrichment_run_id"`
	EnrichmentItemId string                     `json:"enrichment_item_id"`
	Status           ItemStatus                 `json:"status"`
	Results          map[string]AttributeResult `json:"results"`
}

// AttributeResult is what was found for one attribute.
type AttributeResult struct {
	Value   any     `json:"value"`
	Outcome Outcome `json:"outcome"`
	// IsReused marks a value that came from a call another attribute of the
	// same item already made.
	IsReused   bool       `json:"is_reused,omitempty"`
	Confidence Confidence `json:"confidence,omitempty"`
	// Applied is set by a run over records for a value it found.
	Applied   Applied    `json:"applied,omitempty"`
	Citations []Citation `json:"citations,omitempty"`
	// Step is the step that answered, or the last one tried.
	Step                *ResultStep `json:"step,omitempty"`
	EnrichmentAttemptId string      `json:"enrichment_attempt_id,omitempty"`
	// ErrorCode says why an attribute has no value when its outcome is error
	// or skipped.
	ErrorCode string `json:"error_code,omitempty"`
	// Verification is what a model judge said about the value; for an
	// attribute without one, about the last value it rejected.
	Verification *Verification `json:"verification,omitempty"`
	// Mapping is how the value was mapped onto the attribute's type, for an
	// attribute with a transform. ErrorCode not_mappable: the found value
	// maps onto nothing the attribute holds.
	Mapping *ValueMapping `json:"mapping,omitempty"`
}

// Citation is one source of a value a web step found.
type Citation struct {
	Url   string `json:"url"`
	Title string `json:"title,omitempty"`
}

// ResultStep identifies a waterfall step.
type ResultStep struct {
	Kind        string `json:"kind"`
	Provider    string `json:"provider"`
	Source      string `json:"source"`
	WaterfallId string `json:"waterfall_id"`
	StepIndex   int    `json:"step_index"`
}

// Provenance answers GET /provenance: per attribute of one record, the
// enrichment its current value came from.
type Provenance struct {
	EntitySlug string                         `json:"entity_slug"`
	RecordId   string                         `json:"record_id"`
	Provenance map[string]AttributeProvenance `json:"provenance"`
}

// AttributeProvenance is where one value of a record came from.
type AttributeProvenance struct {
	Value any `json:"value"`
	// Applied is how the value reached the record: filled (the run wrote it)
	// or suggested (a reviewer accepted it in RecordDraftId).
	Applied             Applied     `json:"applied"`
	Confidence          Confidence  `json:"confidence,omitempty"`
	Citations           []Citation  `json:"citations,omitempty"`
	Step                *ResultStep `json:"step,omitempty"`
	EnrichmentRunId     string      `json:"enrichment_run_id"`
	EnrichmentItemId    string      `json:"enrichment_item_id"`
	EnrichmentAttemptId string      `json:"enrichment_attempt_id,omitempty"`
	RecordDraftId       string      `json:"record_draft_id,omitempty"`
	// Verification is what a model judge said about the value.
	Verification *Verification `json:"verification,omitempty"`
	// EnrichedAt is when the run found the value.
	EnrichedAt time.Time `json:"enriched_at"`
}

// CreateRunRequest is the body of POST /enrichment-runs: the records of one
// entity to enrich as its mapping defines, listed in RecordIds or selected by
// RecordsQuery, never both.
type CreateRunRequest struct {
	EntitySlug   string        `json:"entity_slug"`
	RecordIds    []string      `json:"record_ids,omitempty"`
	RecordsQuery *RecordsQuery `json:"records_query,omitempty"`
	// Attributes names the mapped targets to fill; without it, all of them.
	Attributes []string `json:"attributes,omitempty"`
	// ApplyOverride replaces the mapping's apply level for every attribute
	// of this run; zero keeps what the mapping says.
	ApplyOverride
	// WaitSeconds (0–30) is how long the request waits for the run to finish.
	WaitSeconds int `json:"wait_seconds,omitempty"`
}

// RecordsQuery selects a run's records by a filter group in the platform's
// own dialect, the one data-service takes as _filter.
type RecordsQuery struct {
	Filter *common.FilterGroup `json:"filter"`
}

// ApplyOverride is what a run does with what it finds, in place of every
// mapped target's apply and fill_min_confidence. Empty fields keep the
// mapping's.
type ApplyOverride struct {
	// Apply is ApplySuggest, ApplyFillEmpty or ApplyFill.
	Apply string `json:"apply,omitempty"`
	// FillMinConfidence is the lowest confidence a value is written directly
	// with: high or medium. Only with ApplyFillEmpty or ApplyFill.
	FillMinConfidence Confidence `json:"fill_min_confidence,omitempty"`
}

// RunResponse answers POST /enrichment-runs.
type RunResponse struct {
	EnrichmentRunId string    `json:"enrichment_run_id"`
	Status          RunStatus `json:"status"`
	RecordDraftIds  []string  `json:"record_draft_ids"`
	ItemCount       int       `json:"item_count"`
	CompletedCount  int       `json:"completed_count"`
}

// Run is one enrichment request as stored.
type Run struct {
	Id         string    `json:"id"`
	OrgId      string    `json:"org_id"`
	Kind       RunKind   `json:"kind"`
	Status     RunStatus `json:"status"`
	EntitySlug string    `json:"entity_slug,omitempty"`
	Attributes []string  `json:"attributes,omitempty"`
	// ResolvedAttributes is the snapshot of what the run fills and how, as
	// the service stored it.
	ResolvedAttributes json.RawMessage `json:"resolved_attributes,omitempty"`
	Origin             RunOrigin       `json:"origin"`
	// Trigger says why the run started.
	Trigger RunTrigger `json:"trigger"`
	// ApplyOverride is what the caller set in place of the mapping's apply
	// level; zero when the mapping decided.
	ApplyOverride
	RecordDraftIds []string       `json:"record_draft_ids,omitempty"`
	ItemCount      int            `json:"item_count"`
	CompletedCount int            `json:"completed_count"`
	CreatedAt      time.Time      `json:"created_at"`
	CreatedBy      common.UserRef `json:"created_by"`
	UpdatedAt      time.Time      `json:"updated_at"`
	UpdatedBy      common.UserRef `json:"updated_by"`
}

// ListRunsQuery filters and pages RunService.List. Pages are counted from 0;
// a zero PageSize takes the service's default (25, 100 at most).
type ListRunsQuery struct {
	// Kind is RunKindSingle (an ad-hoc Enrich call) or RunKindBatch (a run
	// over records).
	Kind       RunKind
	Status     RunStatus
	EntitySlug string
	Page       int
	PageSize   int
}

// RunList is one page of an org's runs, newest first. The runs come without
// their ResolvedAttributes; Get returns them.
type RunList struct {
	Meta common.ResponseMeta `json:"meta"`
	Data []Run               `json:"data"`
}

// RunOrigin names what started a run that no person started.
type RunOrigin struct {
	RecordEventId string `json:"record_event_id,omitempty"`
	// IsScheduledRefresh marks a run the refresh schedule started.
	IsScheduledRefresh bool `json:"is_scheduled_refresh,omitempty"`
	// ResearchRunId is the research run that fills a row it found.
	ResearchRunId string `json:"research_run_id,omitempty"`
}

// RunTrigger says why a run started: a request (manual, or workflow for one
// a workflow made), a trigger of the entity's enrichment mapping (on_create,
// on_update, on_schedule), or a research run that fills what it found.
type RunTrigger string

const (
	RunTriggerManual     RunTrigger = "manual"
	RunTriggerOnCreate   RunTrigger = "on_create"
	RunTriggerOnUpdate   RunTrigger = "on_update"
	RunTriggerOnSchedule RunTrigger = "on_schedule"
	RunTriggerWorkflow   RunTrigger = "workflow"
	RunTriggerResearch   RunTrigger = "research"
	RunTriggerSignal     RunTrigger = "signal"
)

// Item is one record of a run, with what was found for it.
type Item struct {
	Id              string                     `json:"id"`
	OrgId           string                     `json:"org_id"`
	EnrichmentRunId string                     `json:"enrichment_run_id"`
	RecordId        string                     `json:"record_id,omitempty"`
	RecordDraftId   string                     `json:"record_draft_id,omitempty"`
	TransactionId   string                     `json:"transaction_id,omitempty"`
	Input           map[string]string          `json:"input"`
	Status          ItemStatus                 `json:"status"`
	Results         map[string]AttributeResult `json:"results"`
	Error           string                     `json:"error,omitempty"`
	WaitingSince    *time.Time                 `json:"waiting_since,omitempty"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
}

// ItemAttempts is what an item did in its current execution.
type ItemAttempts struct {
	// Data are its attempts, oldest first.
	Data []ItemAttempt `json:"data"`
	// StepResults is how every step of its waterfalls that have ended went,
	// in the order the item went through them. Absent for an item from
	// before they were kept.
	StepResults []StepResult `json:"step_results,omitempty"`
}

// StepResult is one step of a waterfall as it ended for an item. An attempt
// is a call; a step can also take the answer of a call another waterfall of
// the item made, and a check can turn its hit down.
type StepResult struct {
	// WaterfallId is the waterfall of the run the step was gone through
	// for: for a step of a check, the waterfall whose hit it checked.
	WaterfallId string `json:"waterfall_id"`
	// StepIndex is the step's place, counted from 0, in that waterfall, or
	// for a step of a check in its validation waterfall.
	StepIndex int `json:"step_index"`
	// IsValidation marks a step of the validation waterfall.
	// CheckedStepIndex is then the step whose hit it checked.
	IsValidation     bool `json:"is_validation,omitempty"`
	CheckedStepIndex *int `json:"checked_step_index,omitempty"`
	// Outcome is how the step ended for this waterfall.
	Outcome   Outcome `json:"outcome"`
	ErrorCode string  `json:"error_code,omitempty"`
	// EnrichmentAttemptId is the call the step's answer came from: its own,
	// or with IsReused the one another waterfall of the item made.
	EnrichmentAttemptId string `json:"enrichment_attempt_id,omitempty"`
	IsReused            bool   `json:"is_reused,omitempty"`
	// Value is what a hit found, as this waterfall took it: the call's
	// answer read through the step's output mapping, which an attempt's
	// Result, the answer as the provider gave it, is not. For a step of a
	// check, the check's answer. Absent for a step that did not hit.
	Value any `json:"value,omitempty"`
	// Verdict is what the waterfall's check said about a hit: accepted,
	// rejected or unverified. Empty for a hit that was not checked.
	Verdict string `json:"verdict,omitempty"`
	// Verifications is what a model judge said about each part of a hit,
	// by output path, each with the value it judged.
	Verifications map[string]Verification `json:"verifications,omitempty"`
}

// ItemAttempt is one step an item tried: a provider call, or a step skipped
// before any call, with the waterfall of its run it belongs to.
type ItemAttempt struct {
	Id               string `json:"id"`
	OrgId            string `json:"org_id"`
	EnrichmentItemId string `json:"enrichment_item_id"`
	// Attributes are the item attributes the call was made for.
	Attributes     []string `json:"attributes"`
	EnrichmentType string   `json:"enrichment_type,omitempty"`
	Kind           string   `json:"kind"`
	Provider       string   `json:"provider"`
	// Source is whose credential the step ran on: platform or connection.
	Source                 string  `json:"source"`
	EnrichmentConnectionId string  `json:"enrichment_connection_id,omitempty"`
	StepIndex              int     `json:"step_index"`
	Outcome                Outcome `json:"outcome"`
	IsBillable             bool    `json:"is_billable"`
	ProviderRef            string  `json:"provider_ref,omitempty"`
	LatencyMs              int64   `json:"latency_ms"`
	ErrorCode              string  `json:"error_code,omitempty"`
	// Result is what a hit found. nil for every other outcome.
	Result      *AttemptResult `json:"result,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	// WaterfallId is the waterfall, as the run's resolved attributes hold
	// it, the attempt was made in. Empty when they hold no step for it.
	WaterfallId string `json:"waterfall_id,omitempty"`
	// IsValidation marks a call that checked a hit of that waterfall: a
	// step of its validation waterfall, which StepIndex then counts in.
	IsValidation bool `json:"is_validation,omitempty"`
}

// AttemptResult is what a provider call that hit found, as the provider
// answered.
type AttemptResult struct {
	Value      any                      `json:"value"`
	Confidence Confidence               `json:"confidence,omitempty"`
	Grounding  map[string]PathGrounding `json:"grounding,omitempty"`
}

// PathGrounding is the provider's backing for one path of a value.
type PathGrounding struct {
	Confidence Confidence `json:"confidence,omitempty"`
	Citations  []Citation `json:"citations,omitempty"`
}

// Block is what one attribute does in enrichment: a target (a value to
// fill), an input (a value providers are called with), or both. On a
// relation it names the inputs the related record lends.
type Block struct {
	EnrichmentType string   `json:"enrichment_type,omitempty"`
	Path           string   `json:"path,omitempty"`
	WaterfallId    string   `json:"waterfall_id,omitempty"`
	Triggers       []string `json:"triggers,omitempty"`
	// TriggersSince is set by the service; a caller's value is ignored.
	TriggersSince    map[string]time.Time `json:"triggers_since,omitempty"`
	WhenChanged      []string             `json:"when_changed,omitempty"`
	RefreshEveryDays int                  `json:"refresh_every_days,omitempty"`
	// Apply is suggest (the default), fill_empty or fill.
	Apply             string     `json:"apply,omitempty"`
	FillMinConfidence Confidence `json:"fill_min_confidence,omitempty"`
	MaxAgeDays        int        `json:"max_age_days,omitempty"`
	// Transform and DeriveFrom: see Attribute.
	Transform         *Transform `json:"transform,omitempty"`
	DeriveFrom        []string   `json:"derive_from,omitempty"`
	Input             string     `json:"input,omitempty"`
	InputsFromRelated []string   `json:"inputs_from_related,omitempty"`
	// RelatedEntitySlug is set by the service; a caller's value is ignored.
	RelatedEntitySlug string `json:"related_entity_slug,omitempty"`
}

// IsTarget reports whether the block asks for its attribute to be filled, as
// the service sees it. A block that sets nothing is a target too (the web
// fills it); one that only names an input or a relation's inputs is not.
func (block Block) IsTarget() bool {
	hasTargetKey := block.EnrichmentType != "" || block.Path != "" || block.WaterfallId != "" ||
		len(block.Triggers) > 0 || len(block.WhenChanged) > 0 || block.RefreshEveryDays != 0 ||
		block.Apply != "" || block.FillMinConfidence != "" || block.MaxAgeDays != 0 ||
		block.Transform != nil || len(block.DeriveFrom) > 0
	return hasTargetKey || (block.Input == "" && len(block.InputsFromRelated) == 0)
}

// Entry is one attribute's block as the API shows it. Orphaned marks an
// entry the entity's schema no longer backs; it is read-only.
type Entry struct {
	Block
	Orphaned bool `json:"orphaned,omitempty"`
}

// Mapping is an entity's enrichment mapping.
type Mapping struct {
	Id         string           `json:"id"`
	OrgId      string           `json:"org_id"`
	EntitySlug string           `json:"entity_slug"`
	ModuleSlug string           `json:"module_slug"`
	Enrichment map[string]Entry `json:"enrichment"`
	CreatedAt  time.Time        `json:"created_at"`
	CreatedBy  common.UserRef   `json:"created_by"`
	UpdatedAt  time.Time        `json:"updated_at"`
	UpdatedBy  common.UserRef   `json:"updated_by"`
}

// ReplaceMappingRequest replaces an entity's whole mapping. UpdatedAt is the
// updated_at of the mapping that was read: left out for an entity without a
// mapping, and matching the stored one otherwise (else 409).
type ReplaceMappingRequest struct {
	Enrichment map[string]Entry `json:"enrichment"`
	UpdatedAt  *time.Time       `json:"updated_at,omitempty"`
}

// Waterfall is the ordered steps that fill one enrichment type or one entity
// attribute. OrgId "" marks a platform default, which is read-only.
type Waterfall struct {
	Id             string               `json:"id"`
	OrgId          string               `json:"org_id"`
	Name           string               `json:"name"`
	EnrichmentType string               `json:"enrichment_type,omitempty"`
	EntitySlug     string               `json:"entity_slug,omitempty"`
	Attribute      string               `json:"attribute,omitempty"`
	Steps          []WaterfallStep      `json:"steps"`
	Validation     *WaterfallValidation `json:"validation,omitempty"`
	StopCondition  string               `json:"stop_condition"`
	IsDefault      bool                 `json:"is_default"`
	Status         string               `json:"status"`
	CreatedAt      time.Time            `json:"created_at"`
	CreatedBy      common.UserRef       `json:"created_by"`
	UpdatedAt      time.Time            `json:"updated_at"`
	UpdatedBy      common.UserRef       `json:"updated_by"`
}

// WaterfallStep is one step. Kind "provider" and "web" name a provider that
// runs on a platform key. Kind "connection" names an enrichment connection
// instead: the step runs on the org's own account (its Clay).
type WaterfallStep struct {
	Kind                   string `json:"kind"`
	Provider               string `json:"provider,omitempty"`
	EnrichmentConnectionId string `json:"enrichment_connection_id,omitempty"`
	// IsDisabled leaves the step out of runs. A waterfall needs one step
	// that is not disabled.
	IsDisabled bool `json:"is_disabled,omitempty"`
	// SourceType is what a provider step asks its provider for when that is
	// not the waterfall's type, such as company_profile for an org's own
	// type. OutputMapping then reads it as the waterfall's type.
	SourceType string `json:"source_type,omitempty"`
	// OutputMapping names where in the step's answer each part of the
	// waterfall's type is found: {"value": "employee_count"} for a type
	// with a single value, or by output path. A connection step's mapping
	// reads its routine's result, in place of its connection's mapping.
	OutputMapping map[string]string `json:"output_mapping,omitempty"`
}

// WaterfallValidation checks every hit through the default waterfall of
// another enrichment type.
type WaterfallValidation struct {
	// Kind is "waterfall" (the default) or "model".
	Kind string `json:"kind,omitempty"`
	// EnrichmentType is the type whose default waterfall checks a hit, for
	// kind waterfall.
	EnrichmentType string `json:"enrichment_type,omitempty"`
	// Evaluator, Instructions, Checks, Context and the probability bands
	// configure a model judge (kind model). Checks are keyed by output path,
	// "value" for a type with a single value.
	Evaluator            *ModelEvaluator       `json:"evaluator,omitempty"`
	Instructions         string                `json:"instructions,omitempty"`
	Checks               map[string]ValueCheck `json:"checks,omitempty"`
	Context              []string              `json:"context,omitempty"`
	AcceptMinProbability *float64              `json:"accept_min_probability,omitempty"`
	RejectMaxProbability *float64              `json:"reject_max_probability,omitempty"`
}

// ModelEvaluator is how a judge runs: "decide" (calibrated yes or no) or
// "reason" (a written verdict), on ModelId or agent-service's default.
type ModelEvaluator struct {
	Kind    string `json:"kind"`
	ModelId string `json:"model_id,omitempty"`
}

// ValueCheck is what the judge asks about one part of a hit.
type ValueCheck struct {
	Instructions string         `json:"instructions"`
	Criteria     *CheckCriteria `json:"criteria,omitempty"`
}

// CheckCriteria spells out when a value is plausible and when it is not.
type CheckCriteria struct {
	True  string `json:"true"`
	False string `json:"false"`
}

// Verification is a model judge's verdict on one part of a hit: accepted,
// rejected or unverified.
type Verification struct {
	Verdict     string   `json:"verdict"`
	Probability *float64 `json:"probability,omitempty"`
	Why         string   `json:"why,omitempty"`
	ModelId     string   `json:"model_id,omitempty"`
	Value       any      `json:"value,omitempty"`
	StepIndex   int      `json:"step_index"`
}

// CreateWaterfallRequest is an org's new waterfall.
type CreateWaterfallRequest struct {
	Name           string               `json:"name"`
	EnrichmentType string               `json:"enrichment_type,omitempty"`
	EntitySlug     string               `json:"entity_slug,omitempty"`
	Attribute      string               `json:"attribute,omitempty"`
	Steps          []WaterfallStep      `json:"steps"`
	Validation     *WaterfallValidation `json:"validation,omitempty"`
	// StopCondition is first_hit when left out.
	StopCondition string `json:"stop_condition,omitempty"`
	IsDefault     bool   `json:"is_default,omitempty"`
}

// PatchWaterfallRequest changes the members it names. ClearValidation takes
// the validation away (it sends "validation": null) and wins over Validation.
type PatchWaterfallRequest struct {
	Name            *string
	Steps           *[]WaterfallStep
	Validation      *WaterfallValidation
	ClearValidation bool
	StopCondition   *string
	IsDefault       *bool
	Status          *string
}

func (patch PatchWaterfallRequest) MarshalJSON() ([]byte, error) {
	body := map[string]any{}
	if patch.Name != nil {
		body["name"] = *patch.Name
	}
	if patch.Steps != nil {
		body["steps"] = *patch.Steps
	}
	switch {
	case patch.ClearValidation:
		body["validation"] = nil
	case patch.Validation != nil:
		body["validation"] = patch.Validation
	}
	if patch.StopCondition != nil {
		body["stop_condition"] = *patch.StopCondition
	}
	if patch.IsDefault != nil {
		body["is_default"] = *patch.IsDefault
	}
	if patch.Status != nil {
		body["status"] = *patch.Status
	}
	return json.Marshal(body)
}

// EnrichmentType is one thing that can be asked for.
type EnrichmentType struct {
	Key string `json:"key"`
	// Name, Description and OrgId are set on an org's own type; OrgId ""
	// is one of the platform's.
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	OrgId       string `json:"org_id,omitempty"`
	// InputSchema lists the sets of input keys any one of which is enough.
	InputSchema  [][]string   `json:"input_schema"`
	OutputSchema OutputSchema `json:"output_schema"`
}

type OutputSchema struct {
	Type  string       `json:"type"`
	Paths []OutputPath `json:"paths,omitempty"`
}

type OutputPath struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// CreateEnrichmentTypeRequest defines one of the org's own enrichment
// types. Output types: string, number, boolean, string_list, or object with
// paths of those.
type CreateEnrichmentTypeRequest struct {
	Key          string       `json:"key"`
	Name         string       `json:"name"`
	Description  string       `json:"description"`
	InputSchema  [][]string   `json:"input_schema"`
	OutputSchema OutputSchema `json:"output_schema"`
}

// PatchEnrichmentTypeRequest changes the members it names. Paths can be
// added; existing ones keep their name and type.
type PatchEnrichmentTypeRequest struct {
	Name         *string       `json:"name,omitempty"`
	Description  *string       `json:"description,omitempty"`
	InputSchema  *[][]string   `json:"input_schema,omitempty"`
	OutputSchema *OutputSchema `json:"output_schema,omitempty"`
}

// EnrichmentTypes is the catalog of enrichment types, with the input keys an
// entity's attributes can provide.
type EnrichmentTypes struct {
	Data      []EnrichmentType `json:"data"`
	InputKeys []string         `json:"input_keys"`
}

// Provider is one vendor of the catalog. It carries no credentials and no
// costs.
type Provider struct {
	Key       string             `json:"key"`
	Title     string             `json:"title"`
	LogoUrl   string             `json:"logo_url"`
	Offerings []ProviderOffering `json:"offerings"`
	// Web is set on a provider that can research attributes on the web.
	Web *ProviderOffering `json:"web,omitempty"`
	// ConnectorKey is set on a provider that runs on the org's own
	// connection of that connector, through an enrichment connection. Such
	// a provider lists no offerings: what it supplies is up to the routine
	// each enrichment connection names.
	ConnectorKey string `json:"connector_key,omitempty"`
	// RoutineLabel is what the vendor of such a provider calls a routine,
	// such as "Function".
	RoutineLabel string `json:"routine_label,omitempty"`
}

// ProviderOffering is one enrichment type a provider supplies.
type ProviderOffering struct {
	EnrichmentType string     `json:"enrichment_type"`
	RequiredInputs [][]string `json:"required_inputs"`
	Paths          []string   `json:"paths,omitempty"`
	ChargePolicy   string     `json:"charge_policy"`
	IsAsync        bool       `json:"is_async"`
}

// EnrichmentConnection statuses. The service sets "error" when the
// connection's credential stopped working; setting "active" tries it again.
const (
	ConnectionStatusActive   = "active"
	ConnectionStatusInactive = "inactive"
	ConnectionStatusError    = "error"
)

// OutputKeyValue is the output mapping key of an enrichment type whose
// output is a single value, such as work_email.
const OutputKeyValue = "value"

// EnrichmentConnection binds an org to one of its connector-service
// connections (its own Clay key) and to the routine a waterfall's
// "connection" step runs. The credential stays in connector-service.
type EnrichmentConnection struct {
	Id           string                     `json:"id"`
	OrgId        string                     `json:"org_id"`
	Name         string                     `json:"name"`
	ConnectionId string                     `json:"connection_id"`
	ConnectorKey string                     `json:"connector_key"`
	Config       EnrichmentConnectionConfig `json:"config"`
	Status       string                     `json:"status"`
	StatusDetail string                     `json:"status_detail,omitempty"`
	CreatedAt    time.Time                  `json:"created_at"`
	CreatedBy    common.UserRef             `json:"created_by"`
	UpdatedAt    time.Time                  `json:"updated_at"`
	UpdatedBy    common.UserRef             `json:"updated_by"`
}

// EnrichmentConnectionConfig says which routine to run and how its inputs
// and results line up with what a waterfall works with.
type EnrichmentConnectionConfig struct {
	// EnrichmentType is the type the routine's result fills, as OutputMapping
	// maps it: a platform type or one of the org's own. Empty on a
	// connection saved before it was stored.
	EnrichmentType string `json:"enrichment_type,omitempty"`
	RoutineId      string `json:"routine_id"`
	// InputMapping names the routine's input for an input key:
	// {"company_domain": "domain"}. The step needs every key it lists.
	InputMapping map[string]string `json:"input_mapping"`
	// OutputMapping names where in the routine's result each part of the
	// enrichment type's output is found, as a dotted path: {"value": "email"}
	// for a type with a single value, or {"title": "job.title"} by output
	// path for a profile.
	OutputMapping map[string]string `json:"output_mapping"`
	// FixedInputs are values the routine always gets, by its input name:
	// {"country": "DE"}. An input is mapped or fixed, not both.
	FixedInputs map[string]string `json:"fixed_inputs,omitempty"`
}

// TestEnrichmentConnectionRequest runs a routine once with a config that
// may not be saved yet, with a value for each input key it maps. It spends
// one run of the org's own credits.
type TestEnrichmentConnectionRequest struct {
	ConnectionId string                     `json:"connection_id"`
	Config       EnrichmentConnectionConfig `json:"config"`
	Input        map[string]string          `json:"input"`
}

// TestEnrichmentConnectionResponse is what the routine returned, as it came
// and as its non-empty values by dotted path.
type TestEnrichmentConnectionResponse struct {
	Result map[string]any `json:"result"`
	Fields []ResultField  `json:"fields"`
}

// ResultField is one value of a routine's result and its path.
type ResultField struct {
	Path  string `json:"path"`
	Value any    `json:"value"`
}

// CreateEnrichmentConnectionRequest binds one of the org's connections to a
// routine.
type CreateEnrichmentConnectionRequest struct {
	Name         string                     `json:"name"`
	ConnectionId string                     `json:"connection_id"`
	Config       EnrichmentConnectionConfig `json:"config"`
}

// PatchEnrichmentConnectionRequest changes the members it names. Status
// takes "active" or "inactive".
type PatchEnrichmentConnectionRequest struct {
	Name   *string                     `json:"name,omitempty"`
	Config *EnrichmentConnectionConfig `json:"config,omitempty"`
	Status *string                     `json:"status,omitempty"`
}

// Research definition statuses.
const (
	ResearchDefinitionStatusActive   = "active"
	ResearchDefinitionStatusInactive = "inactive"
)

// Research update policies: what a found row proposes for a record it
// matches.
const (
	// ResearchUpdatePolicyFillEmpty proposes only the attributes the record
	// holds nothing under. The default.
	ResearchUpdatePolicyFillEmpty = "fill_empty"
	// ResearchUpdatePolicyOverwrite proposes every attribute whose found
	// value differs from the record's.
	ResearchUpdatePolicyOverwrite = "overwrite"
)

// ResearchTriggerOnSchedule is the one trigger a definition takes. A run can
// always be started by hand.
const ResearchTriggerOnSchedule = "on_schedule"

// ResearchCriteria says what to find.
type ResearchCriteria struct {
	// Query describes the rows in plain words.
	Query string `json:"query"`
	// Count is how many rows one run looks for at most (10 by default, 100
	// at most).
	Count int `json:"count"`
	// Criteria are conditions every row must meet, at most 5.
	Criteria []string `json:"criteria,omitempty"`
}

// ResearchAttributeRef names an attribute a research fills through its
// waterfall.
type ResearchAttributeRef struct {
	Attribute string `json:"attribute"`
}

// ResearchEntityRule maps the found rows onto one entity.
type ResearchEntityRule struct {
	EntitySlug string `json:"entity_slug"`
	// MatchKey is the attribute a found row is compared by with the
	// entity's records; it is one of CriteriaFields. Without one every row
	// is proposed as a new record.
	MatchKey     string `json:"match_key,omitempty"`
	UpdatePolicy string `json:"update_policy,omitempty"`
	// CriteriaFields are the attributes filled from the discovery itself.
	CriteriaFields []string `json:"criteria_fields"`
	// Fields are the attributes filled through their waterfalls. nil fills
	// every mapped target of the entity that is no criteria field; an empty
	// list fills none.
	Fields []ResearchAttributeRef `json:"fields"`
}

// ResearchChildRule maps people found for a company onto an entity whose
// records belong to the company's record.
type ResearchChildRule struct {
	ResearchEntityRule
	// RelationAttribute is the child entity's relation to the root entity.
	RelationAttribute string `json:"relation_attribute"`
	// Description says whom to look for, such as "Head of Sales".
	Description string `json:"description"`
	// MaxPerParent is how many people are found per company (1 by default,
	// 5 at most).
	MaxPerParent int `json:"max_per_parent"`
}

type ResearchEntityMapping struct {
	Root     ResearchEntityRule  `json:"root"`
	Children []ResearchChildRule `json:"children,omitempty"`
}

// ResearchSchedule says how often an on_schedule research runs.
type ResearchSchedule struct {
	EveryDays int `json:"every_days"`
}

// ResearchDefinition is what to find, how it maps onto entities, and when to
// look again.
type ResearchDefinition struct {
	Id    string `json:"id"`
	OrgId string `json:"org_id"`
	Name  string `json:"name"`
	// Source is where the rows are found. nil for the platform's web search.
	Source        *ResearchSource       `json:"source,omitempty"`
	Criteria      ResearchCriteria      `json:"criteria"`
	EntityMapping ResearchEntityMapping `json:"entity_mapping"`
	Triggers      []string              `json:"triggers"`
	Schedule      *ResearchSchedule     `json:"schedule,omitempty"`
	NextRunAt     *time.Time            `json:"next_run_at,omitempty"`
	Status        string                `json:"status"`
	CreatedAt     time.Time             `json:"created_at"`
	CreatedBy     common.UserRef        `json:"created_by"`
	UpdatedAt     time.Time             `json:"updated_at"`
	UpdatedBy     common.UserRef        `json:"updated_by"`
}

// ResearchSource says where a research finds its rows, when that is not the
// platform's web search: in the database of a vendor the org connected with
// its own account, or by an agent of agent-service. It names one of the two.
// A search on a connection runs on the org's own key and spends the org's own
// quota at the vendor. An agent works in a session of its own, as the person
// the run belongs to.
type ResearchSource struct {
	// ConnectionId is the org's connection at connector-service.
	ConnectionId string `json:"connection_id"`
	// ConnectorKey names the connection's connector, such as "clay". The
	// service sets it.
	ConnectorKey string `json:"connector_key,omitempty"`
	// AgentKey is the agent at agent-service that finds the rows.
	AgentKey string `json:"agent_key,omitempty"`
}

// CreateResearchDefinitionRequest is the body of ResearchService.CreateDefinition.
type CreateResearchDefinitionRequest struct {
	Name string `json:"name"`
	// Source names one of the org's own connections to search, or an agent
	// that does the research, instead of the platform's web search. On a
	// connection Criteria.Query is written in the vendor's query language;
	// for an agent it is plain words.
	Source        *ResearchSource       `json:"source,omitempty"`
	Criteria      ResearchCriteria      `json:"criteria"`
	EntityMapping ResearchEntityMapping `json:"entity_mapping"`
	Triggers      []string              `json:"triggers,omitempty"`
	Schedule      *ResearchSchedule     `json:"schedule,omitempty"`
	Status        string                `json:"status,omitempty"`
}

// PatchResearchDefinitionRequest changes the members it names; Criteria and
// EntityMapping are replaced whole. An empty Triggers list takes the
// schedule away. A Source that names neither a connection nor an agent goes
// back to the web search.
type PatchResearchDefinitionRequest struct {
	Name          *string                `json:"name,omitempty"`
	Source        *ResearchSource        `json:"source,omitempty"`
	Criteria      *ResearchCriteria      `json:"criteria,omitempty"`
	EntityMapping *ResearchEntityMapping `json:"entity_mapping,omitempty"`
	Triggers      *[]string              `json:"triggers,omitempty"`
	Schedule      *ResearchSchedule      `json:"schedule,omitempty"`
	Status        *string                `json:"status,omitempty"`
}

// Research run triggers.
const (
	ResearchRunTriggerManual     = "manual"
	ResearchRunTriggerOnSchedule = "on_schedule"
)

// ResearchRunDefinition is the part of a definition a run works from, kept
// as it was when the run started.
type ResearchRunDefinition struct {
	Source        *ResearchSource       `json:"source,omitempty"`
	Criteria      ResearchCriteria      `json:"criteria"`
	EntityMapping ResearchEntityMapping `json:"entity_mapping"`
}

// ResearchRun is one execution of a research definition. Its Status is a
// RunStatus.
type ResearchRun struct {
	Id                   string                `json:"id"`
	OrgId                string                `json:"org_id"`
	ResearchDefinitionId string                `json:"research_definition_id"`
	Trigger              string                `json:"trigger"`
	Definition           ResearchRunDefinition `json:"definition"`
	// ProviderRef is the discovery provider's id of the search, or the
	// session of the agent that does the research.
	ProviderRef    string    `json:"provider_ref,omitempty"`
	Status         RunStatus `json:"status"`
	RecordDraftIds []string  `json:"record_draft_ids"`
	// ResultCount is how many rows were found, ProposedCount how many of
	// them are in a record draft.
	ResultCount   int            `json:"result_count"`
	ProposedCount int            `json:"proposed_count"`
	Error         string         `json:"error,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	CreatedBy     common.UserRef `json:"created_by"`
	UpdatedAt     time.Time      `json:"updated_at"`
	UpdatedBy     common.UserRef `json:"updated_by"`
}

// ListResearchRunsQuery filters and pages ResearchService.ListRuns. Pages
// are counted from 0; a zero PageSize takes the service's default (25, 100
// at most).
type ListResearchRunsQuery struct {
	ResearchDefinitionId string
	Page                 int
	PageSize             int
}

// ResearchRunList is one page of an org's research runs, newest first.
type ResearchRunList struct {
	Meta common.ResponseMeta `json:"meta"`
	Data []ResearchRun       `json:"data"`
}

// What a found row proposes.
const (
	ResearchIntentCreate = "create"
	ResearchIntentUpdate = "update"
	ResearchIntentNone   = "none"
)

// Research result statuses. "proposed" waits for a reviewer; "accepted",
// "edited" and "rejected" are what the reviewer decided; "unchanged" matched
// a record and had nothing new for it; "skipped" was rejected in an earlier
// run and is not proposed again.
const (
	ResearchResultStatusPending   = "pending"
	ResearchResultStatusProposed  = "proposed"
	ResearchResultStatusAccepted  = "accepted"
	ResearchResultStatusEdited    = "edited"
	ResearchResultStatusRejected  = "rejected"
	ResearchResultStatusUnchanged = "unchanged"
	ResearchResultStatusSkipped   = "skipped"
	ResearchResultStatusFailed    = "failed"
)

// ResearchParentKey is the single key of a person's relation value while the
// company they belong to is no record yet: {"research_result_id": "<id>"}.
const ResearchParentKey = "research_result_id"

// ResearchEvidence is where one value of a found row came from.
type ResearchEvidence struct {
	// Label names the source: "Research", or the provider whose waterfall
	// step answered.
	Label     string     `json:"label,omitempty"`
	Citations []Citation `json:"citations,omitempty"`
}

// ResearchResult is one found row.
type ResearchResult struct {
	Id                     string `json:"id"`
	OrgId                  string `json:"org_id"`
	ResearchRunId          string `json:"research_run_id"`
	ResearchDefinitionId   string `json:"research_definition_id"`
	ParentResearchResultId string `json:"parent_research_result_id,omitempty"`
	EntitySlug             string `json:"entity_slug"`
	// ProviderRef is the discovery provider's id of the row.
	ProviderRef string          `json:"provider_ref,omitempty"`
	Raw         json.RawMessage `json:"raw,omitempty"`
	// Values are the attribute values the row is proposed with; for a row
	// that proposes nothing, what was found.
	Values   map[string]any              `json:"values"`
	Evidence map[string]ResearchEvidence `json:"evidence,omitempty"`
	// MatchValue is the row's value under the entity's match key.
	MatchValue      string `json:"match_value,omitempty"`
	MatchedRecordId string `json:"matched_record_id,omitempty"`
	ProposedIntent  string `json:"proposed_intent"`
	RecordDraftId   string `json:"record_draft_id,omitempty"`
	TransactionId   string `json:"transaction_id,omitempty"`
	// RecordId is the record an accepted row became, or the one it matched.
	RecordId  string    `json:"record_id,omitempty"`
	Status    string    `json:"status"`
	Error     string    `json:"error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Signal kinds the service detects itself. The set is open: a signal mapping
// exists per kind.
const (
	// A scheduled refresh found another value than the record holds.
	SignalKindFieldChange = "field_change"
	// A scheduled refresh found a person at another company.
	SignalKindJobChange = "job_change"
	// A scheduled refresh found another employee count for a company.
	SignalKindHeadcountChange = "headcount_change"
	// What a web monitor looks for.
	SignalKindFunding = "funding"
	SignalKindNews    = "news"
	SignalKindHiring  = "hiring"
)

// Signal is one detected change about a record.
type Signal struct {
	Id    string `json:"id"`
	OrgId string `json:"org_id"`
	Kind  string `json:"kind"`
	// SignalMonitorId or EnrichmentRunId names the source: a monitor, or the
	// scheduled refresh run that found the change.
	SignalMonitorId string `json:"signal_monitor_id,omitempty"`
	EnrichmentRunId string `json:"enrichment_run_id,omitempty"`
	// EntitySlug and RecordId name the record the signal is about. Field is
	// the attribute that changed, for a signal about one.
	EntitySlug    string `json:"entity_slug,omitempty"`
	RecordId      string `json:"record_id,omitempty"`
	Field         string `json:"field,omitempty"`
	PreviousValue any    `json:"previous_value,omitempty"`
	Value         any    `json:"value,omitempty"`
	Summary       string `json:"summary"`
	// Evidence are the sources the change was found in.
	Evidence            []Citation `json:"evidence,omitempty"`
	EnrichmentAttemptId string     `json:"enrichment_attempt_id,omitempty"`
	// RecordDraftId is the draft the kind's signal mapping proposed. Empty
	// for a kind without a mapping.
	RecordDraftId string    `json:"record_draft_id,omitempty"`
	DedupeKey     string    `json:"dedupe_key"`
	DetectedAt    time.Time `json:"detected_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// ListSignalsQuery filters Signals.List. Every member narrows the list.
type ListSignalsQuery struct {
	Kind            string
	EntitySlug      string
	RecordId        string
	SignalMonitorId string
	EnrichmentRunId string
	Page            int
	PageSize        int
}

// SignalList is one page of an org's signals, newest first.
type SignalList struct {
	Meta common.ResponseMeta `json:"meta"`
	Data []Signal            `json:"data"`
}

// SignalSubjectTarget is what a signal mapping's relation or update points
// at: the record the signal is about.
const SignalSubjectTarget = "subject"

// Update policies of a signal mapping's update.
const (
	SignalUpdatePolicyFillEmpty = "fill_empty"
	SignalUpdatePolicyOverwrite = "overwrite"
)

// SignalCreateEffect is a record a signal creates.
type SignalCreateEffect struct {
	// Ref names the record for the relations of later creates. Optional.
	Ref        string `json:"ref,omitempty"`
	EntitySlug string `json:"entity_slug"`
	// Values are the record's values by attribute. A text may hold the
	// placeholders {{summary}}, {{value}}, {{previous_value}}, {{evidence}}
	// and {{detected_at}}.
	Values map[string]any `json:"values,omitempty"`
	// Relations say, by relation attribute, what the record points at:
	// "subject", or the ref of an earlier create.
	Relations map[string]string `json:"relations,omitempty"`
}

// SignalUpdateEffect is what a signal proposes to change on its subject.
type SignalUpdateEffect struct {
	// Target is always "subject".
	Target       string         `json:"target"`
	Attributes   map[string]any `json:"attributes"`
	UpdatePolicy string         `json:"update_policy,omitempty"`
}

// SignalEffects is what a signal of one kind does to records.
type SignalEffects struct {
	Create []SignalCreateEffect `json:"create"`
	Update []SignalUpdateEffect `json:"update"`
}

// SignalMapping is an org's record effects for one signal kind.
type SignalMapping struct {
	Id         string        `json:"id"`
	OrgId      string        `json:"org_id"`
	Kind       string        `json:"kind"`
	ModuleSlug string        `json:"module_slug"`
	Effects    SignalEffects `json:"effects"`
	// Orphaned names the parts of the effects that no longer fit the org's
	// entities, such as "create[0].values.type".
	Orphaned  []string       `json:"orphaned,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	CreatedBy common.UserRef `json:"created_by"`
	UpdatedAt time.Time      `json:"updated_at"`
	UpdatedBy common.UserRef `json:"updated_by"`
}

// PutSignalMappingRequest is the whole of what a signal kind does to records.
type PutSignalMappingRequest struct {
	Effects SignalEffects `json:"effects"`
}

// Signal monitor kinds and statuses.
const (
	// SignalMonitorKindWeb looks on the web on a schedule.
	SignalMonitorKindWeb = "web"
	// SignalMonitorKindConnection takes the events a vendor pushes at one
	// of the org's own connections.
	SignalMonitorKindConnection = "connection"
	SignalMonitorStatusActive   = "active"
	SignalMonitorStatusInactive = "inactive"
)

// SignalMonitorSubject says which records a monitor covers: one of RecordIds
// and RecordsQuery, of one entity. A connection monitor takes neither: it
// covers every record of the entity an event is about.
type SignalMonitorSubject struct {
	EntitySlug   string        `json:"entity_slug"`
	RecordIds    []string      `json:"record_ids,omitempty"`
	RecordsQuery *RecordsQuery `json:"records_query,omitempty"`
}

// SignalMonitorConfig is what a monitor looks for.
type SignalMonitorConfig struct {
	// SignalKinds are the kinds a web monitor looks for: news, funding and
	// hiring. A connection monitor takes the kinds listed, and every kind
	// the vendor pushes when none is.
	SignalKinds []string `json:"signal_kinds,omitempty"`
	// ConnectionId is the org's connection at connector-service whose
	// pushed events a connection monitor takes.
	ConnectionId string `json:"connection_id,omitempty"`
	// ConnectorKey names the connection's connector, such as "clay". The
	// service sets it.
	ConnectorKey string `json:"connector_key,omitempty"`
}

// SignalMonitorSchedule says how often a web monitor checks. A connection
// monitor has no schedule: EveryDays is 0.
type SignalMonitorSchedule struct {
	EveryDays int `json:"every_days"`
}

// SignalMonitor is a standing monitor for events about records: one that
// looks on the web on a schedule, or one that takes what a vendor pushes.
type SignalMonitor struct {
	Id          string                `json:"id"`
	OrgId       string                `json:"org_id"`
	Name        string                `json:"name"`
	Kind        string                `json:"kind"`
	Subject     SignalMonitorSubject  `json:"subject"`
	Config      SignalMonitorConfig   `json:"config"`
	Schedule    SignalMonitorSchedule `json:"schedule"`
	ProviderRef string                `json:"provider_ref,omitempty"`
	Status      string                `json:"status"`
	// StatusDetail says why the last check failed. Empty otherwise.
	StatusDetail string `json:"status_detail,omitempty"`
	// LastRunAt is the last check that worked.
	LastRunAt *time.Time     `json:"last_run_at,omitempty"`
	NextRunAt *time.Time     `json:"next_run_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	CreatedBy common.UserRef `json:"created_by"`
	UpdatedAt time.Time      `json:"updated_at"`
	UpdatedBy common.UserRef `json:"updated_by"`
}

// CreateSignalMonitorRequest is the body of Signals.CreateMonitor.
type CreateSignalMonitorRequest struct {
	Name     string                `json:"name"`
	Kind     string                `json:"kind"`
	Subject  SignalMonitorSubject  `json:"subject"`
	Config   SignalMonitorConfig   `json:"config"`
	Schedule SignalMonitorSchedule `json:"schedule"`
	// Status is active unless it says inactive.
	Status string `json:"status,omitempty"`
}

// PatchSignalMonitorRequest changes the members it names; a monitor's kind is
// fixed.
type PatchSignalMonitorRequest struct {
	Name     *string                `json:"name,omitempty"`
	Subject  *SignalMonitorSubject  `json:"subject,omitempty"`
	Config   *SignalMonitorConfig   `json:"config,omitempty"`
	Schedule *SignalMonitorSchedule `json:"schedule,omitempty"`
	Status   *string                `json:"status,omitempty"`
}
