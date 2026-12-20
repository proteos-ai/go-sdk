package data

import (
	"context"
	"net/http"

	sdk "go.proteos.ai/sdk"
)

// TenantService answers for the org the client's token acts in.
type TenantService struct{ c *sdk.Client }

// Get says whether the org has its data schema.
func (s *TenantService) Get(ctx context.Context) (Tenant, error) {
	var out Tenant
	err := s.c.Do(ctx, http.MethodGet, "/data/v1/tenant", nil, &out)
	return out, err
}
