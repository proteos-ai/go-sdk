package data_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
	datamodel "go.proteos.ai/model/data"
	dataapi "go.proteos.ai/model/data/api"
	sdk "go.proteos.ai/sdk"
	"go.proteos.ai/sdk/data"
)

const proposedDraftJSON = `{"id":"d1","org_id":"o1","entity_slug":"customer","intent":"update","status":"proposed","summary":"Rename Alice","items":[{"transaction_id":"1","id":"r1","data":{"name":"Alicia"}}],"created_at":"2026-11-06T00:00:00Z","created_by":{"type":"user","id":"u1"},"updated_at":"2026-11-06T00:00:00Z","updated_by":{"type":"user","id":"u1"}}`

func TestRecordDraftService_ListPage_Query(t *testing.T) {
	var seenPath string
	var seenQuery url.Values
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		seenPath = r.URL.Path
		seenQuery = r.URL.Query()
		_, _ = w.Write([]byte(`{"meta":{"page":0,"page_size":20,"items_total":1,"pages_total":1},"data":[` + proposedDraftJSON + `]}`))
	})
	got, err := d.RecordDrafts.ListPage(context.Background(), &data.ListRecordDraftsOptions{
		PageSize:   20,
		EntitySlug: "customer",
		Status:     "proposed",
		Intent:     "update",
		RecordId:   "r1",
	})
	require.NoError(t, err)
	require.Equal(t, "/data/v1/record-drafts", seenPath)
	require.Equal(t, "20", seenQuery.Get("page_size"))
	require.Equal(t, "customer", seenQuery.Get("entity_slug"))
	require.Equal(t, "proposed", seenQuery.Get("status"))
	require.Equal(t, "update", seenQuery.Get("intent"))
	require.Equal(t, "r1", seenQuery.Get("record_id"))
	require.Len(t, got.Data, 1)
	require.Equal(t, datamodel.RecordDraftStatusProposed, got.Data[0].Status)
	require.Equal(t, datamodel.RecordDraftIntentUpdate, got.Data[0].Intent)
	require.Equal(t, "Alicia", got.Data[0].Items[0].Data["name"])
}

func TestRecordDraftService_ListPage_OmitsEmptyFilters(t *testing.T) {
	var seenQuery url.Values
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		seenQuery = r.URL.Query()
		_, _ = w.Write([]byte(`{"meta":{"page":0,"page_size":100,"items_total":0,"pages_total":0},"data":[]}`))
	})
	_, err := d.RecordDrafts.ListPage(context.Background(), &data.ListRecordDraftsOptions{PageSize: 100})
	require.NoError(t, err)
	require.Equal(t, "100", seenQuery.Get("page_size"))
	for _, key := range []string{"entity_slug", "status", "intent", "record_id"} {
		_, present := seenQuery[key]
		require.False(t, present, "query param %q must be omitted when empty", key)
	}
}

func TestRecordDraftService_Get(t *testing.T) {
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/data/v1/record-drafts/d1", r.URL.Path)
		_, _ = w.Write([]byte(proposedDraftJSON))
	})
	got, err := d.RecordDrafts.Get(context.Background(), "d1")
	require.NoError(t, err)
	require.Equal(t, "d1", got.Id)
	require.Equal(t, "customer", got.EntitySlug)
	require.Equal(t, "Rename Alice", got.Summary)
}

