// Package data provides the records and queries services backed by the
// data-service.
package data

import (
	"go.proteos.ai/model/common"
	datamodel "go.proteos.ai/model/data"
	dataapi "go.proteos.ai/model/data/api"
)

// ListRecordsOptions filters and paginates GET /data/v1/records/{entitySlug}.
//
// Filters carries arbitrary attribute filters as flat query-string params.
// Operators use bracket syntax: [eq], [ne], [gt], [gte], [lt], [lte], [in]
// (pipe-separated), [not_in], [contains], [not_contains], [contains_all]
// (pipe-separated, arrays only), [starts_with], [ends_with], [empty],
// [not_empty]. The default operator is [eq]. On array attributes
// contains / not_contains / in / not_in / contains_all are set-membership
// tests (has / does not have / has any of / has none of / has all of). Flat filters are
// AND-combined; an attribute may reach one hop through a relation with a
// dotted path ("company_id.name[contains]").
//
// Filter carries a nested filter-group tree (AND/OR groups, the same wire
// dialect as visible_when and List.filters). It is sent as the data-service's
// `_filter` JSON query param and composes with Filters: the server ANDs the
// tree with any flat params. Element values are strings (pipe-joined for
// in / not_in / contains_all), and fields may use the same dotted relation-hop paths.
//
// Example:
//
//	ListRecordsOptions{
//	    Page: 0, PageSize: 50, Sort: "created_at:desc",
//	    Filters: map[string]any{
//	        "name[contains]": "alice",
//	        "age[gte]":       21,
//	    },
//	    Filter: &common.FilterGroup{
//	        LogicalOperator: common.LogicalOperatorOr,
//	        Elements: []common.FilterElement{
//	            {Field: "stage", Operator: common.ComparisonOperatorEquals, Value: "won"},
//	            {Field: "company_id.name", Operator: common.ComparisonOperatorContains, Value: "acme"},
//	        },
//	    },
//	}
type ListRecordsOptions struct {
	Page     int            `query:"page"               json:"page"`
	PageSize int            `query:"page_size"           json:"page_size"`
	Sort     string         `query:"sort,omitempty"     json:"sort,omitempty"`
	Filters  map[string]any `query:",flatten"           json:"filters,omitempty"`
	// Filter is serialized into the `_filter` query param by ListPage — the
	// query encoder itself skips struct fields, hence the query:"-".
	Filter *common.FilterGroup `query:"-"                json:"filter,omitempty"`
}

// BatchTransactionStatus is the per-transaction status returned by batch
// operations.
type BatchTransactionStatus string

const (
	BatchTransactionSuccess BatchTransactionStatus = "success"
	BatchTransactionError   BatchTransactionStatus = "error"
)

// BatchTransactionErr describes a per-transaction error in a batch result.
type BatchTransactionErr struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// BatchUpsertTransaction is one transaction within a batch upsert. The
// client supplies transactionId so it can correlate result rows back to its
// source records.
type BatchUpsertTransaction struct {
	TransactionID string         `json:"transaction_id"`
	Data          map[string]any `json:"data"`
}

// BatchUpsertTransactionResult is one entry in the batch upsert response.
type BatchUpsertTransactionResult struct {
	TransactionID string                 `json:"transaction_id"`
	Status        BatchTransactionStatus `json:"status"`
	Record        datamodel.Record       `json:"record,omitempty"`
	Error         *BatchTransactionErr   `json:"error,omitempty"`
}

// BatchUpsertRecordsResponse is the response shape from batch upsert.
type BatchUpsertRecordsResponse struct {
	Results []BatchUpsertTransactionResult `json:"results"`
}

// Query types are re-exported from go.proteos.ai/model/data/api so the
// wasip1 guest SDK can share the exact JSON shapes without dragging the
// SDK's net/http dep into the wasm build.

type QueryRow = dataapi.QueryRow
type QueryExecuteMeta = dataapi.QueryExecuteMeta
type QueryExecuteResponse = dataapi.QueryExecuteResponse
type QueryValidateMeta = dataapi.QueryValidateMeta
type QueryValidateResponse = dataapi.QueryValidateResponse

