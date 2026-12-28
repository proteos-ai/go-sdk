package enrichment_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	sdk "go.proteos.ai/sdk"
	"go.proteos.ai/sdk/enrichment"
)

// call is one request the test server received.
type call struct {
	Method string
	Path   string
	Body   string
}

// newClient starts a test server that answers every request with the given
// status and body, and returns a client pointed at it and the calls it got.
func newClient(t *testing.T, status int, body string) (*enrichment.Client, *[]call) {
	t.Helper()
	calls := &[]call{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		received, err := io.ReadAll(request.Body)
		require.NoError(t, err)
		path := request.URL.Path
		if request.URL.RawQuery != "" {
			path += "?" + request.URL.RawQuery
		}
		*calls = append(*calls, call{Method: request.Method, Path: path, Body: string(received)})
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(status)
		_, _ = writer.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	client, err := sdk.NewClient(sdk.WithBaseURL(server.URL), sdk.WithToken("t"))
	require.NoError(t, err)
	return enrichment.New(client), calls
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	require.NoError(t, err)
	return content
}

// The fixtures are enrichment-service's own response types with every member
// set. A member the SDK's type does not know fails the strict decode, so the
// two cannot drift apart without this test saying so.
func TestTypesHoldEveryMemberTheServiceSends(t *testing.T) {
	shapes := map[string]any{
		"enrich-response":       &enrichment.EnrichResponse{},
		"run-response":          &enrichment.RunResponse{},
		"run":                   &enrichment.Run{},
		"runs":                  &enrichment.RunList{},
		"items":                 &struct{ Data []enrichment.Item }{},
		"item-attempts":         &enrichment.ItemAttempts{},
		"mapping":               &enrichment.Mapping{},
		"entry":                 &enrichment.Entry{},
		"waterfall":             &enrichment.Waterfall{},
		"waterfalls":            &struct{ Data []enrichment.Waterfall }{},
		"enrichment-types":      &enrichment.EnrichmentTypes{},
		"providers":             &struct{ Data []enrichment.Provider }{},
		"enrichment-connection": &enrichment.EnrichmentConnection{},
		"provenance":            &enrichment.Provenance{},
		"research-definition":   &enrichment.ResearchDefinition{},
		"research-definitions": &struct {
			Data []enrichment.ResearchDefinition
		}{},
		"research-run":     &enrichment.ResearchRun{},
		"research-runs":    &enrichment.ResearchRunList{},
		"research-results": &struct{ Data []enrichment.ResearchResult }{},
		"signals":          &enrichment.SignalList{},
		"signal-mapping":   &enrichment.SignalMapping{},
		"signal-mappings":  &struct{ Data []enrichment.SignalMapping }{},
		"signal-monitor":   &enrichment.SignalMonitor{},
		"signal-monitors":  &struct{ Data []enrichment.SignalMonitor }{},
		"enrichment-connections": &struct {
			Data []enrichment.EnrichmentConnection
		}{},
	}
	for name, shape := range shapes {
		t.Run(name, func(t *testing.T) {
			decoder := json.NewDecoder(bytes.NewReader(fixture(t, name)))
			decoder.DisallowUnknownFields()
			require.NoError(t, decoder.Decode(shape))
		})
	}
}

func TestEnrich_SendsNamesAsStringsAndDefinitionsAsObjects(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "enrich-response")))

	response, err := client.Enrich.Enrich(t.Context(), enrichment.EnrichRequest{
		EntitySlug: "contact", RecordId: "ada",
		Attributes: append(enrichment.Named("email"),
			enrichment.Inline(enrichment.Attribute{Name: "title", Type: "string", EnrichmentType: "person_profile", Path: "title"})...),
	})
	require.NoError(t, err)

	require.Equal(t, []call{{Method: http.MethodPost, Path: "/enrichment/v1/enrich", Body: `{"entity_slug":"contact","record_id":"ada",` +
		`"attributes":["email",{"name":"title","type":"string","enrichment_type":"person_profile","path":"title"}]}`}}, *calls)
	require.True(t, response.Results["k"].IsReused)
	require.Equal(t, 1, response.Results["k"].Step.StepIndex)
}

