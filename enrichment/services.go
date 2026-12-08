package enrichment

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	sdk "go.proteos.ai/sdk"
	"go.proteos.ai/sdk/internal/httpx"
)

// dataList is the {data} envelope of enrichment-service's lists.
type dataList[T any] struct {
	Data []T `json:"data"`
}

// EnrichService fills attributes ad hoc: the values are returned, and
// nothing is written to a record.
type EnrichService struct{ c *sdk.Client }

// Enrich waits for the waterfalls to end. The service gives a request 30
// seconds by default, which is also the SDK's default timeout, so the call
// gets the longer sdk.InvokeTimeout: the service's answer, not a client
// timeout, is what comes back.
func (s *EnrichService) Enrich(ctx context.Context, req EnrichRequest) (EnrichResponse, error) {
	var out EnrichResponse
	err := s.c.Do(ctx, http.MethodPost, basePath+"/enrich", req, &out, httpx.WithRequestTimeout(sdk.InvokeTimeout))
	return out, err
}

// RunService starts and follows runs over records. A run writes or proposes
// what it finds, as each attribute's apply level says.
type RunService struct{ c *sdk.Client }

func runPath(id string) string { return basePath + "/enrichment-runs/" + url.PathEscape(id) }

// Create starts a run. It answers once the run has finished or WaitSeconds
// are over, whichever is first; a run that is still running is followed
// with Get.
func (s *RunService) Create(ctx context.Context, req CreateRunRequest) (RunResponse, error) {
	var out RunResponse
	// WaitSeconds goes up to 30, the SDK's default timeout.
	err := s.c.Do(ctx, http.MethodPost, basePath+"/enrichment-runs", req, &out, httpx.WithRequestTimeout(sdk.InvokeTimeout))
	return out, err
}

