package connectors

import (
	"context"
	"net/http"

	connectormodel "go.proteos.ai/model/connector"
	connectorapi "go.proteos.ai/model/connector/api"
	sdk "go.proteos.ai/sdk"
)

const (
	connectorMappingsBasePath          = "/connectors/v1/connector-mappings"
	connectorMappingExtensionsBasePath = "/connectors/v1/connector-mapping-extensions"
)

// ListConnectorMappingsOptions filters an org's connector mappings.
type ListConnectorMappingsOptions struct {
	ListOptions
	ConnectorKey string `query:"connector_key,omitempty"`
	ConnectionId string `query:"connection_id,omitempty"`
	RemoteEntity string `query:"remote_entity,omitempty"`
	EntitySlug   string `query:"entity_slug,omitempty"`
	Status       string `query:"status,omitempty"`
	ModuleSlug   string `query:"module_slug,omitempty"`
}

// ConnectorMappingService manages connector mappings: which remote entity of
// a connector pairs with which entity, and how objects flow between them.
type ConnectorMappingService struct{ c *sdk.Client }

func (s *ConnectorMappingService) List(opts *ListConnectorMappingsOptions) *sdk.PageIterator[connectormodel.ConnectorMapping, ListConnectorMappingsOptions] {
	o := ListConnectorMappingsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListConnectorMappingsOptions) (sdk.ListResult[connectormodel.ConnectorMapping], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *ConnectorMappingService) ListPage(ctx context.Context, opts *ListConnectorMappingsOptions) (sdk.ListResult[connectormodel.ConnectorMapping], error) {
	var out sdk.ListResult[connectormodel.ConnectorMapping]
	err := s.c.DoWithQuery(ctx, http.MethodGet, connectorMappingsBasePath, opts, nil, &out)
	return out, err
}

func (s *ConnectorMappingService) Get(ctx context.Context, key string) (connectormodel.ConnectorMapping, error) {
	var out connectormodel.ConnectorMapping
	err := s.c.Do(ctx, http.MethodGet, connectorMappingsBasePath+"/"+key, nil, &out)
	return out, err
}

// UpsertByKey calls `PUT /connectors/v1/connector-mappings/:key`, the
// idempotent create-or-replace `pro module deploy` uses. A new mapping is
// created inactive; a replaced one keeps its status.
func (s *ConnectorMappingService) UpsertByKey(ctx context.Context, key string, req connectorapi.UpsertConnectorMappingRequest) (connectormodel.ConnectorMapping, error) {
	var out connectormodel.ConnectorMapping
	err := s.c.Do(ctx, http.MethodPut, connectorMappingsBasePath+"/"+key, req, &out)
	return out, err
}

// Update edits a mapping in part. The status is switched here.
func (s *ConnectorMappingService) Update(ctx context.Context, key string, req connectorapi.UpdateConnectorMappingRequest) (connectormodel.ConnectorMapping, error) {
	var out connectormodel.ConnectorMapping
	err := s.c.Do(ctx, http.MethodPatch, connectorMappingsBasePath+"/"+key, req, &out)
	return out, err
}

func (s *ConnectorMappingService) Delete(ctx context.Context, key string) error {
	return s.c.Do(ctx, http.MethodDelete, connectorMappingsBasePath+"/"+key, nil, nil)
}

// Preview runs the mapping's transform against a sample and writes nothing.
func (s *ConnectorMappingService) Preview(ctx context.Context, key string, req connectorapi.PreviewConnectorMappingRequest) (connectorapi.PreviewConnectorMappingResponse, error) {
	var out connectorapi.PreviewConnectorMappingResponse
	err := s.c.Do(ctx, http.MethodPost, connectorMappingsBasePath+"/"+key+"/preview", req, &out)
	return out, err
}

// Resync starts applying everything the mapping syncs one way again and
// returns once the request is stored; the work runs in the background.
// Inbound, the connector publishes the remote entity's objects again.
// Outbound, the entity's records are walked; GetResync reports how far.
func (s *ConnectorMappingService) Resync(ctx context.Context, key string, req connectorapi.ResyncConnectorMappingRequest) (connectorapi.ResyncConnectorMappingResponse, error) {
	var out connectorapi.ResyncConnectorMappingResponse
	err := s.c.Do(ctx, http.MethodPost, connectorMappingsBasePath+"/"+key+"/resync", req, &out)
	return out, err
}

// GetResync returns the mapping's outbound resync, running or finished. A
// mapping that never had one answers connector_mapping_resync_not_found.
func (s *ConnectorMappingService) GetResync(ctx context.Context, key string) (connectormodel.ConnectorMappingResync, error) {
	var out connectormodel.ConnectorMappingResync
	err := s.c.Do(ctx, http.MethodGet, connectorMappingsBasePath+"/"+key+"/resync", nil, &out)
	return out, err
}

// ListConnectorMappingExtensionsOptions filters connector mapping extensions.
type ListConnectorMappingExtensionsOptions struct {
	ListOptions
	ConnectorMappingKey string `query:"connector_mapping_key,omitempty"`
	ModuleSlug          string `query:"module_slug,omitempty"`
}

// ConnectorMappingExtensionService manages the attribute mappings one module
// contributes to a connector mapping another one owns.
type ConnectorMappingExtensionService struct{ c *sdk.Client }

func (s *ConnectorMappingExtensionService) List(opts *ListConnectorMappingExtensionsOptions) *sdk.PageIterator[connectormodel.ConnectorMappingExtension, ListConnectorMappingExtensionsOptions] {
	o := ListConnectorMappingExtensionsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListConnectorMappingExtensionsOptions) (sdk.ListResult[connectormodel.ConnectorMappingExtension], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *ConnectorMappingExtensionService) ListPage(ctx context.Context, opts *ListConnectorMappingExtensionsOptions) (sdk.ListResult[connectormodel.ConnectorMappingExtension], error) {
	var out sdk.ListResult[connectormodel.ConnectorMappingExtension]
	err := s.c.DoWithQuery(ctx, http.MethodGet, connectorMappingExtensionsBasePath, opts, nil, &out)
	return out, err
}

func (s *ConnectorMappingExtensionService) Get(ctx context.Context, key string) (connectormodel.ConnectorMappingExtension, error) {
	var out connectormodel.ConnectorMappingExtension
	err := s.c.Do(ctx, http.MethodGet, connectorMappingExtensionsBasePath+"/"+key, nil, &out)
	return out, err
}

// UpsertByKey calls `PUT /connectors/v1/connector-mapping-extensions/:key`.
func (s *ConnectorMappingExtensionService) UpsertByKey(ctx context.Context, key string, req connectorapi.UpsertConnectorMappingExtensionRequest) (connectormodel.ConnectorMappingExtension, error) {
	var out connectormodel.ConnectorMappingExtension
	err := s.c.Do(ctx, http.MethodPut, connectorMappingExtensionsBasePath+"/"+key, req, &out)
	return out, err
}

func (s *ConnectorMappingExtensionService) Delete(ctx context.Context, key string) error {
	return s.c.Do(ctx, http.MethodDelete, connectorMappingExtensionsBasePath+"/"+key, nil, nil)
}
