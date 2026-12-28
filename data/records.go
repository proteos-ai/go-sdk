package data

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"

	datamodel "go.proteos.ai/model/data"
	sdk "go.proteos.ai/sdk"
	"go.proteos.ai/sdk/internal/httpx"
)

const (
	recordsBasePath      = "/data/v1/records"
	batchRecordsBasePath = "/data/v1/batch/records"
)

// RecordServiceAPI is the contract a RecordService satisfies.
type RecordServiceAPI interface {
	List(entitySlug string, opts *ListRecordsOptions) *sdk.PageIterator[datamodel.Record, ListRecordsOptions]
	ListPage(ctx context.Context, entitySlug string, opts *ListRecordsOptions) (sdk.ListResult[datamodel.Record], error)
	Get(ctx context.Context, entitySlug, id string) (datamodel.Record, error)
	Create(ctx context.Context, entitySlug string, data datamodel.Record) (datamodel.Record, error)
	Update(ctx context.Context, entitySlug, id string, data datamodel.Record) (datamodel.Record, error)
	UpdateIfUnchanged(ctx context.Context, entitySlug string, read, data datamodel.Record) (datamodel.Record, error)
	Delete(ctx context.Context, entitySlug, id string) error
	BatchUpsert(ctx context.Context, entitySlug string, txns []BatchUpsertTransaction) (BatchUpsertRecordsResponse, error)
	ListDuplicatesPage(ctx context.Context, entitySlug string, opts *ListRecordDuplicatesOptions) (sdk.ListResult[RecordDuplicate], error)
	DismissDuplicate(ctx context.Context, entitySlug, id string) (RecordDuplicate, error)
	PublishContactObservations(ctx context.Context, entitySlug string, opts *PublishContactObservationsOptions) (PublishContactObservationsResponse, error)
	Claim(ctx context.Context, entitySlug string, req ClaimRecordsRequest) ([]datamodel.Record, error)
}

// RecordService manages records (per-entity rows) via the data-service.
type RecordService struct{ c *sdk.Client }

var _ RecordServiceAPI = (*RecordService)(nil)

// List returns a PageIterator over records for the given entity.
func (s *RecordService) List(entitySlug string, opts *ListRecordsOptions) *sdk.PageIterator[datamodel.Record, ListRecordsOptions] {
	o := ListRecordsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListRecordsOptions) (sdk.ListResult[datamodel.Record], error) {
		in.Page = page
		return s.ListPage(ctx, entitySlug, &in)
	}, o)
}

// ListPage fetches a single page of records for the given entity.
func (s *RecordService) ListPage(ctx context.Context, entitySlug string, opts *ListRecordsOptions) (sdk.ListResult[datamodel.Record], error) {
	var out sdk.ListResult[datamodel.Record]
	opts, err := withEncodedFilter(opts)
	if err != nil {
		return out, err
	}
	err = s.c.DoWithQuery(ctx, http.MethodGet, recordsBasePath+"/"+entitySlug, opts, nil, &out)
	return out, err
}

// withEncodedFilter folds a nested Filter tree into the flat Filters map as
// the `_filter` JSON param (the query encoder only emits primitives). The
// input options are never mutated — callers may reuse them across pages.
func withEncodedFilter(opts *ListRecordsOptions) (*ListRecordsOptions, error) {
	if opts == nil || opts.Filter == nil {
		return opts, nil
	}
	encoded, err := json.Marshal(opts.Filter)
	if err != nil {
		return nil, err
	}
	out := *opts
	out.Filter = nil
	out.Filters = make(map[string]any, len(opts.Filters)+1)
	maps.Copy(out.Filters, opts.Filters)
	out.Filters["_filter"] = string(encoded)
	return &out, nil
}

// Get returns a single record.
func (s *RecordService) Get(ctx context.Context, entitySlug, id string) (datamodel.Record, error) {
	var out datamodel.Record
	err := s.c.Do(ctx, http.MethodGet, recordsBasePath+"/"+entitySlug+"/"+id, nil, &out)
	return out, err
}

// Create posts a new record.
func (s *RecordService) Create(ctx context.Context, entitySlug string, data datamodel.Record) (datamodel.Record, error) {
	var out datamodel.Record
	err := s.c.Do(ctx, http.MethodPost, recordsBasePath+"/"+entitySlug, data, &out)
	return out, err
}