func TestRecordDraftService_Get_NotFound(t *testing.T) {
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"record_draft_not_found","message":"missing"}`))
	})
	_, err := d.RecordDrafts.Get(context.Background(), "missing")
	require.True(t, sdk.IsNotFound(err))
}

func TestRecordDraftService_Create_PostsBody(t *testing.T) {
	var seen dataapi.CreateRecordDraftRequest
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/data/v1/record-drafts", r.URL.Path)
		raw, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(raw, &seen))
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(proposedDraftJSON))
	})
	got, err := d.RecordDrafts.Create(context.Background(), data.CreateRecordDraftRequest{
		EntitySlug: "customer",
		Intent:     datamodel.RecordDraftIntentUpdate,
		Items:      []data.RecordDraftItem{{Id: "r1", Data: map[string]any{"name": "Alicia"}}},
		Summary:    "Rename Alice",
		Source:     map[string]any{"agent_key": "crm-assistant"},
	})
	require.NoError(t, err)
	require.Equal(t, "d1", got.Id)
	require.Equal(t, "customer", seen.EntitySlug)
	require.Equal(t, datamodel.RecordDraftIntentUpdate, seen.Intent)
	require.Len(t, seen.Items, 1)
	require.Equal(t, "r1", seen.Items[0].Id)
	require.Equal(t, "Alicia", seen.Items[0].Data["name"])
	require.Equal(t, "Rename Alice", seen.Summary)
	require.Equal(t, "crm-assistant", seen.Source["agent_key"])
}

func TestRecordDraftService_Approve_AsProposed(t *testing.T) {
	var seenBody []byte
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/data/v1/record-drafts/d1/approve", r.URL.Path)
		seenBody, _ = io.ReadAll(r.Body)
		_, _ = w.Write([]byte(`{"id":"d1","status":"approved","items":[],"results":[{"transaction_id":"1","status":"success","record_id":"r1"}]}`))
	})
	got, err := d.RecordDrafts.Approve(context.Background(), "d1", data.ApproveRecordDraftRequest{})
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(seenBody))
	require.Equal(t, datamodel.RecordDraftStatusApproved, got.Status)
	require.Equal(t, datamodel.RecordDraftItemResultStatusSuccess, got.Results[0].Status)
	require.Equal(t, "r1", got.Results[0].RecordId)
}

func TestRecordDraftService_Approve_WithItems(t *testing.T) {
	var seen dataapi.ApproveRecordDraftRequest
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/data/v1/record-drafts/d1/approve", r.URL.Path)
		raw, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(raw, &seen))
		_, _ = w.Write([]byte(`{"id":"d1","status":"approved_with_changes","items":[],"changes":[{"transaction_id":"1","kind":"attribute_changed","attribute":"name","current":"Alice","proposed":"Alicia","applied":"Alicia Smith"}]}`))
	})
	got, err := d.RecordDrafts.Approve(context.Background(), "d1", data.ApproveRecordDraftRequest{
		Items: []data.RecordDraftItem{{TransactionId: "1", Id: "r1", Data: map[string]any{"name": "Alicia Smith"}}},
	})
	require.NoError(t, err)
	require.Len(t, seen.Items, 1)
	require.Equal(t, "1", seen.Items[0].TransactionId)
	require.Equal(t, "Alicia Smith", seen.Items[0].Data["name"])
	require.Equal(t, datamodel.RecordDraftStatusApprovedWithChanges, got.Status)
	require.Len(t, got.Changes, 1)
	require.Equal(t, datamodel.RecordDraftChangeAttributeChanged, got.Changes[0].Kind)
	require.Equal(t, "Alice", got.Changes[0].Current)
	require.Equal(t, "Alicia Smith", got.Changes[0].Applied)
}

func TestRecordDraftService_Approve_Conflict(t *testing.T) {
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"code":"record_draft_not_proposed","message":"already resolved"}`))
	})
	_, err := d.RecordDrafts.Approve(context.Background(), "d1", data.ApproveRecordDraftRequest{})
	require.True(t, sdk.IsConflict(err))
}

func TestRecordDraftService_Reject_PostsReason(t *testing.T) {
	var seen dataapi.RejectRecordDraftRequest
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/data/v1/record-drafts/d1/reject", r.URL.Path)
		raw, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(raw, &seen))
		_, _ = w.Write([]byte(`{"id":"d1","status":"rejected","items":[],"reason":"wrong customer"}`))
	})
	got, err := d.RecordDrafts.Reject(context.Background(), "d1", data.RejectRecordDraftRequest{Reason: "wrong customer"})
	require.NoError(t, err)
	require.Equal(t, "wrong customer", seen.Reason)
	require.Equal(t, datamodel.RecordDraftStatusRejected, got.Status)
	require.NotNil(t, got.Reason)
	require.Equal(t, "wrong customer", *got.Reason)
}

