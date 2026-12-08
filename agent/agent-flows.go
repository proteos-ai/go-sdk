package agent

import (
	"context"
	"net/http"

	agentmodel "go.proteos.ai/model/agent"
	agentapi "go.proteos.ai/model/agent/api"
	sdk "go.proteos.ai/sdk"
)

const agentFlowsBasePath = "/agents/v1/agent-flows"

// AgentFlowService manages agent flows — module-deployed guided journeys an
// agent walks a person through. The PUT upsert is the only write.
type AgentFlowService struct{ c *sdk.Client }

func (s *AgentFlowService) List(opts *ListAgentFlowsOptions) *sdk.PageIterator[agentmodel.AgentFlow, ListAgentFlowsOptions] {
	o := ListAgentFlowsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListAgentFlowsOptions) (sdk.ListResult[agentmodel.AgentFlow], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *AgentFlowService) ListPage(ctx context.Context, opts *ListAgentFlowsOptions) (sdk.ListResult[agentmodel.AgentFlow], error) {
	var out sdk.ListResult[agentmodel.AgentFlow]
	err := s.c.DoWithQuery(ctx, http.MethodGet, agentFlowsBasePath, opts, nil, &out)
	return out, err
}

// Available lists the flows offered to the caller (by their profile) in an
// app, highest priority first.
func (s *AgentFlowService) Available(ctx context.Context, opts *AvailableAgentFlowsOptions) ([]agentmodel.AgentFlow, error) {
	var out agentapi.GetAvailableAgentFlowsResponse
	err := s.c.DoWithQuery(ctx, http.MethodGet, agentFlowsBasePath+"/available", opts, nil, &out)
	return out.Data, err
}

func (s *AgentFlowService) Get(ctx context.Context, key string) (agentmodel.AgentFlow, error) {
	var out agentmodel.AgentFlow
	err := s.c.Do(ctx, http.MethodGet, agentFlowsBasePath+"/"+key, nil, &out)
	return out, err
}

// UpsertByKey calls `PUT /agents/v1/agent-flows/:key` — idempotent
// create-or-replace used by `pro module deploy`.
func (s *AgentFlowService) UpsertByKey(ctx context.Context, key string, req agentapi.UpsertAgentFlowRequest) (agentmodel.AgentFlow, error) {
	var out agentmodel.AgentFlow
	req.Key = key
	err := s.c.Do(ctx, http.MethodPut, agentFlowsBasePath+"/"+key, req, &out)
	return out, err
}

func (s *AgentFlowService) Delete(ctx context.Context, key string) error {
	return s.c.Do(ctx, http.MethodDelete, agentFlowsBasePath+"/"+key, nil, nil)
}
