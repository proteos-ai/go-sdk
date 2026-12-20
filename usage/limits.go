package usage

import (
	"context"
	"net/http"
	"net/url"

	sdk "go.proteos.ai/sdk"
)

// LimitService reads how much an org is allowed and manages its stored
// contributions.
type LimitService struct{ c *sdk.Client }

// Quantities returns how much the org is allowed on one meter now, one
// quantity per dimension set the meter is limited on. It does not measure
// usage. Any authenticated caller may ask about its own org.
func (s *LimitService) Quantities(ctx context.Context, opts QuantitiesOptions) ([]LimitQuantity, error) {
	var out dataOf[[]LimitQuantity]
	err := s.c.DoWithQuery(ctx, http.MethodGet, basePath+"/limits/quantities", opts, nil, &out)
	return out.Data, err
}

// Contributions lists an org's stored contributions, active or not. orgID
// empty is the caller's own org.
func (s *LimitService) Contributions(ctx context.Context, orgID string) ([]UsageLimit, error) {
	var out dataOf[[]UsageLimit]
	err := s.c.DoWithQuery(ctx, http.MethodGet, basePath+"/limits/contributions", orgOption{OrgID: orgID}, nil, &out)
	return out.Data, err
}

// Create adds a manual contribution. Platform admins only.
func (s *LimitService) Create(ctx context.Context, in CreateUsageLimitRequest) (UsageLimit, error) {
	var out dataOf[UsageLimit]
	err := s.c.Do(ctx, http.MethodPost, basePath+"/limits", in, &out)
	return out.Data, err
}

// Delete removes a contribution of the org. Platform admins only. orgID
// empty is the caller's own org.
func (s *LimitService) Delete(ctx context.Context, id string, orgID string) error {
	return s.c.DoWithQuery(ctx, http.MethodDelete, basePath+"/limits/"+url.PathEscape(id), orgOption{OrgID: orgID}, nil, nil)
}
