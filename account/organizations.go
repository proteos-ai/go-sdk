package account

import (
	"context"
	"net/http"

	sdk "go.proteos.ai/sdk"
)

const organizationsBasePath = "/accounts/v1/organizations"

// OrganizationServiceAPI is the contract an OrganizationService satisfies.
type OrganizationServiceAPI interface {
	List(opts *ListOrganizationsOptions) *sdk.PageIterator[Organization, ListOrganizationsOptions]
	ListPage(ctx context.Context, opts *ListOrganizationsOptions) (sdk.ListResult[Organization], error)
	Get(ctx context.Context, id string) (Organization, error)
	Create(ctx context.Context, req CreateOrganizationRequest) (Organization, error)
	Update(ctx context.Context, id string, req UpdateOrganizationRequest) (Organization, error)
	Delete(ctx context.Context, id string, opts *DeleteOrganizationOptions) (OrganizationTeardown, error)
	GetTeardown(ctx context.Context, id string) (OrganizationTeardown, error)
	Reopen(ctx context.Context, id string) (OrganizationTeardown, error)
}

// OrganizationService manages organizations.
type OrganizationService struct{ c *sdk.Client }

var _ OrganizationServiceAPI = (*OrganizationService)(nil)

func (s *OrganizationService) List(opts *ListOrganizationsOptions) *sdk.PageIterator[Organization, ListOrganizationsOptions] {
	o := ListOrganizationsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListOrganizationsOptions) (sdk.ListResult[Organization], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *OrganizationService) ListPage(ctx context.Context, opts *ListOrganizationsOptions) (sdk.ListResult[Organization], error) {
	var out sdk.ListResult[Organization]
	err := s.c.DoWithQuery(ctx, http.MethodGet, organizationsBasePath, opts, nil, &out)
	return out, err
}

func (s *OrganizationService) Get(ctx context.Context, id string) (Organization, error) {
	var out Organization
	err := s.c.Do(ctx, http.MethodGet, organizationsBasePath+"/"+id, nil, &out)
	return out, err
}

func (s *OrganizationService) Create(ctx context.Context, req CreateOrganizationRequest) (Organization, error) {
	var out Organization
	err := s.c.Do(ctx, http.MethodPost, organizationsBasePath, req, &out)
	return out, err
}

func (s *OrganizationService) Update(ctx context.Context, id string, req UpdateOrganizationRequest) (Organization, error) {
	var out Organization
	err := s.c.Do(ctx, http.MethodPatch, organizationsBasePath+"/"+id, req, &out)
	return out, err
}

// Delete starts the deletion of an organization and returns once the org is
// closed. The data of a staging or sandbox org is deleted after that, in the
// background, and nothing brings it back; an admin of the org it belongs to
// may delete it. A production org is for platform admins: it stays closed for
// a wait first, 14 days unless the platform is set up otherwise, and Reopen
// brings it back until then. opts.SkipWait deletes its data at once.
func (s *OrganizationService) Delete(ctx context.Context, id string, opts *DeleteOrganizationOptions) (OrganizationTeardown, error) {
	var out OrganizationTeardown
	var query any
	if opts != nil {
		query = opts
	}
	err := s.c.DoWithQuery(ctx, http.MethodDelete, organizationsBasePath+"/"+id, query, nil, &out)
	return out, err
}

// GetTeardown reads how far an organization's deletion is, and which service
// it waits on. An admin of the org it belongs to reads it until the org is
// gone, and gets a not-found error after that; a platform admin reads a
// finished one too.
func (s *OrganizationService) GetTeardown(ctx context.Context, id string) (OrganizationTeardown, error) {
	var out OrganizationTeardown
	err := s.c.Do(ctx, http.MethodGet, organizationsBasePath+"/"+id+"/teardown", nil, &out)
	return out, err
}

// Reopen puts an organization back in use that is closed and waits to be
// deleted: its members and API keys have access again, with the roles they
// had. Platform admins only. Once the wait is over the data is going, and
// Reopen fails with a conflict.
func (s *OrganizationService) Reopen(ctx context.Context, id string) (OrganizationTeardown, error) {
	var out OrganizationTeardown
	err := s.c.Do(ctx, http.MethodPost, organizationsBasePath+"/"+id+"/reopen", nil, &out)
	return out, err
}