func TestRuns_UseTheRunsPaths(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "items")))

	items, err := client.Runs.ListItems(t.Context(), "run/1")
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "x", items[0].RecordDraftId)
	_, err = client.Runs.Create(t.Context(), enrichment.CreateRunRequest{EntitySlug: "contact", RecordIds: []string{"ada"}, WaitSeconds: 20})
	require.NoError(t, err)
	_, err = client.Runs.Get(t.Context(), "run-1")
	require.NoError(t, err)
	_, err = client.Runs.Cancel(t.Context(), "run-1")
	require.NoError(t, err)
	_, err = client.Runs.ListItemAttempts(t.Context(), "item-1")
	require.NoError(t, err)

	require.Equal(t, []call{
		{Method: http.MethodGet, Path: "/enrichment/v1/enrichment-runs/run/1/items"},
		{Method: http.MethodPost, Path: "/enrichment/v1/enrichment-runs", Body: `{"entity_slug":"contact","record_ids":["ada"],"wait_seconds":20}`},
		{Method: http.MethodGet, Path: "/enrichment/v1/enrichment-runs/run-1"},
		{Method: http.MethodPost, Path: "/enrichment/v1/enrichment-runs/run-1/cancel"},
		{Method: http.MethodGet, Path: "/enrichment/v1/enrichment-items/item-1/attempts"},
	}, *calls)
}

func TestRuns_ListItemAttemptsReturnsTheAttemptsAndHowTheStepsEnded(t *testing.T) {
	client, _ := newClient(t, http.StatusOK, string(fixture(t, "item-attempts")))

	attempts, err := client.Runs.ListItemAttempts(t.Context(), "item-1")
	require.NoError(t, err)

	require.Len(t, attempts.Data, 1)
	require.Equal(t, "x", attempts.Data[0].WaterfallId)
	require.Len(t, attempts.StepResults, 1)
	step := attempts.StepResults[0]
	require.True(t, step.IsValidation)
	require.Equal(t, 1, *step.CheckedStepIndex)
	require.True(t, step.IsReused)
	require.Equal(t, "x", step.Verifications["k"].Verdict)
}

func TestRuns_ListSendsItsFiltersAndPagingAsTheQuery(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "runs")))

	page, err := client.Runs.List(t.Context(), enrichment.ListRunsQuery{
		Kind: enrichment.RunKindBatch, Status: enrichment.RunStatusCompleted, EntitySlug: "sales contact", Page: 2, PageSize: 50})
	require.NoError(t, err)
	_, err = client.Runs.List(t.Context(), enrichment.ListRunsQuery{})
	require.NoError(t, err)

	require.Equal(t, []call{
		{Method: http.MethodGet, Path: "/enrichment/v1/enrichment-runs?entity_slug=sales+contact&kind=batch&page=2&page_size=50&status=completed"},
		{Method: http.MethodGet, Path: "/enrichment/v1/enrichment-runs"},
	}, *calls)
	require.Equal(t, 1, page.Meta.ItemsTotal)
	require.Len(t, page.Data, 1)
	require.Equal(t, "x", page.Data[0].Id)
}

func TestRuns_ProvenanceNamesTheRecordInTheQuery(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "provenance")))

	provenance, err := client.Runs.Provenance(t.Context(), "sales contact", "ada/1")
	require.NoError(t, err)

	require.Equal(t, []call{{Method: http.MethodGet, Path: "/enrichment/v1/provenance?entity_slug=sales+contact&record_id=ada%2F1"}}, *calls)
	require.Equal(t, "x", provenance.Provenance["k"].RecordDraftId)
	require.Equal(t, "x", provenance.Provenance["k"].Step.Provider)
	require.False(t, provenance.Provenance["k"].EnrichedAt.IsZero())
}

func TestMappings_WriteOneEntryOrTheWholeMapping(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "mapping")))

	mapping, err := client.Mappings.Get(t.Context(), "contact")
	require.NoError(t, err)
	require.True(t, mapping.Enrichment["k"].Orphaned)
	_, err = client.Mappings.Replace(t.Context(), "contact", enrichment.ReplaceMappingRequest{
		Enrichment: map[string]enrichment.Entry{"name": {Block: enrichment.Block{Input: "full_name"}}}, UpdatedAt: &mapping.UpdatedAt})
	require.NoError(t, err)
	_, err = client.Mappings.SetEntry(t.Context(), "contact", "email", enrichment.Block{
		EnrichmentType: "work_email", Triggers: []string{enrichment.TriggerOnCreate}, Apply: enrichment.ApplyFillEmpty})
	require.NoError(t, err)
	_, err = client.Mappings.GetEntry(t.Context(), "contact", "email")
	require.NoError(t, err)
	require.NoError(t, client.Mappings.DeleteEntry(t.Context(), "contact", "email"))

	require.Equal(t, []call{
		{Method: http.MethodGet, Path: "/enrichment/v1/mappings/contact"},
		{Method: http.MethodPut, Path: "/enrichment/v1/mappings/contact",
			Body: `{"enrichment":{"name":{"input":"full_name"}},"updated_at":"2026-11-28T12:00:00Z"}`},
		{Method: http.MethodPut, Path: "/enrichment/v1/mappings/contact/attributes/email",
			Body: `{"enrichment_type":"work_email","triggers":["on_create"],"apply":"fill_empty"}`},
		{Method: http.MethodGet, Path: "/enrichment/v1/mappings/contact/attributes/email"},
		{Method: http.MethodDelete, Path: "/enrichment/v1/mappings/contact/attributes/email"},
	}, *calls)
}

