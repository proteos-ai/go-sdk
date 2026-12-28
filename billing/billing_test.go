package billing_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	sdk "go.proteos.ai/sdk"
	"go.proteos.ai/sdk/billing"
)

// A fractional quantity must reach the server as the exact decimal, not a
// float rendering of it.
func TestCreateCreditGrantSendsTheExactQuantity(t *testing.T) {
	var asked, body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.Method + " " + r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"data":{"id":"grant-1","org_id":"org-customer","status":"active","quantity":1000.0001,"remaining":1000.0001}}`))
	}))
	t.Cleanup(server.Close)
	client, err := sdk.NewClient(sdk.WithBaseURL(server.URL), sdk.WithToken("token"))
	require.NoError(t, err)

	grant, err := billing.New(client).CreditGrants.Create(context.Background(), billing.CreateCreditGrantRequest{
		OrgID: "org-customer", Description: "Commitment tier", Quantity: "1000.0001",
		Source: billing.CreditSource{Type: billing.CreditSourceManual},
	})
	require.NoError(t, err)
	require.Equal(t, "POST /billing/v1/credit-grants", asked)
	require.JSONEq(t, `{"org_id":"org-customer","description":"Commitment tier","quantity":1000.0001,"source":{"type":"manual"}}`, body)
	require.Contains(t, body, `"quantity":1000.0001`)
	require.Equal(t, "1000.0001", grant.Remaining.String())
}
