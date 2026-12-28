package conversation_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	conversationmodel "go.proteos.ai/model/conversation"
	conversationapi "go.proteos.ai/model/conversation/api"
)

// keyedRequest is what the server saw of one request: where it went and the
// Idempotency-Key header it carried (present or not).
type keyedRequest struct {
	method, path, body string
	keys               []string
}

func TestMessageService_SendOnce_SendsTheIdempotencyKey(t *testing.T) {
	var seen []keyedRequest
	s := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		seen = append(seen, keyedRequest{r.Method, r.URL.EscapedPath(), string(raw), r.Header.Values("Idempotency-Key")})
		_, _ = w.Write([]byte(`{"id":"msg-1","status":"sent"}`))
	})
	ctx := context.Background()

	sent, err := s.Messages.SendOnce(ctx, "enrollment-1:step-2", conversationapi.SendMessageRequest{ConnectionId: "conn-1", IsAutomated: true})
	require.NoError(t, err)
	require.Equal(t, "msg-1", sent.Id)
	require.Len(t, seen, 1)
	require.Equal(t, http.MethodPost, seen[0].method)
	require.Equal(t, "/conversations/v1/messages/send", seen[0].path)
	require.Equal(t, []string{"enrollment-1:step-2"}, seen[0].keys)
	require.Contains(t, seen[0].body, `"connection_id":"conn-1"`)
	require.Contains(t, seen[0].body, `"is_automated":true`)

	// A plain Send carries no key, and says nothing about automation.
	_, err = s.Messages.Send(ctx, conversationapi.SendMessageRequest{ConnectionId: "conn-1"})
	require.NoError(t, err)
	require.Empty(t, seen[1].keys)
	require.NotContains(t, seen[1].body, "is_automated")

	// Without a key the call would be an ordinary send that a retry repeats:
	// it fails before anything is sent.
	for _, key := range []string{"", "   "} {
		_, err = s.Messages.SendOnce(ctx, key, conversationapi.SendMessageRequest{ConnectionId: "conn-1"})
		require.ErrorContains(t, err, "SendOnce needs an idempotency key")
	}
	require.Len(t, seen, 2)
}

func TestChannelActionService_PerformOnce_SendsTheIdempotencyKey(t *testing.T) {
	var seen []keyedRequest
	s := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		seen = append(seen, keyedRequest{r.Method, r.URL.EscapedPath(), string(raw), r.Header.Values("Idempotency-Key")})
		_, _ = w.Write([]byte(`{"id":"action-1","status":"performed"}`))
	})
	ctx := context.Background()
	request := conversationapi.PerformChannelActionRequest{ConnectionId: "conn-1", ActionType: conversationmodel.ChannelActionTypeProfileVisit}

	action, err := s.ChannelActions.PerformOnce(ctx, "enrollment-1:visit", request)
	require.NoError(t, err)
	require.Equal(t, "action-1", action.Id)
	require.Len(t, seen, 1)
	require.Equal(t, http.MethodPost, seen[0].method)
	require.Equal(t, "/conversations/v1/channel-actions", seen[0].path)
	require.Equal(t, []string{"enrollment-1:visit"}, seen[0].keys)
	require.Contains(t, seen[0].body, `"action_type":"profile_visit"`)

	_, err = s.ChannelActions.Perform(ctx, request)
	require.NoError(t, err)
	require.Empty(t, seen[1].keys)

	_, err = s.ChannelActions.PerformOnce(ctx, " ", request)
	require.ErrorContains(t, err, "PerformOnce needs an idempotency key")
	require.Len(t, seen, 2)
}
