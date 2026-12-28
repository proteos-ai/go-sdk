package agent

import (
	"context"
	"net/http"

	agentmodel "go.proteos.ai/model/agent"
	agentapi "go.proteos.ai/model/agent/api"
	sdk "go.proteos.ai/sdk"
)

const agentExtensionsBasePath = "/agents/v1/agent-extensions"

// AgentExtensionService manages agent extensions — skills, tools, toolsets and
// prompt text added to agents, always or in the apps whose configuration lists
// them. The PUT upsert is the only write.
type AgentExtensionService struct{ c *sdk.Client }

func (s *AgentExtensionService) List(opts *ListAgentExtensionsOptions) *sdk.PageIterator[agentmodel.AgentExtension, ListAgentExtensionsOptions] {
	o := ListAgentExtensionsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListAgentExtensionsOptions) (sdk.ListResult[agentmodel.AgentExtension], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *AgentExtensionService) ListPage(ctx context.Context, opts *ListAgentExtensionsOptions) (sdk.ListResult[agentmodel.AgentExtension], error) {
	var out sdk.ListResult[agentmodel.AgentExtension]
	err := s.c.DoWithQuery(ctx, http.MethodGet, agentExtensionsBasePath, opts, nil, &out)
	return out, err
}

func (s *AgentExtensionService) Get(ctx context.Context, key string) (agentmodel.AgentExtension, error) {
	var out agentmodel.AgentExtension
	err := s.c.Do(ctx, http.MethodGet, agentExtensionsBasePath+"/"+key, nil, &out)
	return out, err
}

// UpsertByKey calls `PUT /agents/v1/agent-extensions/:key` — idempotent
// create-or-replace used by `pro module deploy`.
func (s *AgentExtensionService) UpsertByKey(ctx context.Context, key string, req agentapi.UpsertAgentExtensionRequest) (agentmodel.AgentExtension, error) {
	var out agentmodel.AgentExtension
	err := s.c.Do(ctx, http.MethodPut, agentExtensionsBasePath+"/"+key, req, &out)
	return out, err
}

func (s *AgentExtensionService) Delete(ctx context.Context, key string) error {
	return s.c.Do(ctx, http.MethodDelete, agentExtensionsBasePath+"/"+key, nil, nil)
}