func TestWaterfalls_APatchSendsOnlyWhatItNames(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "waterfalls")))
	name, isDefault := "Icypeas only", false

	waterfalls, err := client.Waterfalls.List(t.Context())
	require.NoError(t, err)
	require.Len(t, waterfalls, 1)
	_, err = client.Waterfalls.Patch(t.Context(), "w-1", enrichment.PatchWaterfallRequest{Name: &name, IsDefault: &isDefault})
	require.NoError(t, err)
	_, err = client.Waterfalls.Patch(t.Context(), "w-1", enrichment.PatchWaterfallRequest{
		ClearValidation: true, Validation: &enrichment.WaterfallValidation{EnrichmentType: "email_verification"}})
	require.NoError(t, err)
	_, err = client.Waterfalls.Patch(t.Context(), "w-1", enrichment.PatchWaterfallRequest{
		Validation: &enrichment.WaterfallValidation{EnrichmentType: "email_verification"}})
	require.NoError(t, err)
	_, err = client.Waterfalls.Create(t.Context(), enrichment.CreateWaterfallRequest{Name: "ours", EnrichmentType: "work_email",
		Steps: []enrichment.WaterfallStep{{Kind: "provider", Provider: "icypeas"}}, IsDefault: true})
	require.NoError(t, err)
	_, err = client.Waterfalls.Get(t.Context(), "w-1")
	require.NoError(t, err)
	require.NoError(t, client.Waterfalls.Delete(t.Context(), "w-1"))

	require.Equal(t, []call{
		{Method: http.MethodGet, Path: "/enrichment/v1/waterfalls"},
		{Method: http.MethodPatch, Path: "/enrichment/v1/waterfalls/w-1", Body: `{"is_default":false,"name":"Icypeas only"}`},
		{Method: http.MethodPatch, Path: "/enrichment/v1/waterfalls/w-1", Body: `{"validation":null}`},
		{Method: http.MethodPatch, Path: "/enrichment/v1/waterfalls/w-1", Body: `{"validation":{"enrichment_type":"email_verification"}}`},
		{Method: http.MethodPost, Path: "/enrichment/v1/waterfalls",
			Body: `{"name":"ours","enrichment_type":"work_email","steps":[{"kind":"provider","provider":"icypeas"}],"is_default":true}`},
		{Method: http.MethodGet, Path: "/enrichment/v1/waterfalls/w-1"},
		{Method: http.MethodDelete, Path: "/enrichment/v1/waterfalls/w-1"},
	}, *calls)
}

func TestConnections_BindTheOrgsOwnConnectionToARoutine(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "enrichment-connections")))
	inactive := enrichment.ConnectionStatusInactive

	connections, err := client.Connections.List(t.Context())
	require.NoError(t, err)
	require.Len(t, connections, 1)
	require.Equal(t, "x", connections[0].Config.OutputMapping["k"])
	_, err = client.Connections.Create(t.Context(), enrichment.CreateEnrichmentConnectionRequest{
		Name: "Our Clay", ConnectionId: "conn-1", Config: enrichment.EnrichmentConnectionConfig{RoutineId: "function:t_1",
			InputMapping:  map[string]string{"company_domain": "domain"},
			OutputMapping: map[string]string{enrichment.OutputKeyValue: "email"}}})
	require.NoError(t, err)
	_, err = client.Connections.Patch(t.Context(), "ec/1", enrichment.PatchEnrichmentConnectionRequest{Status: &inactive})
	require.NoError(t, err)
	_, err = client.Connections.Get(t.Context(), "ec-1")
	require.NoError(t, err)
	require.NoError(t, client.Connections.Delete(t.Context(), "ec-1"))

	require.Equal(t, []call{
		{Method: http.MethodGet, Path: "/enrichment/v1/enrichment-connections"},
		{Method: http.MethodPost, Path: "/enrichment/v1/enrichment-connections",
			Body: `{"name":"Our Clay","connection_id":"conn-1","config":{"routine_id":"function:t_1",` +
				`"input_mapping":{"company_domain":"domain"},"output_mapping":{"value":"email"}}}`},
		{Method: http.MethodPatch, Path: "/enrichment/v1/enrichment-connections/ec/1", Body: `{"status":"inactive"}`},
		{Method: http.MethodGet, Path: "/enrichment/v1/enrichment-connections/ec-1"},
		{Method: http.MethodDelete, Path: "/enrichment/v1/enrichment-connections/ec-1"},
	}, *calls)
}

