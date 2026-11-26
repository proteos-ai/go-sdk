package conversation_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	conversationmodel "go.proteos.ai/model/conversation"
	conversationapi "go.proteos.ai/model/conversation/api"
)

type seenRequest struct{ method, path, query, body string }

func TestMessageTemplateService_Paths(t *testing.T) {
	var seen []seenRequest
	s := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		seen = append(seen, seenRequest{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, string(raw)})
		switch {
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Query().Has("page"):
			// One row per page of each listing, so the two listings are told apart.
			id := "tpl-current"
			if r.URL.Query().Get("is_archived") == "true" {
				id = "tpl-archived"
			}
			_, _ = w.Write([]byte(`{"meta":{"page":0,"page_size":100,"items_total":1,"pages_total":1},"data":[{"id":"` + id + `"}]}`))
		case r.URL.Path == "/conversations/v1/message-templates/render":
			_, _ = w.Write([]byte(`{"subject":"Hi Ada","html":"","text":"Hi Ada","signature":{"id":"sig-1","name":"Own","html":"","text":"Tonio"}}`))
		default:
			_ = json.NewEncoder(w).Encode(conversationmodel.MessageTemplate{Id: "tpl-1", Key: "welcome", Name: "Welcome"})
		}
	})
	ctx := context.Background()
	last := func() seenRequest { return seen[len(seen)-1] }

	got, err := s.MessageTemplates.Get(ctx, "welcome")
	require.NoError(t, err)
	require.Equal(t, "tpl-1", got.Id)
	require.Equal(t, seenRequest{http.MethodGet, "/conversations/v1/message-templates/welcome", "", ""}, last())

	_, err = s.MessageTemplates.UpsertByKey(ctx, "welcome", conversationapi.CreateMessageTemplateRequest{Name: "Welcome", Text: "Hi", ModuleSlug: "mailing"})
	require.NoError(t, err)
	require.Equal(t, http.MethodPut, last().method)
	require.Equal(t, "/conversations/v1/message-templates/welcome", last().path)
	require.JSONEq(t, `{"key":"welcome","name":"Welcome","text":"Hi","module_slug":"mailing"}`, last().body)

	// A delete by key resolves the id first: the endpoint deletes by id.
	seen = nil
	require.NoError(t, s.MessageTemplates.DeleteByKey(ctx, "welcome"))
	require.Len(t, seen, 2)
	require.Equal(t, seenRequest{http.MethodGet, "/conversations/v1/message-templates/welcome", "", ""}, seen[0])
	require.Equal(t, seenRequest{http.MethodDelete, "/conversations/v1/message-templates/tpl-1", "", ""}, seen[1])

	rendered, err := s.MessageTemplates.Render(ctx, conversationapi.RenderMessageTemplateRequest{
		Template: "welcome", Variables: map[string]any{"contact": map[string]any{"first_name": "Ada"}}})
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, last().method)
	require.JSONEq(t, `{"template":"welcome","variables":{"contact":{"first_name":"Ada"}}}`, last().body)
	require.Equal(t, "Hi Ada", rendered.Subject)
	require.NotNil(t, rendered.Signature)
	require.Equal(t, "sig-1", rendered.Signature.Id)

	// Module state needs archived templates too, which the list leaves out by default.
	all, err := s.MessageTemplates.ListAllOfModule(ctx, "mailing")
	require.NoError(t, err)
	require.Len(t, all, 2)
	require.Equal(t, "tpl-current", all[0].Id)
	require.Equal(t, "tpl-archived", all[1].Id)
}