// Record duplicates + contact-observation replay are re-exported from
// go.proteos.ai/model/data so callers share the exact wire shapes.

type RecordDuplicate = datamodel.RecordDuplicate
type RecordDuplicateStatus = datamodel.RecordDuplicateStatus
type PublishContactObservationsResponse = dataapi.PublishContactObservationsResponse

// ClaimRecordsRequest is the body of POST /data/v1/records/{entitySlug}/claim.
type ClaimRecordsRequest = dataapi.ClaimRecordsRequest

// ClaimRecordsResponse holds the records a claim took, earliest due first.
type ClaimRecordsResponse = dataapi.ClaimRecordsResponse

// ListRecordDuplicatesOptions filters GET /data/v1/records/{entitySlug}/duplicates:
// RecordId narrows to the pairs one record takes part in (either side);
// Status defaults to open on the server.
type ListRecordDuplicatesOptions struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	RecordId string `query:"record_id,omitempty"`
	Status   string `query:"status,omitempty"`
}

// PublishContactObservationsOptions pages POST /data/v1/records/{entitySlug}/contact-observations.
type PublishContactObservationsOptions struct {
	Page     int `query:"page"`
	PageSize int `query:"page_size"`
}

// Record drafts — proposed record writes awaiting a verdict — are re-exported
// from go.proteos.ai/model/data so callers share the exact wire shapes.

type RecordDraft = datamodel.RecordDraft
type RecordDraftItem = datamodel.RecordDraftItem
type RecordDraftItemResult = datamodel.RecordDraftItemResult
type RecordDraftChange = datamodel.RecordDraftChange
type RecordDraftIntent = datamodel.RecordDraftIntent
type RecordDraftStatus = datamodel.RecordDraftStatus
type CreateRecordDraftRequest = dataapi.CreateRecordDraftRequest
type ApproveRecordDraftRequest = dataapi.ApproveRecordDraftRequest
type RejectRecordDraftRequest = dataapi.RejectRecordDraftRequest
type RecordDraftScope = dataapi.RecordDraftScope
type RecordDraftEvidence = datamodel.RecordDraftEvidence
type RecordDraftCitation = datamodel.RecordDraftCitation
type RecordDraftVerdict = datamodel.RecordDraftVerdict
type RecordDraftItemVerdict = datamodel.RecordDraftItemVerdict
type RecordDraftProposedValue = datamodel.RecordDraftProposedValue

// ProposedValuesOptions narrows GET /data/v1/record-drafts/proposed-values:
// EntitySlug is required; RecordIds (at most 200) narrows to those records —
// values of records a draft would create are returned either way.
// SourceTypes keeps drafts of those source types (not_set: drafts without
// one); EnrichmentRunIds / ResearchRunIds keep drafts those runs proposed.
type ProposedValuesOptions struct {
	EntitySlug       string
	RecordIds        []string
	SourceTypes      []datamodel.RecordDraftSourceType
	EnrichmentRunIds []string
	ResearchRunIds   []string
}

// proposedValuesQuery is ProposedValuesOptions on the wire: every list is
// one comma-separated parameter.
type proposedValuesQuery struct {
	EntitySlug       string `query:"entity_slug"`
	RecordIds        string `query:"record_ids,omitempty"`
	SourceTypes      string `query:"source_types,omitempty"`
	EnrichmentRunIds string `query:"enrichment_run_ids,omitempty"`
	ResearchRunIds   string `query:"research_run_ids,omitempty"`
}

// ListRecordDraftsOptions filters GET /data/v1/record-drafts: Status defaults
// to proposed on the server (the review queue); RecordId narrows to drafts
// whose items name that record.
type ListRecordDraftsOptions struct {
	Page       int    `query:"page"`
	PageSize   int    `query:"page_size"`
	EntitySlug string `query:"entity_slug,omitempty"`
	Status     string `query:"status,omitempty"`
	Intent     string `query:"intent,omitempty"`
	RecordId   string `query:"record_id,omitempty"`
}

// Tenant says whether an org has its data schema. The schema follows the
// creation of the org by an event, so a new org is without one for a moment.
type Tenant struct {
	OrgID         string `json:"org_id"`
	IsProvisioned bool   `json:"is_provisioned"`
}
