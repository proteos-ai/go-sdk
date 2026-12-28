package account_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	sdk "go.proteos.ai/sdk"
	"go.proteos.ai/sdk/account"
)

func TestOrganizationService_Get(t *testing.T) {
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/accounts/v1/organizations/org-1", r.URL.Path)
		_ = json.NewEncoder(w).Encode(account.Organization{ID: "org-1", Name: "Acme"})
	})
	got, err := a.Organizations.Get(context.Background(), "org-1")
	require.NoError(t, err)
	require.Equal(t, "Acme", got.Name)
}

func TestOrganizationService_NotFound(t *testing.T) {
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	_, err := a.Organizations.Get(context.Background(), "missing")
	require.True(t, sdk.IsNotFound(err))
}

func TestOrganizationService_ListPage(t *testing.T) {
	var seen string
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.String()
		_, _ = w.Write([]byte(`{"meta":{"page":0,"page_size":10,"items_total":1,"pages_total":1},"data":[{"id":"org-1","name":"Acme"}]}`))
	})
	res, err := a.Organizations.ListPage(context.Background(), &account.ListOrganizationsOptions{
		ListOptions: account.ListOptions{Page: 0, PageSize: 10},
		Name:        "Acme",
	})
	require.NoError(t, err)
	require.Equal(t, 1, len(res.Data))
	require.Contains(t, seen, "name=Acme")
}

func TestOrganizationService_Create(t *testing.T) {
	var body []byte
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		body, _ = io.ReadAll(r.Body)
		_ = json.NewEncoder(w).Encode(account.Organization{ID: "org-1", Name: "Acme"})
	})
	_, err := a.Organizations.Create(context.Background(), account.CreateOrganizationRequest{Name: "Acme"})
	require.NoError(t, err)
	require.Contains(t, string(body), `"name":"Acme"`)
}

func TestOrganizationService_Update(t *testing.T) {
	var body []byte
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPatch, r.Method)
		require.Equal(t, "/accounts/v1/organizations/org-1", r.URL.Path)
		body, _ = io.ReadAll(r.Body)
		_ = json.NewEncoder(w).Encode(account.Organization{ID: "org-1", Name: "Acme Inc"})
	})
	name := "Acme Inc"
	_, err := a.Organizations.Update(context.Background(), "org-1", account.UpdateOrganizationRequest{Name: &name})
	require.NoError(t, err)
	require.Contains(t, string(body), `"name":"Acme Inc"`)
	require.NotContains(t, string(body), `"description"`)
}

// A delete is accepted once the org is closed, and answers with how far the
// teardown is.
func TestOrganizationService_Delete(t *testing.T) {
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		require.Equal(t, "/accounts/v1/organizations/org-1", r.URL.Path)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"org_id":"org-1","stage":"purging","services":[{"name":"data-service","state":"pending"}],"started_at":"2026-12-28T10:00:00Z","closed_at":"2026-12-28T10:00:01Z"}`))
	})
	teardown, err := a.Organizations.Delete(context.Background(), "org-1", nil)
	require.NoError(t, err)
	require.Equal(t, account.OrganizationTeardownStagePurging, teardown.Stage)
	require.NotNil(t, teardown.ClosedAt)
	require.Equal(t, []account.OrganizationTeardownService{{Name: "data-service", State: account.OrganizationTeardownServicePending}}, teardown.Services)
}

// A production org waits before its data goes; skipping the wait is a query
// parameter, and absent unless asked for.
func TestOrganizationService_DeleteSkippingTheWait(t *testing.T) {
	var queries []string
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		queries = append(queries, r.URL.RawQuery)
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"org_id":"org-1","stage":"waiting","services":[],"started_at":"2026-12-28T10:00:00Z","purge_at":"2027-01-11T10:00:00Z"}`))
	})
	teardown, err := a.Organizations.Delete(context.Background(), "org-1", &account.DeleteOrganizationOptions{})
	require.NoError(t, err)
	require.Equal(t, account.OrganizationTeardownStageWaiting, teardown.Stage)
	require.NotNil(t, teardown.PurgeAt)
	_, err = a.Organizations.Delete(context.Background(), "org-1", &account.DeleteOrganizationOptions{SkipWait: true})
	require.NoError(t, err)
	require.Equal(t, []string{"", "skip_wait=true"}, queries)
}

func TestOrganizationService_Reopen(t *testing.T) {
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/accounts/v1/organizations/org-1/reopen", r.URL.Path)
		_, _ = w.Write([]byte(`{"org_id":"org-1","stage":"reopened","services":[],"started_at":"2026-12-28T10:00:00Z"}`))
	})
	teardown, err := a.Organizations.Reopen(context.Background(), "org-1")
	require.NoError(t, err)
	require.Equal(t, account.OrganizationTeardownStageReopened, teardown.Stage)
	require.Nil(t, teardown.PurgeAt)
}

func TestOrganizationService_GetTeardown(t *testing.T) {
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/accounts/v1/organizations/org-1/teardown", r.URL.Path)
		_, _ = w.Write([]byte(`{"org_id":"org-1","stage":"purging","services":[{"name":"agent-service","state":"purging","last_error":"sandbox sb-1: 500"}],"started_at":"2026-12-28T10:00:00Z"}`))
	})
	teardown, err := a.Organizations.GetTeardown(context.Background(), "org-1")
	require.NoError(t, err)
	require.Equal(t, "org-1", teardown.OrgID)
	require.Equal(t, "sandbox sb-1: 500", teardown.Services[0].LastError)
	require.Nil(t, teardown.ClosedAt)
}

func TestOrganizationService_List_Iterates(t *testing.T) {
	_, a := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		page := queryPage(r)
		body := fmt.Sprintf(`{"meta":{"page":%d,"page_size":1,"items_total":1,"pages_total":1},"data":[{"id":"org-1","name":"Acme"}]}`, page)
		_, _ = w.Write([]byte(body))
	})
	all, err := a.Organizations.List(nil).All(context.Background())
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Equal(t, "Acme", all[0].Name)
}