func TestResearch_UsesTheResearchPaths(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "research-results")))
	inactive := enrichment.ResearchDefinitionStatusInactive
	noTriggers := []string{}

	results, err := client.Research.ListResults(t.Context(), "run/1")
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.Equal(t, "x", results[0].Evidence["k"].Citations[0].Url)
	_, err = client.Research.CreateDefinition(t.Context(), enrichment.CreateResearchDefinitionRequest{
		Name:     "Berlin software",
		Criteria: enrichment.ResearchCriteria{Query: "B2B software companies in Berlin", Count: 5},
		EntityMapping: enrichment.ResearchEntityMapping{
			Root: enrichment.ResearchEntityRule{EntitySlug: "account", MatchKey: "website", CriteriaFields: []string{"website"},
				Fields: []enrichment.ResearchAttributeRef{}},
			Children: []enrichment.ResearchChildRule{{
				ResearchEntityRule: enrichment.ResearchEntityRule{EntitySlug: "contact", CriteriaFields: []string{"name"}},
				RelationAttribute:  "account", Description: "Head of Finance", MaxPerParent: 2}},
		},
		Triggers: []string{enrichment.ResearchTriggerOnSchedule}, Schedule: &enrichment.ResearchSchedule{EveryDays: 7},
	})
	require.NoError(t, err)
	_, err = client.Research.PatchDefinition(t.Context(), "d-1", enrichment.PatchResearchDefinitionRequest{Status: &inactive, Triggers: &noTriggers})
	require.NoError(t, err)
	_, err = client.Research.ListDefinitions(t.Context())
	require.NoError(t, err)
	_, err = client.Research.GetDefinition(t.Context(), "d-1")
	require.NoError(t, err)
	_, err = client.Research.StartRun(t.Context(), "d-1")
	require.NoError(t, err)
	_, err = client.Research.ListRuns(t.Context(), enrichment.ListResearchRunsQuery{ResearchDefinitionId: "d-1", Page: 1, PageSize: 10})
	require.NoError(t, err)
	_, err = client.Research.ListRuns(t.Context(), enrichment.ListResearchRunsQuery{})
	require.NoError(t, err)
	_, err = client.Research.GetRun(t.Context(), "r-1")
	require.NoError(t, err)
	_, err = client.Research.CancelRun(t.Context(), "r-1")
	require.NoError(t, err)
	require.NoError(t, client.Research.DeleteDefinition(t.Context(), "d-1"))

	require.Equal(t, []call{
		{Method: http.MethodGet, Path: "/enrichment/v1/research-runs/run/1/results"},
		// An empty list of fields is sent: it fills none. No list is sent as
		// null: it fills every mapped target.
		{Method: http.MethodPost, Path: "/enrichment/v1/research-definitions",
			Body: `{"name":"Berlin software","criteria":{"query":"B2B software companies in Berlin","count":5},` +
				`"entity_mapping":{"root":{"entity_slug":"account","match_key":"website","criteria_fields":["website"],"fields":[]},` +
				`"children":[{"entity_slug":"contact","criteria_fields":["name"],"fields":null,"relation_attribute":"account",` +
				`"description":"Head of Finance","max_per_parent":2}]},"triggers":["on_schedule"],"schedule":{"every_days":7}}`},
		{Method: http.MethodPatch, Path: "/enrichment/v1/research-definitions/d-1", Body: `{"triggers":[],"status":"inactive"}`},
		{Method: http.MethodGet, Path: "/enrichment/v1/research-definitions"},
		{Method: http.MethodGet, Path: "/enrichment/v1/research-definitions/d-1"},
		{Method: http.MethodPost, Path: "/enrichment/v1/research-definitions/d-1/runs"},
		{Method: http.MethodGet, Path: "/enrichment/v1/research-runs?page=1&page_size=10&research_definition_id=d-1"},
		{Method: http.MethodGet, Path: "/enrichment/v1/research-runs"},
		{Method: http.MethodGet, Path: "/enrichment/v1/research-runs/r-1"},
		{Method: http.MethodPost, Path: "/enrichment/v1/research-runs/r-1/cancel"},
		{Method: http.MethodDelete, Path: "/enrichment/v1/research-definitions/d-1"},
	}, *calls)
}