// List returns one page of the org's runs, newest first.
func (s *RunService) List(ctx context.Context, query ListRunsQuery) (RunList, error) {
	values := url.Values{}
	if query.Kind != "" {
		values.Set("kind", string(query.Kind))
	}
	if query.Status != "" {
		values.Set("status", string(query.Status))
	}
	if query.EntitySlug != "" {
		values.Set("entity_slug", query.EntitySlug)
	}
	if query.Page > 0 {
		values.Set("page", strconv.Itoa(query.Page))
	}
	if query.PageSize > 0 {
		values.Set("page_size", strconv.Itoa(query.PageSize))
	}
	path := basePath + "/enrichment-runs"
	if len(values) > 0 {
		path += "?" + values.Encode()
	}
	var out RunList
	err := s.c.Do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

func (s *RunService) Get(ctx context.Context, id string) (Run, error) {
	var out Run
	err := s.c.Do(ctx, http.MethodGet, runPath(id), nil, &out)
	return out, err
}

// ListItems returns a run's items with their results.
func (s *RunService) ListItems(ctx context.Context, id string) ([]Item, error) {
	var out dataList[Item]
	err := s.c.Do(ctx, http.MethodGet, runPath(id)+"/items", nil, &out)
	return out.Data, err
}

// Cancel stops the records of a run whose turn has not come, and the ones
// that wait for a provider's answer.
func (s *RunService) Cancel(ctx context.Context, id string) (Run, error) {
	var out Run
	err := s.c.Do(ctx, http.MethodPost, runPath(id)+"/cancel", nil, &out)
	return out, err
}

// ListRecordItems returns what the latest runs over records found for one
// record, newest first (at most 20), whatever their status.
func (s *RunService) ListRecordItems(ctx context.Context, entitySlug string, recordId string) ([]Item, error) {
	var out dataList[Item]
	query := url.Values{"entity_slug": {entitySlug}, "record_id": {recordId}}
	err := s.c.Do(ctx, http.MethodGet, basePath+"/enrichment-items?"+query.Encode(), nil, &out)
	return out.Data, err
}

// ListItemAttempts returns the steps one item tried in its current
// execution, oldest first, each with the waterfall of its run it belongs to,
// and how every step of its waterfalls ended.
func (s *RunService) ListItemAttempts(ctx context.Context, itemId string) (ItemAttempts, error) {
	var out ItemAttempts
	err := s.c.Do(ctx, http.MethodGet, basePath+"/enrichment-items/"+url.PathEscape(itemId)+"/attempts", nil, &out)
	return out, err
}

// Provenance returns where the values of one record came from: per
// attribute, the enrichment that found the value the record holds now and
// wrote it, or suggested it to a reviewer who accepted it. An attribute
// someone changed since is not listed.
func (s *RunService) Provenance(ctx context.Context, entitySlug string, recordId string) (Provenance, error) {
	var out Provenance
	query := url.Values{"entity_slug": {entitySlug}, "record_id": {recordId}}
	err := s.c.Do(ctx, http.MethodGet, basePath+"/provenance?"+query.Encode(), nil, &out)
	return out, err
}

// MappingService reads and writes the enrichment mapping of an entity.
type MappingService struct{ c *sdk.Client }

func mappingPath(entitySlug string) string {
	return basePath + "/mappings/" + url.PathEscape(entitySlug)
}

func entryPath(entitySlug string, attribute string) string {
	return mappingPath(entitySlug) + "/attributes/" + url.PathEscape(attribute)
}

// Get returns an entity's mapping, its orphaned entries marked.
func (s *MappingService) Get(ctx context.Context, entitySlug string) (Mapping, error) {
	var out Mapping
	err := s.c.Do(ctx, http.MethodGet, mappingPath(entitySlug), nil, &out)
	return out, err
}

// Replace writes an entity's whole mapping; 409 when it changed meanwhile.
func (s *MappingService) Replace(ctx context.Context, entitySlug string, req ReplaceMappingRequest) (Mapping, error) {
	var out Mapping
	err := s.c.Do(ctx, http.MethodPut, mappingPath(entitySlug), req, &out)
	return out, err
}

func (s *MappingService) GetEntry(ctx context.Context, entitySlug string, attribute string) (Entry, error) {
	var out Entry
	err := s.c.Do(ctx, http.MethodGet, entryPath(entitySlug, attribute), nil, &out)
	return out, err
}

// SetEntry writes one attribute's entry and touches no other.
func (s *MappingService) SetEntry(ctx context.Context, entitySlug string, attribute string, block Block) (Entry, error) {
	var out Entry
	err := s.c.Do(ctx, http.MethodPut, entryPath(entitySlug, attribute), block, &out)
	return out, err
}

func (s *MappingService) DeleteEntry(ctx context.Context, entitySlug string, attribute string) error {
	return s.c.Do(ctx, http.MethodDelete, entryPath(entitySlug, attribute), nil, nil)
}

// WaterfallService manages an org's waterfalls. Platform defaults are listed
// and read-only.
type WaterfallService struct{ c *sdk.Client }

func waterfallPath(id string) string { return basePath + "/waterfalls/" + url.PathEscape(id) }

// List returns the org's waterfalls, active or not, and the platform
// defaults.
func (s *WaterfallService) List(ctx context.Context) ([]Waterfall, error) {
	var out dataList[Waterfall]
	err := s.c.Do(ctx, http.MethodGet, basePath+"/waterfalls", nil, &out)
	return out.Data, err
}

func (s *WaterfallService) Get(ctx context.Context, id string) (Waterfall, error) {
	var out Waterfall
	err := s.c.Do(ctx, http.MethodGet, waterfallPath(id), nil, &out)
	return out, err
}

// Create stores a waterfall of the org; 409 while another active one holds
// its attribute, or is the default of its enrichment type.
func (s *WaterfallService) Create(ctx context.Context, req CreateWaterfallRequest) (Waterfall, error) {
	var out Waterfall
	err := s.c.Do(ctx, http.MethodPost, basePath+"/waterfalls", req, &out)
	return out, err
}

func (s *WaterfallService) Patch(ctx context.Context, id string, req PatchWaterfallRequest) (Waterfall, error) {
	var out Waterfall
	err := s.c.Do(ctx, http.MethodPatch, waterfallPath(id), req, &out)
	return out, err
}

func (s *WaterfallService) Delete(ctx context.Context, id string) error {
	return s.c.Do(ctx, http.MethodDelete, waterfallPath(id), nil, nil)
}

// ConnectionService manages an org's enrichment connections: its bindings to
// its own connections (its Clay key), which the "connection" steps of its
// waterfalls run on.
type ConnectionService struct{ c *sdk.Client }

func connectionPath(id string) string {
	return basePath + "/enrichment-connections/" + url.PathEscape(id)
}

func (s *ConnectionService) List(ctx context.Context) ([]EnrichmentConnection, error) {
	var out dataList[EnrichmentConnection]
	err := s.c.Do(ctx, http.MethodGet, basePath+"/enrichment-connections", nil, &out)
	return out.Data, err
}

func (s *ConnectionService) Get(ctx context.Context, id string) (EnrichmentConnection, error) {
	var out EnrichmentConnection
	err := s.c.Do(ctx, http.MethodGet, connectionPath(id), nil, &out)
	return out, err
}

// Create binds one of the org's connections. A person's own connection can
// only be bound by that person.
func (s *ConnectionService) Create(ctx context.Context, req CreateEnrichmentConnectionRequest) (EnrichmentConnection, error) {
	var out EnrichmentConnection
	err := s.c.Do(ctx, http.MethodPost, basePath+"/enrichment-connections", req, &out)
	return out, err
}

func (s *ConnectionService) Patch(ctx context.Context, id string, req PatchEnrichmentConnectionRequest) (EnrichmentConnection, error) {
	var out EnrichmentConnection
	err := s.c.Do(ctx, http.MethodPatch, connectionPath(id), req, &out)
	return out, err
}

// Delete removes an enrichment connection. A waterfall step that names it is
// skipped from then on.
func (s *ConnectionService) Delete(ctx context.Context, id string) error {
	return s.c.Do(ctx, http.MethodDelete, connectionPath(id), nil, nil)
}

// Test runs a routine once with a config that may not be saved yet, on the
// org's own credits. It saves nothing.
func (s *ConnectionService) Test(ctx context.Context, req TestEnrichmentConnectionRequest) (TestEnrichmentConnectionResponse, error) {
	var out TestEnrichmentConnectionResponse
	err := s.c.Do(ctx, http.MethodPost, basePath+"/enrichment-connections/test", req, &out)
	return out, err
}

// ResearchService manages research definitions and their runs. A definition
// says what to find on the web and how a found row maps onto the org's
// entities; a run finds the rows and proposes the new ones as record drafts.
// Nothing is written to a record until a reviewer accepts a draft in
// data-service.
type ResearchService struct{ c *sdk.Client }

func researchDefinitionPath(id string) string {
	return basePath + "/research-definitions/" + url.PathEscape(id)
}

func researchRunPath(id string) string { return basePath + "/research-runs/" + url.PathEscape(id) }

func (s *ResearchService) ListDefinitions(ctx context.Context) ([]ResearchDefinition, error) {
	var out dataList[ResearchDefinition]
	err := s.c.Do(ctx, http.MethodGet, basePath+"/research-definitions", nil, &out)
	return out.Data, err
}

func (s *ResearchService) GetDefinition(ctx context.Context, id string) (ResearchDefinition, error) {
	var out ResearchDefinition
	err := s.c.Do(ctx, http.MethodGet, researchDefinitionPath(id), nil, &out)
	return out, err
}

// CreateDefinition stores a definition. Every entity it maps onto needs an
// enrichment mapping: research reads it to know what the attributes mean.
func (s *ResearchService) CreateDefinition(ctx context.Context, req CreateResearchDefinitionRequest) (ResearchDefinition, error) {
	var out ResearchDefinition
	err := s.c.Do(ctx, http.MethodPost, basePath+"/research-definitions", req, &out)
	return out, err
}

func (s *ResearchService) PatchDefinition(ctx context.Context, id string, req PatchResearchDefinitionRequest) (ResearchDefinition, error) {
	var out ResearchDefinition
	err := s.c.Do(ctx, http.MethodPatch, researchDefinitionPath(id), req, &out)
	return out, err
}

// DeleteDefinition removes a definition with its runs and their rows. The
// record drafts its runs proposed stay.
func (s *ResearchService) DeleteDefinition(ctx context.Context, id string) error {
	return s.c.Do(ctx, http.MethodDelete, researchDefinitionPath(id), nil, nil)
}

// StartRun starts a run of a definition and returns it while it is still
// running; follow it with GetRun. 409 while the definition has a run that
// is still running.
func (s *ResearchService) StartRun(ctx context.Context, definitionId string) (ResearchRun, error) {
	var out ResearchRun
	err := s.c.Do(ctx, http.MethodPost, researchDefinitionPath(definitionId)+"/runs", nil, &out)
	return out, err
}

// ListRuns returns one page of the org's research runs, newest first.
func (s *ResearchService) ListRuns(ctx context.Context, query ListResearchRunsQuery) (ResearchRunList, error) {
	values := url.Values{}
	if query.ResearchDefinitionId != "" {
		values.Set("research_definition_id", query.ResearchDefinitionId)
	}
	if query.Page > 0 {
		values.Set("page", strconv.Itoa(query.Page))
	}
	if query.PageSize > 0 {
		values.Set("page_size", strconv.Itoa(query.PageSize))
	}
	path := basePath + "/research-runs"
	if len(values) > 0 {
		path += "?" + values.Encode()
	}
	var out ResearchRunList
	err := s.c.Do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

func (s *ResearchService) GetRun(ctx context.Context, id string) (ResearchRun, error) {
	var out ResearchRun
	err := s.c.Do(ctx, http.MethodGet, researchRunPath(id), nil, &out)
	return out, err
}

// ListResults returns the rows a run found, each as a reviewer left it.
func (s *ResearchService) ListResults(ctx context.Context, runId string) ([]ResearchResult, error) {
	var out dataList[ResearchResult]
	err := s.c.Do(ctx, http.MethodGet, researchRunPath(runId)+"/results", nil, &out)
	return out.Data, err
}

// CancelRun stops a running run. Drafts it proposed already stay.
func (s *ResearchService) CancelRun(ctx context.Context, id string) (ResearchRun, error) {
	var out ResearchRun
	err := s.c.Do(ctx, http.MethodPost, researchRunPath(id)+"/cancel", nil, &out)
	return out, err
}

// SignalService manages signals: the log of detected changes, the signal
// mapping of each kind (which records a signal creates and what it proposes
// on the record it is about), and signal monitors (standing web monitors for
// news, funding and hiring about some records). A scheduled refresh detects
// field_change, job_change and headcount_change by itself; turn it on with
// the on_schedule trigger and refresh_every_days of a mapping entry.
type SignalService struct{ c *sdk.Client }

func signalMonitorPath(id string) string {
	return basePath + "/signal-monitors/" + url.PathEscape(id)
}

func signalMappingPath(kind string) string {
	return basePath + "/signal-mappings/" + url.PathEscape(kind)
}

// List returns one page of the org's signals, newest first.
func (s *SignalService) List(ctx context.Context, query ListSignalsQuery) (SignalList, error) {
	values := url.Values{}
	for name, value := range map[string]string{"kind": query.Kind, "entity_slug": query.EntitySlug, "record_id": query.RecordId,
		"signal_monitor_id": query.SignalMonitorId, "enrichment_run_id": query.EnrichmentRunId} {
		if value != "" {
			values.Set(name, value)
		}
	}
	if query.Page > 0 {
		values.Set("page", strconv.Itoa(query.Page))
	}
	if query.PageSize > 0 {
		values.Set("page_size", strconv.Itoa(query.PageSize))
	}
	path := basePath + "/signals"
	if len(values) > 0 {
		path += "?" + values.Encode()
	}
	var out SignalList
	err := s.c.Do(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

func (s *SignalService) ListMappings(ctx context.Context) ([]SignalMapping, error) {
	var out dataList[SignalMapping]
	err := s.c.Do(ctx, http.MethodGet, basePath+"/signal-mappings", nil, &out)
	return out.Data, err
}

func (s *SignalService) GetMapping(ctx context.Context, kind string) (SignalMapping, error) {
	var out SignalMapping
	err := s.c.Do(ctx, http.MethodGet, signalMappingPath(kind), nil, &out)
	return out, err
}

// PutMapping writes the whole of what a signal of the kind does to records.
func (s *SignalService) PutMapping(ctx context.Context, kind string, req PutSignalMappingRequest) (SignalMapping, error) {
	var out SignalMapping
	err := s.c.Do(ctx, http.MethodPut, signalMappingPath(kind), req, &out)
	return out, err
}

// DeleteMapping removes a kind's mapping: its signals are still logged and
// published, and propose nothing.
func (s *SignalService) DeleteMapping(ctx context.Context, kind string) error {
	return s.c.Do(ctx, http.MethodDelete, signalMappingPath(kind), nil, nil)
}

func (s *SignalService) ListMonitors(ctx context.Context) ([]SignalMonitor, error) {
	var out dataList[SignalMonitor]
	err := s.c.Do(ctx, http.MethodGet, basePath+"/signal-monitors", nil, &out)
	return out.Data, err
}

func (s *SignalService) GetMonitor(ctx context.Context, id string) (SignalMonitor, error) {
	var out SignalMonitor
	err := s.c.Do(ctx, http.MethodGet, signalMonitorPath(id), nil, &out)
	return out, err
}

// CreateMonitor stores a monitor. An active one checks for the first time
// within a minute and then every schedule.every_days; every check costs
// money.
func (s *SignalService) CreateMonitor(ctx context.Context, req CreateSignalMonitorRequest) (SignalMonitor, error) {
	var out SignalMonitor
	err := s.c.Do(ctx, http.MethodPost, basePath+"/signal-monitors", req, &out)
	return out, err
}

func (s *SignalService) PatchMonitor(ctx context.Context, id string, req PatchSignalMonitorRequest) (SignalMonitor, error) {
	var out SignalMonitor
	err := s.c.Do(ctx, http.MethodPatch, signalMonitorPath(id), req, &out)
	return out, err
}

// DeleteMonitor removes a monitor. The signals it detected stay.
func (s *SignalService) DeleteMonitor(ctx context.Context, id string) error {
	return s.c.Do(ctx, http.MethodDelete, signalMonitorPath(id), nil, nil)
}

// CatalogService reads what can be asked for and who supplies it. The
// catalog is the same for every org.
type CatalogService struct{ c *sdk.Client }

func (s *CatalogService) EnrichmentTypes(ctx context.Context) (EnrichmentTypes, error) {
	var out EnrichmentTypes
	err := s.c.Do(ctx, http.MethodGet, basePath+"/enrichment-types", nil, &out)
	return out, err
}

func (s *CatalogService) Providers(ctx context.Context) ([]Provider, error) {
	var out dataList[Provider]
	err := s.c.Do(ctx, http.MethodGet, basePath+"/providers", nil, &out)
	return out.Data, err
}

// CreateEnrichmentType defines one of the org's own enrichment types.
func (s *CatalogService) CreateEnrichmentType(ctx context.Context, req CreateEnrichmentTypeRequest) (EnrichmentType, error) {
	var out EnrichmentType
	err := s.c.Do(ctx, http.MethodPost, basePath+"/enrichment-types", req, &out)
	return out, err
}

func (s *CatalogService) PatchEnrichmentType(ctx context.Context, key string, req PatchEnrichmentTypeRequest) (EnrichmentType, error) {
	var out EnrichmentType
	err := s.c.Do(ctx, http.MethodPatch, basePath+"/enrichment-types/"+url.PathEscape(key), req, &out)
	return out, err
}

// DeleteEnrichmentType is refused while one of the org's waterfalls fills it.
func (s *CatalogService) DeleteEnrichmentType(ctx context.Context, key string) error {
	return s.c.Do(ctx, http.MethodDelete, basePath+"/enrichment-types/"+url.PathEscape(key), nil, nil)
}
