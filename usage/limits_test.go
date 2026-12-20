package usage_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	sdk "go.proteos.ai/sdk"
	"go.proteos.ai/sdk/usage"
)

func newClient(t *testing.T, handler http.HandlerFunc) *usage.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := sdk.NewClient(sdk.WithBaseURL(server.URL), sdk.WithToken("token"))
	require.NoError(t, err)
	return usage.New(client)
}

func TestQuantitiesAsksForOneMeterAndUnwrapsTheAnswer(t *testing.T) {
	var asked string
	u := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		asked = r.Method + " " + r.URL.String()
		_, _ = w.Write([]byte(`{"data":[{"meter_key":"organization.child_orgs","dimensions":{"kind":"sandbox"},"period":"none","limit":3}]}`))
	})

	own, err := u.Limits.Quantities(context.Background(), usage.QuantitiesOptions{MeterKey: "organization.child_orgs"})
	require.NoError(t, err)
	require.Equal(t, "GET /usage/v1/limits/quantities?meter_key=organization.child_orgs", asked)
	require.Equal(t, []usage.LimitQuantity{{
		MeterKey: "organization.child_orgs", Dimensions: map[string]string{"kind": "sandbox"}, Period: "none", Limit: 3,
	}}, own)

	_, err = u.Limits.Quantities(context.Background(), usage.QuantitiesOptions{MeterKey: "organization.child_orgs", OrgID: "org-customer"})
	require.NoError(t, err)
	require.Equal(t, "GET /usage/v1/limits/quantities?meter_key=organization.child_orgs&org_id=org-customer", asked)
}

func TestContributionsOfACustomersOrgAreNamedWithOrgId(t *testing.T) {
	var asked []string
	var created map[string]any
	u := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Method+" "+r.URL.String())
		switch r.Method {
		case http.MethodPost:
			_ = json.NewDecoder(r.Body).Decode(&created)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":"limit-1","org_id":"org-customer","quantity":3}}`))
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			_, _ = w.Write([]byte(`{"data":[{"id":"limit-1","org_id":"org-customer"}]}`))
		}
	})
	ctx := context.Background()

	limit, err := u.Limits.Create(ctx, usage.CreateUsageLimitRequest{
		OrgID: "org-customer", MeterKey: "organization.child_orgs", Dimensions: map[string]string{"kind": "sandbox"},
		Period: "none", Quantity: 3,
	})
	require.NoError(t, err)
	require.Equal(t, "limit-1", limit.ID)
	require.Equal(t, "org-customer", created["org_id"])
	require.NotContains(t, created, "valid_until", "an open-ended contribution names no end")

	listed, err := u.Limits.Contributions(ctx, "org-customer")
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.NoError(t, u.Limits.Delete(ctx, "limit-1", "org-customer"))
	// The caller's own org needs no name.
	_, err = u.Limits.Contributions(ctx, "")
	require.NoError(t, err)

	require.Equal(t, []string{
		"POST /usage/v1/limits",
		"GET /usage/v1/limits/contributions?org_id=org-customer",
		"DELETE /usage/v1/limits/limit-1?org_id=org-customer",
		"GET /usage/v1/limits/contributions",
	}, asked)
}
