package meta

import (
	"context"
	"net/http"
	"net/url"

	metamodel "go.proteos.ai/model/meta"
	metaapi "go.proteos.ai/model/meta/api"
	sdk "go.proteos.ai/sdk"
)

const sitesBasePath = "/meta/v1/sites"

type ListSitesOptions struct {
	ListOptions
	Slug        string `query:"slug,omitempty"`
	Name        string `query:"name,omitempty"`
	PublishMode string `query:"publish_mode,omitempty"`
}

type CreateSiteRequest = metaapi.CreateSiteRequest

// UpdateSiteRequest is a partial update: an absent field keeps its value, a
// present one replaces it whole.
type UpdateSiteRequest = metaapi.UpdateSiteRequest

// SiteServiceAPI is the contract a SiteService satisfies.
type SiteServiceAPI interface {
	List(opts *ListSitesOptions) *sdk.PageIterator[metamodel.Site, ListSitesOptions]
	ListPage(ctx context.Context, opts *ListSitesOptions) (sdk.ListResult[metamodel.Site], error)
	Get(ctx context.Context, slug string) (metamodel.Site, error)
	Create(ctx context.Context, req CreateSiteRequest) (metamodel.Site, error)
	Update(ctx context.Context, slug string, req UpdateSiteRequest) (metamodel.Site, error)
	Delete(ctx context.Context, slug string) error
	Publish(ctx context.Context, slug string) error
}

// SiteService manages an org's sites: what its custom domains serve. A site
// is keyed by its slug.
type SiteService struct{ c *sdk.Client }

var _ SiteServiceAPI = (*SiteService)(nil)

func (s *SiteService) List(opts *ListSitesOptions) *sdk.PageIterator[metamodel.Site, ListSitesOptions] {
	o := ListSitesOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListSitesOptions) (sdk.ListResult[metamodel.Site], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *SiteService) ListPage(ctx context.Context, opts *ListSitesOptions) (sdk.ListResult[metamodel.Site], error) {
	var out sdk.ListResult[metamodel.Site]
	err := s.c.DoWithQuery(ctx, http.MethodGet, sitesBasePath, opts, nil, &out)
	return out, err
}

func (s *SiteService) Get(ctx context.Context, slug string) (metamodel.Site, error) {
	var out metamodel.Site
	err := s.c.Do(ctx, http.MethodGet, sitesBasePath+"/"+url.PathEscape(slug), nil, &out)
	return out, err
}

func (s *SiteService) Create(ctx context.Context, req CreateSiteRequest) (metamodel.Site, error) {
	var out metamodel.Site
	err := s.c.Do(ctx, http.MethodPost, sitesBasePath, req, &out)
	return out, err
}

func (s *SiteService) Update(ctx context.Context, slug string, req UpdateSiteRequest) (metamodel.Site, error) {
	var out metamodel.Site
	err := s.c.Do(ctx, http.MethodPatch, sitesBasePath+"/"+url.PathEscape(slug), req, &out)
	return out, err
}

func (s *SiteService) Delete(ctx context.Context, slug string) error {
	return s.c.Do(ctx, http.MethodDelete, sitesBasePath+"/"+url.PathEscape(slug), nil, nil)
}

// Publish asks for the site to go live as it is saved now. It returns once
// the request is accepted; how the publish went shows on the site's
// PublishStatus afterwards.
func (s *SiteService) Publish(ctx context.Context, slug string) error {
	return s.c.Do(ctx, http.MethodPost, sitesBasePath+"/"+url.PathEscape(slug)+"/publish", nil, nil)
}
