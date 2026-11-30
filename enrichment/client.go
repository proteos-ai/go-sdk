// Package enrichment provides services for enrichment-service over the
// platform API at /enrichment/v1: ad-hoc enrichment (values are returned,
// nothing is written), runs over records (values are written or proposed as
// a record draft, as each attribute's apply level says), the enrichment
// mapping of an entity, an org's waterfalls and enrichment connections,
// research (finding companies and people on the web that are no records yet
// and proposing them as record drafts), signals (changes a scheduled refresh
// or a web monitor detected, and what they propose), and the catalog of
// enrichment types and providers.
//
// enrichment-service keeps its model to itself, so the wire shapes are
// defined in this package (types.go).
//
// enrichment-service returns BARE single objects (no {data} envelope); the
// lists (run items, waterfalls, the catalog) wrap in {data} and are not
// paged.
//
//	e := enrichment.New(client)
//	found, err := e.Enrich.Enrich(ctx, enrichment.EnrichRequest{
//		EntitySlug: "contact", RecordId: id, Attributes: enrichment.Named("email"),
//	})
//	run, err := e.Runs.Create(ctx, enrichment.CreateRunRequest{EntitySlug: "contact", RecordIds: ids, WaitSeconds: 20})
//	items, err := e.Runs.ListItems(ctx, run.EnrichmentRunId)
//	entry, err := e.Mappings.SetEntry(ctx, "contact", "email", enrichment.Block{EnrichmentType: "work_email"})
//	researchRun, err := e.Research.StartRun(ctx, definitionId)
//	rows, err := e.Research.ListResults(ctx, researchRun.Id)
package enrichment

import sdk "go.proteos.ai/sdk"

const basePath = "/enrichment/v1"

// Client groups the enrichment-service resource services. Construct with New,
// then access them via the public fields.
type Client struct {
	Enrich     *EnrichService
	Runs       *RunService
	Mappings   *MappingService
	Waterfalls *WaterfallService
	// Connections are the org's enrichment connections (its own Clay).
	Connections *ConnectionService
	// Research finds companies and people that are no records yet.
	Research *ResearchService
	// Signals are detected changes, their mappings and the monitors for them.
	Signals *SignalService
	Catalog *CatalogService
}

// New builds a Client backed by the given *sdk.Client.
func New(c *sdk.Client) *Client {
	return &Client{
		Enrich:      &EnrichService{c: c},
		Runs:        &RunService{c: c},
		Mappings:    &MappingService{c: c},
		Waterfalls:  &WaterfallService{c: c},
		Connections: &ConnectionService{c: c},
		Research:    &ResearchService{c: c},
		Signals:     &SignalService{c: c},
		Catalog:     &CatalogService{c: c},
	}
}