func TestCatalog_ReadsTypesAndProviders(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "enrichment-types")))
	types, err := client.Catalog.EnrichmentTypes(t.Context())
	require.NoError(t, err)
	require.Equal(t, []string{"x"}, types.InputKeys)
	require.Equal(t, "x", types.Data[0].OutputSchema.Paths[0].Name)

	providerClient, providerCalls := newClient(t, http.StatusOK, string(fixture(t, "providers")))
	providers, err := providerClient.Catalog.Providers(t.Context())
	require.NoError(t, err)
	require.True(t, providers[0].Web.IsAsync)

	require.Equal(t, "/enrichment/v1/enrichment-types", (*calls)[0].Path)
	require.Equal(t, "/enrichment/v1/providers", (*providerCalls)[0].Path)
}

func TestAConflictIsAnApiError(t *testing.T) {
	client, _ := newClient(t, http.StatusConflict, `{"code":"waterfall_conflict","message":"enrichment_type \"work_email\" already has an active default waterfall"}`)

	_, err := client.Waterfalls.Create(t.Context(), enrichment.CreateWaterfallRequest{Name: "ours"})

	require.Error(t, err)
	require.True(t, sdk.IsConflict(err), "%v", err)
}

func TestSignals_UseTheSignalPaths(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "signals")))
	inactive := enrichment.SignalMonitorStatusInactive

	signals, err := client.Signals.List(t.Context(), enrichment.ListSignalsQuery{Kind: enrichment.SignalKindJobChange,
		RecordId: "ada", Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Len(t, signals.Data, 1)
	require.Equal(t, "x", signals.Data[0].Evidence[0].Url)
	_, err = client.Signals.List(t.Context(), enrichment.ListSignalsQuery{})
	require.NoError(t, err)
	_, err = client.Signals.PutMapping(t.Context(), "job_change", enrichment.PutSignalMappingRequest{Effects: enrichment.SignalEffects{
		Create: []enrichment.SignalCreateEffect{{EntitySlug: "buying_signal", Values: map[string]any{"title": "{{summary}}"},
			Relations: map[string]string{"contact": enrichment.SignalSubjectTarget}}},
		Update: []enrichment.SignalUpdateEffect{{Target: enrichment.SignalSubjectTarget, Attributes: map[string]any{"status": "moved"},
			UpdatePolicy: enrichment.SignalUpdatePolicyOverwrite}},
	}})
	require.NoError(t, err)
	_, err = client.Signals.ListMappings(t.Context())
	require.NoError(t, err)
	_, err = client.Signals.GetMapping(t.Context(), "job_change")
	require.NoError(t, err)
	require.NoError(t, client.Signals.DeleteMapping(t.Context(), "job/change"))
	_, err = client.Signals.CreateMonitor(t.Context(), enrichment.CreateSignalMonitorRequest{
		Name: "Funding", Kind: enrichment.SignalMonitorKindWeb,
		Subject:  enrichment.SignalMonitorSubject{EntitySlug: "account", RecordIds: []string{"acme"}},
		Config:   enrichment.SignalMonitorConfig{SignalKinds: []string{enrichment.SignalKindFunding}},
		Schedule: enrichment.SignalMonitorSchedule{EveryDays: 7},
	})
	require.NoError(t, err)
	_, err = client.Signals.PatchMonitor(t.Context(), "w-1", enrichment.PatchSignalMonitorRequest{Status: &inactive})
	require.NoError(t, err)
	_, err = client.Signals.ListMonitors(t.Context())
	require.NoError(t, err)
	_, err = client.Signals.GetMonitor(t.Context(), "w-1")
	require.NoError(t, err)
	require.NoError(t, client.Signals.DeleteMonitor(t.Context(), "w/1"))

	require.Equal(t, []call{
		{Method: http.MethodGet, Path: "/enrichment/v1/signals?kind=job_change&page=1&page_size=10&record_id=ada"},
		{Method: http.MethodGet, Path: "/enrichment/v1/signals"},
		{Method: http.MethodPut, Path: "/enrichment/v1/signal-mappings/job_change",
			Body: `{"effects":{"create":[{"entity_slug":"buying_signal","values":{"title":"{{summary}}"},"relations":{"contact":"subject"}}],` +
				`"update":[{"target":"subject","attributes":{"status":"moved"},"update_policy":"overwrite"}]}}`},
		{Method: http.MethodGet, Path: "/enrichment/v1/signal-mappings"},
		{Method: http.MethodGet, Path: "/enrichment/v1/signal-mappings/job_change"},
		{Method: http.MethodDelete, Path: "/enrichment/v1/signal-mappings/job/change"},
		{Method: http.MethodPost, Path: "/enrichment/v1/signal-monitors",
			Body: `{"name":"Funding","kind":"web","subject":{"entity_slug":"account","record_ids":["acme"]},` +
				`"config":{"signal_kinds":["funding"]},"schedule":{"every_days":7}}`},
		{Method: http.MethodPatch, Path: "/enrichment/v1/signal-monitors/w-1", Body: `{"status":"inactive"}`},
		{Method: http.MethodGet, Path: "/enrichment/v1/signal-monitors"},
		{Method: http.MethodGet, Path: "/enrichment/v1/signal-monitors/w-1"},
		{Method: http.MethodDelete, Path: "/enrichment/v1/signal-monitors/w/1"},
	}, *calls)
}

func TestAnAgentIsNamedAsAResearchSource(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "research-definition")))

	definition, err := client.Research.PatchDefinition(t.Context(), "d-1", enrichment.PatchResearchDefinitionRequest{
		Source: &enrichment.ResearchSource{AgentKey: "lead-scout"}})
	require.NoError(t, err)
	require.Equal(t, "x", definition.Source.AgentKey)
	require.Equal(t, []call{{Method: http.MethodPatch, Path: "/enrichment/v1/research-definitions/d-1",
		Body: `{"source":{"connection_id":"","agent_key":"lead-scout"}}`}}, *calls)
}