// Update patches a record.
func (s *RecordService) Update(ctx context.Context, entitySlug, id string, data datamodel.Record) (datamodel.Record, error) {
	var out datamodel.Record
	err := s.c.Do(ctx, http.MethodPatch, recordsBasePath+"/"+entitySlug+"/"+id, data, &out)
	return out, err
}

// UpdateIfUnchanged patches the record `read` only while it is still the
// version the caller read: nobody has written it since. A record that changed
// in between is left alone and the call fails with HTTP 412
// (sdk.IsPreconditionFailed); read it again and decide again.
//
// `read` is the record as it came from Get, List, a hook envelope or an event.
// Its id says which record, and its updated_at names the version, sent as the
// If-Match ETag.
func (s *RecordService) UpdateIfUnchanged(ctx context.Context, entitySlug string, read, data datamodel.Record) (datamodel.Record, error) {
	id, _ := read["id"].(string)
	etag, ok := datamodel.RecordETag(read)
	if id == "" || !ok {
		return nil, fmt.Errorf("data: UpdateIfUnchanged needs the record as it was read, with its id and updated_at")
	}
	var out datamodel.Record
	err := s.c.Do(ctx, http.MethodPatch, recordsBasePath+"/"+entitySlug+"/"+id, data, &out, httpx.WithRequestHeader("If-Match", etag))
	return out, err
}

// Delete removes a record.
func (s *RecordService) Delete(ctx context.Context, entitySlug, id string) error {
	return s.c.Do(ctx, http.MethodDelete, recordsBasePath+"/"+entitySlug+"/"+id, nil, nil)
}

// BatchUpsert posts a batch of upsert transactions; each transaction
// succeeds or fails independently and is reported per-row in the response.
func (s *RecordService) BatchUpsert(ctx context.Context, entitySlug string, txns []BatchUpsertTransaction) (BatchUpsertRecordsResponse, error) {
	var out BatchUpsertRecordsResponse
	err := s.c.Do(ctx, http.MethodPost, batchRecordsBasePath+"/"+entitySlug+"/upsert", txns, &out)
	return out, err
}

// ListDuplicatesPage fetches one page of an entity's record duplicates —
// "these two records may be the same thing" pairs (primary = the record to
// keep, secondary = the newcomer), open by default.
func (s *RecordService) ListDuplicatesPage(ctx context.Context, entitySlug string, opts *ListRecordDuplicatesOptions) (sdk.ListResult[RecordDuplicate], error) {
	var out sdk.ListResult[RecordDuplicate]
	err := s.c.DoWithQuery(ctx, http.MethodGet, recordsBasePath+"/"+entitySlug+"/duplicates", opts, nil, &out)
	return out, err
}

// DismissDuplicate closes a pair as "not a duplicate".
func (s *RecordService) DismissDuplicate(ctx context.Context, entitySlug, id string) (RecordDuplicate, error) {
	var out RecordDuplicate
	err := s.c.Do(ctx, http.MethodPost, recordsBasePath+"/"+entitySlug+"/duplicates/"+id+"/dismiss", nil, &out)
	return out, err
}

// PublishContactObservations replays ONE page of the entity's records as
// record_contact_observation.created events — the backfill after an
// attribute became contact-address. Loop until page >= pages_total.
func (s *RecordService) PublishContactObservations(ctx context.Context, entitySlug string, opts *PublishContactObservationsOptions) (PublishContactObservationsResponse, error) {
	var out PublishContactObservationsResponse
	err := s.c.DoWithQuery(ctx, http.MethodPost, recordsBasePath+"/"+entitySlug+"/contact-observations", opts, nil, &out)
	return out, err
}

// Claim takes records whose time has come, so that no other caller takes them
// too: up to req.Limit records whose req.Due attribute is not later than now
// and whose req.Lease attribute is empty or not later than now. Each gets its
// lease set to now plus req.LeaseSeconds and comes back as stored, earliest
// due first. The result is empty when nothing is due and free.
//
// The claim runs no hook and publishes no event. A worker that finishes a
// record moves or clears its due time, with UpdateIfUnchanged on the record
// as returned here: if the lease ran out and another worker took the record,
// that write fails with IsPreconditionFailed instead of overwriting its work.
// A worker that dies needs no cleanup; its lease runs out.
func (s *RecordService) Claim(ctx context.Context, entitySlug string, req ClaimRecordsRequest) ([]datamodel.Record, error) {
	var out ClaimRecordsResponse
	err := s.c.Do(ctx, http.MethodPost, recordsBasePath+"/"+entitySlug+"/claim", req, &out)
	return out.Data, err
}
