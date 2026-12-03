package data

import (
	"context"
	"net/http"
	"strings"

	sdk "go.proteos.ai/sdk"
)

const recordDraftsBasePath = "/data/v1/record-drafts"

// RecordDraftServiceAPI is the contract a RecordDraftService satisfies.
type RecordDraftServiceAPI interface {
	ListPage(ctx context.Context, opts *ListRecordDraftsOptions) (sdk.ListResult[RecordDraft], error)
	Get(ctx context.Context, id string) (RecordDraft, error)
	Create(ctx context.Context, req CreateRecordDraftRequest) (RecordDraft, error)
	Approve(ctx context.Context, id string, req ApproveRecordDraftRequest) (RecordDraft, error)
	Reject(ctx context.Context, id string, req RejectRecordDraftRequest) (RecordDraft, error)
	ProposedValues(ctx context.Context, opts ProposedValuesOptions) ([]RecordDraftProposedValue, error)
}

// RecordDraftService manages record drafts — proposed record writes awaiting
// a verdict — via the data-service. Create needs record-drafts:write; Approve
// additionally needs write (create / update / upsert drafts) or delete
// (delete drafts) on every entity whose items are applied, because the writes
// run as the caller. A draft can hold items of several entities
// (RecordDraftItem.EntitySlug) that reference each other by transaction_id.
// The status is derived server-side from the per-item verdicts and the diff.
type RecordDraftService struct{ c *sdk.Client }

var _ RecordDraftServiceAPI = (*RecordDraftService)(nil)

// ListPage fetches one page of the org's drafts — proposed by default (the
// review queue).
func (s *RecordDraftService) ListPage(ctx context.Context, opts *ListRecordDraftsOptions) (sdk.ListResult[RecordDraft], error) {
	var out sdk.ListResult[RecordDraft]
	err := s.c.DoWithQuery(ctx, http.MethodGet, recordDraftsBasePath, opts, nil, &out)
	return out, err
}

// Get returns a single draft.
func (s *RecordDraftService) Get(ctx context.Context, id string) (RecordDraft, error) {
	var out RecordDraft
	err := s.c.Do(ctx, http.MethodGet, recordDraftsBasePath+"/"+id, nil, &out)
	return out, err
}

// Create proposes a write — nothing is written until the draft is approved.
// EntitySlug may be left out when every item carries its own. A relation
// value of the form {"transaction_id": "<another item>"} points at the record
// that item will have; parents are written first on approve.
func (s *RecordDraftService) Create(ctx context.Context, req CreateRecordDraftRequest) (RecordDraft, error) {
	var out RecordDraft
	err := s.c.Do(ctx, http.MethodPost, recordDraftsBasePath, req, &out)
	return out, err
}

// Approve applies the draft as the caller. An empty request applies it as
// proposed; Items carries the reviewer's edited proposal; TransactionIds and
// Attributes apply only that part and leave the rest proposed. Always
// answers the draft: a terminal status once every item has a verdict, else
// still proposed with Verdicts (what is decided) and per-item Results (what
// failed, to fix and re-approve). 409 record_draft_not_proposed once
// resolved; 409 record_draft_already_decided when the scope holds nothing
// undecided.
func (s *RecordDraftService) Approve(ctx context.Context, id string, req ApproveRecordDraftRequest) (RecordDraft, error) {
	var out RecordDraft
	err := s.c.Do(ctx, http.MethodPost, recordDraftsBasePath+"/"+id+"/approve", req, &out)
	return out, err
}

// Reject declines the draft, or the part TransactionIds and Attributes name,
// without applying it. 409 record_draft_not_proposed once resolved.
func (s *RecordDraftService) Reject(ctx context.Context, id string, req RejectRecordDraftRequest) (RecordDraft, error) {
	var out RecordDraft
	err := s.c.Do(ctx, http.MethodPost, recordDraftsBasePath+"/"+id+"/reject", req, &out)
	return out, err
}

// ProposedValues returns what proposed drafts would still write to records of
// one entity, flat: one row per value, with the record's current value and
// the proposer's evidence. It needs read on the entity; records and
// attributes the caller may not read are left out.
func (s *RecordDraftService) ProposedValues(ctx context.Context, opts ProposedValuesOptions) ([]RecordDraftProposedValue, error) {
	var out struct {
		Data []RecordDraftProposedValue `json:"data"`
	}
	sourceTypes := make([]string, 0, len(opts.SourceTypes))
	for _, sourceType := range opts.SourceTypes {
		sourceTypes = append(sourceTypes, string(sourceType))
	}
	query := proposedValuesQuery{EntitySlug: opts.EntitySlug, RecordIds: strings.Join(opts.RecordIds, ","),
		SourceTypes: strings.Join(sourceTypes, ","), EnrichmentRunIds: strings.Join(opts.EnrichmentRunIds, ","),
		ResearchRunIds: strings.Join(opts.ResearchRunIds, ",")}
	err := s.c.DoWithQuery(ctx, http.MethodGet, recordDraftsBasePath+"/proposed-values", &query, nil, &out)
	return out.Data, err
}