func TestAConnectionIsNamedAsAResearchSourceAndAsAMonitorsConfig(t *testing.T) {
	client, calls := newClient(t, http.StatusOK, string(fixture(t, "research-definition")))

	definition, err := client.Research.CreateDefinition(t.Context(), enrichment.CreateResearchDefinitionRequest{
		Name: "CFOs in Berlin", Source: &enrichment.ResearchSource{ConnectionId: "conn-clay"},
		Criteria: enrichment.ResearchCriteria{Query: "select from people where job_title = 'CFO'", Count: 5},
		EntityMapping: enrichment.ResearchEntityMapping{Root: enrichment.ResearchEntityRule{EntitySlug: "contact", MatchKey: "email",
			CriteriaFields: []string{"name", "email"}, Fields: []enrichment.ResearchAttributeRef{}}},
	})
	require.NoError(t, err)
	require.Equal(t, "x", definition.Source.ConnectorKey, "the service names the connection's connector")
	_, err = client.Research.PatchDefinition(t.Context(), "d-1", enrichment.PatchResearchDefinitionRequest{Source: &enrichment.ResearchSource{}})
	require.NoError(t, err)
	_, err = client.Signals.CreateMonitor(t.Context(), enrichment.CreateSignalMonitorRequest{
		Name: "Job changes", Kind: enrichment.SignalMonitorKindConnection,
		Subject: enrichment.SignalMonitorSubject{EntitySlug: "contact"},
		Config:  enrichment.SignalMonitorConfig{ConnectionId: "conn-clay", SignalKinds: []string{"job_change"}},
	})
	require.NoError(t, err)

	require.Equal(t, []call{
		{Method: http.MethodPost, Path: "/enrichment/v1/research-definitions",
			Body: `{"name":"CFOs in Berlin","source":{"connection_id":"conn-clay"},` +
				`"criteria":{"query":"select from people where job_title = 'CFO'","count":5},` +
				`"entity_mapping":{"root":{"entity_slug":"contact","match_key":"email","criteria_fields":["name","email"],"fields":[]}}}`},
		{Method: http.MethodPatch, Path: "/enrichment/v1/research-definitions/d-1", Body: `{"source":{"connection_id":""}}`},
		{Method: http.MethodPost, Path: "/enrichment/v1/signal-monitors",
			Body: `{"name":"Job changes","kind":"connection","subject":{"entity_slug":"contact"},` +
				`"config":{"signal_kinds":["job_change"],"connection_id":"conn-clay"},"schedule":{"every_days":0}}`},
	}, *calls)
}