func TestRecordDraftService_Approve_ScopeAndReferencesOnTheWire(t *testing.T) {
	var body map[string]any
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/data/v1/record-drafts/d1/approve", r.URL.Path)
		raw, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(raw, &body))
		_, _ = w.Write([]byte(`{"id":"d1","entity_slug":"contact","entity_slugs":["account","contact"],"status":"proposed","items":[{"transaction_id":"2","entity_slug":"contact","id":"r1","data":{"account":{"transaction_id":"1"}},"evidence":{"account":{"label":"Imprint","confidence":0.7}}}],"verdicts":[{"transaction_id":"2","attributes":{"title":"accepted"}}]}`))
	})
	got, err := d.RecordDrafts.Approve(context.Background(), "d1", data.ApproveRecordDraftRequest{
		RecordDraftScope: data.RecordDraftScope{TransactionIds: []string{"2"}, Attributes: []string{"title"}},
	})
	require.NoError(t, err)
	// The scope is flat on the request, next to items — not nested.
	require.Equal(t, []any{"2"}, body["transaction_ids"])
	require.Equal(t, []any{"title"}, body["attributes"])
	require.NotContains(t, body, "items")
	require.Equal(t, []string{"account", "contact"}, got.EntitySlugs)
	require.Equal(t, "contact", got.Items[0].EntitySlug)
	require.Equal(t, "Imprint", got.Items[0].Evidence["account"].Label)
	require.Equal(t, datamodel.RecordDraftVerdictAccepted, got.Verdicts[0].Attributes["title"])
}

func TestRecordDraftService_ProposedValues(t *testing.T) {
	var seenQuery url.Values
	_, d := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/data/v1/record-drafts/proposed-values", r.URL.Path)
		seenQuery = r.URL.Query()
		_, _ = w.Write([]byte(`{"data":[{"record_id":"r1","attribute":"title","current":"Engineer","proposed":"CTO","evidence":{"label":"LinkedIn"},"record_draft_id":"d1","transaction_id":"1","created_at":"2026-11-28T10:00:00Z"},{"attribute":"name","current":null,"proposed":"Jane","record_draft_id":"d2","transaction_id":"2","created_at":"2026-11-28T11:00:00Z"}]}`))
	})
	got, err := d.RecordDrafts.ProposedValues(context.Background(), data.ProposedValuesOptions{EntitySlug: "contact", RecordIds: []string{"r1", "r2"}})
	require.NoError(t, err)
	require.Equal(t, "contact", seenQuery.Get("entity_slug"))
	require.Equal(t, "r1,r2", seenQuery.Get("record_ids"))
	require.Len(t, got, 2)
	require.Equal(t, "CTO", got[0].Proposed)
	require.Equal(t, "LinkedIn", got[0].Evidence.Label)
	require.Empty(t, got[1].RecordId, "a value of a record the draft would create has no record_id")
	require.False(t, seenQuery.Has("source_types"), "no filter, no parameter")

	_, err = d.RecordDrafts.ProposedValues(context.Background(), data.ProposedValuesOptions{EntitySlug: "contact",
		SourceTypes:    []datamodel.RecordDraftSourceType{datamodel.RecordDraftSourceTypeResearchRun, datamodel.RecordDraftSourceTypeNotSet},
		ResearchRunIds: []string{"rr-1", "rr-2"}})
	require.NoError(t, err)
	require.Equal(t, "research_run,not_set", seenQuery.Get("source_types"))
	require.Equal(t, "rr-1,rr-2", seenQuery.Get("research_run_ids"))
	require.False(t, seenQuery.Has("enrichment_run_ids"))
}
