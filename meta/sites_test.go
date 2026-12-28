package meta_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	metamodel "go.proteos.ai/model/meta"
	"go.proteos.ai/sdk/meta"
)

// A partial update sends only what it changes: an absent field would
// otherwise overwrite the stored one with nothing.
func TestSiteService_Update_SendsOnlyWhatChanges(t *testing.T) {
	var body []byte
	_, m := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPatch, r.Method)
		require.Equal(t, "/meta/v1/sites/marketing", r.URL.Path)
		body, _ = io.ReadAll(r.Body)
		_ = json.NewEncoder(w).Encode(metamodel.Site{Slug: "marketing", PublishMode: metamodel.SitePublishModeManual})
	})
	routes := []metamodel.SiteRoute{{Path: "/", PageSlug: "home"}}
	got, err := m.Sites.Update(context.Background(), "marketing", meta.UpdateSiteRequest{Routes: &routes})
	require.NoError(t, err)
	require.Equal(t, metamodel.SitePublishModeManual, got.PublishMode)
	require.JSONEq(t, `{"routes":[{"path":"/","page_slug":"home"}]}`, string(body))
}

func TestSiteService_ListPage_Filters(t *testing.T) {
	var seen string
	_, m := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		seen = r.URL.String()
		_, _ = w.Write([]byte(`{"meta":{"page":0,"page_size":10,"items_total":0,"pages_total":0},"data":[]}`))
	})
	_, err := m.Sites.ListPage(context.Background(), &meta.ListSitesOptions{
		ListOptions: meta.ListOptions{PageSize: 10},
		PublishMode: "manual",
	})
	require.NoError(t, err)
	require.Contains(t, seen, "/meta/v1/sites?")
	require.Contains(t, seen, "publish_mode=manual")
}
