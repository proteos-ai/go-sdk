// Package source provides the source-service API at /source/v1: the Git
// repositories Proteos hosts for an org's module source. Every call acts in
// the org of the client's token.
//
//	s := source.New(client)
//	result, err := s.UpsertSourceRepository(ctx, "modules", sourcemodel.UpsertSourceRepositoryRequest{})
//	remote := s.GitRemote(result.OrgId, result.Slug)
//
// source-service returns bare single objects; lists wrap in {meta, data}.
package source

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	sourcemodel "go.proteos.ai/model/source"
	sdk "go.proteos.ai/sdk"
)

const basePath = "/source/v1/source-repositories"

// Client calls source-service.
type Client struct{ c *sdk.Client }

// New builds a Client backed by the given *sdk.Client.
func New(c *sdk.Client) *Client { return &Client{c: c} }

// ListSourceRepositoriesOptions pages ListSourceRepositories. Pages count
// from 0 and hold at most 50.
type ListSourceRepositoriesOptions struct {
	Page     int `json:"page,omitempty"`
	PageSize int `json:"page_size,omitempty"`
}

func (s *Client) ListSourceRepositories(ctx context.Context, opts *ListSourceRepositoriesOptions) (sdk.ListResult[sourcemodel.SourceRepository], error) {
	var out sdk.ListResult[sourcemodel.SourceRepository]
	err := s.c.DoWithQuery(ctx, http.MethodGet, basePath, opts, nil, &out)
	return out, err
}

// SourceRepositories walks every source repository of the org, page by page.
func (s *Client) SourceRepositories(opts *ListSourceRepositoriesOptions) *sdk.PageIterator[sourcemodel.SourceRepository, ListSourceRepositoriesOptions] {
	o := ListSourceRepositoriesOptions{}
	if opts != nil {
		o = *opts
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListSourceRepositoriesOptions) (sdk.ListResult[sourcemodel.SourceRepository], error) {
		in.Page = page
		return s.ListSourceRepositories(ctx, &in)
	}, o)
}

func (s *Client) GetSourceRepository(ctx context.Context, slug string) (sourcemodel.SourceRepository, error) {
	var out sourcemodel.SourceRepository
	err := s.c.Do(ctx, http.MethodGet, basePath+"/"+url.PathEscape(slug), nil, &out)
	return out, err
}

// UpsertSourceRepository creates the repository when the org has none by that
// slug (IsCreated) and otherwise changes only what the request sets.
func (s *Client) UpsertSourceRepository(ctx context.Context, slug string, request sourcemodel.UpsertSourceRepositoryRequest) (sourcemodel.UpsertSourceRepositoryResult, error) {
	var out sourcemodel.UpsertSourceRepositoryResult
	err := s.c.Do(ctx, http.MethodPut, basePath+"/"+url.PathEscape(slug), request, &out)
	return out, err
}

// DeleteSourceRepository removes the repository and its history for good.
func (s *Client) DeleteSourceRepository(ctx context.Context, slug string) error {
	return s.c.Do(ctx, http.MethodDelete, basePath+"/"+url.PathEscape(slug), nil, nil)
}

// GitRemote is the address git clones and pushes a source repository at: the
// client's API address followed by the repository's Git path.
func (s *Client) GitRemote(orgId string, slug string) string {
	return strings.TrimRight(s.c.BaseURL(), "/") + sourcemodel.GitPath(orgId, slug)
}
