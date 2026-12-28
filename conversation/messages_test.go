package conversation_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	conversationapi "go.proteos.ai/model/conversation/api"
	"go.proteos.ai/sdk/conversation"
)

// recordingClient answers every request with body and records what it saw.
func recordingClient(t *testing.T, body string) (*conversation.Client, *[]seenRequest) {
	t.Helper()
	seen := &[]seenRequest{}
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		*seen = append(*seen, seenRequest{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, string(raw)})
		_, _ = w.Write([]byte(body))
	})
	return client, seen
}

func TestMessageService_Paths(t *testing.T) {
	s, seen := recordingClient(t, `{"id":"msg-1"}`)
	ctx := context.Background()
	last := func() seenRequest { return (*seen)[len(*seen)-1] }

	sent, err := s.Messages.Send(ctx, conversationapi.SendMessageRequest{
		ConnectionId: "conn-1", Template: "welcome", Variables: map[string]any{"first_name": "Ada"}})
	require.NoError(t, err)
	require.Equal(t, "msg-1", sent.Id)
	require.Equal(t, http.MethodPost, last().method)
	require.Equal(t, "/conversations/v1/messages/send", last().path)
	require.Contains(t, last().body, `"connection_id":"conn-1"`)
	require.Contains(t, last().body, `"template":"welcome"`)

	_, err = s.Messages.Draft(ctx, conversationapi.SendMessageRequest{ConnectionId: "conn-1"})
	require.NoError(t, err)
	require.Equal(t, "/conversations/v1/messages/draft", last().path)

	subject := "New subject"
	_, err = s.Messages.UpdateDraft(ctx, "msg-1", conversationapi.UpdateDraftRequest{Subject: &subject})
	require.NoError(t, err)
	require.Equal(t, http.MethodPut, last().method)
	require.Equal(t, "/conversations/v1/messages/msg-1/draft", last().path)
	require.Contains(t, last().body, `"subject":"New subject"`)

	_, err = s.Messages.SendDraft(ctx, "msg-1")
	require.NoError(t, err)
	require.Equal(t, seenRequest{http.MethodPost, "/conversations/v1/messages/msg-1/send", "", ""}, last())

	_, err = s.Messages.RejectDraft(ctx, "msg-1")
	require.NoError(t, err)
	require.Equal(t, seenRequest{http.MethodPost, "/conversations/v1/messages/msg-1/reject", "", ""}, last())

	got, err := s.Messages.Get(ctx, "msg/1")
	require.NoError(t, err)
	require.Equal(t, "msg-1", got.Id)
	require.Equal(t, seenRequest{http.MethodGet, "/conversations/v1/messages/msg%2F1", "", ""}, last())
}

func TestMessageService_CheckSendEligibility(t *testing.T) {
	s, seen := recordingClient(t, `{}`)

	_, err := s.Messages.CheckSendEligibility(context.Background(), conversationapi.SendEligibilityRequest{ConnectionId: "conn-1"})
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, (*seen)[0].method)
	require.Equal(t, "/conversations/v1/messages/send-eligibility", (*seen)[0].path)
	require.Contains(t, (*seen)[0].body, `"connection_id":"conn-1"`)
}

// The messages of a conversation hang off the conversation, not off
// /messages, and the iterator has to walk every page.
func TestMessageService_ListByConversation(t *testing.T) {
	var seen []seenRequest
	s := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, seenRequest{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, ""})
		id := "msg-page-" + r.URL.Query().Get("page")
		_, _ = w.Write([]byte(`{"meta":{"page":` + r.URL.Query().Get("page") + `,"page_size":1,"items_total":2,"pages_total":2},"data":[{"id":"` + id + `"}]}`))
	})

	messages, err := s.Messages.ListByConversation("conv-1", &conversation.ListMessagesOptions{
		ListOptions: conversation.ListOptions{PageSize: 1}, Direction: "outbound"}).All(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{"msg-page-0", "msg-page-1"}, []string{messages[0].Id, messages[1].Id})
	require.Len(t, seen, 2)
	require.Equal(t, "/conversations/v1/conversations/conv-1/messages", seen[0].path)
	require.Equal(t, "direction=outbound&page=0&page_size=1", seen[0].query)
	require.Equal(t, "direction=outbound&page=1&page_size=1", seen[1].query)
}

func TestChannelActionService_Paths(t *testing.T) {
	s, seen := recordingClient(t, `{"id":"act-1"}`)
	ctx := context.Background()
	last := func() seenRequest { return (*seen)[len(*seen)-1] }

	performed, err := s.ChannelActions.Perform(ctx, conversationapi.PerformChannelActionRequest{ConnectionId: "conn-1"})
	require.NoError(t, err)
	require.Equal(t, "act-1", performed.Id)
	require.Equal(t, http.MethodPost, last().method)
	require.Equal(t, "/conversations/v1/channel-actions", last().path)
	require.Contains(t, last().body, `"connection_id":"conn-1"`)

	_, err = s.ChannelActions.Cancel(ctx, "act-1")
	require.NoError(t, err)
	require.Equal(t, seenRequest{http.MethodPost, "/conversations/v1/channel-actions/act-1/cancel", "", ""}, last())

	_, err = s.ChannelActions.Get(ctx, "act-1")
	require.NoError(t, err)
	require.Equal(t, seenRequest{http.MethodGet, "/conversations/v1/channel-actions/act-1", "", ""}, last())
}

func TestChannelActionService_ListPage(t *testing.T) {
	s, seen := recordingClient(t, emptyPage)

	_, err := s.ChannelActions.ListPage(context.Background(), &conversation.ListChannelActionsOptions{
		ListOptions: conversation.ListOptions{PageSize: 50}, ActionType: "invitation", ContactId: "c-1"})
	require.NoError(t, err)
	require.Equal(t, "/conversations/v1/channel-actions", (*seen)[0].path)
	require.Equal(t, "action_type=invitation&contact_id=c-1&page=0&page_size=50", (*seen)[0].query)
}

func TestConversationService_Paths(t *testing.T) {
	s, seen := recordingClient(t, `{"id":"conv-1"}`)
	ctx := context.Background()
	last := func() seenRequest { return (*seen)[len(*seen)-1] }

	got, err := s.Conversations.Get(ctx, "conv-1")
	require.NoError(t, err)
	require.Equal(t, "conv-1", got.Id)
	require.Equal(t, seenRequest{http.MethodGet, "/conversations/v1/conversations/conv-1", "", ""}, last())

	outcome := "meeting_booked"
	_, err = s.Conversations.Update(ctx, "conv-1", conversationapi.UpdateConversationRequest{OutcomeKey: &outcome})
	require.NoError(t, err)
	require.Equal(t, http.MethodPatch, last().method)
	require.Equal(t, "/conversations/v1/conversations/conv-1", last().path)
	require.JSONEq(t, `{"outcome_key":"meeting_booked"}`, last().body)

	_, err = s.Conversations.End(ctx, "conv-1")
	require.NoError(t, err)
	require.Equal(t, seenRequest{http.MethodPost, "/conversations/v1/conversations/conv-1/end", "", ""}, last())
}

func TestConversationService_ListPage(t *testing.T) {
	s, seen := recordingClient(t, emptyPage)

	_, err := s.Conversations.ListPage(context.Background(), &conversation.ListConversationsOptions{
		ContactId: "c-1", UpdatedAfter: "2026-12-01T00:00:00Z"})
	require.NoError(t, err)
	require.Equal(t, "/conversations/v1/conversations", (*seen)[0].path)
	require.Equal(t, "contact_id=c-1&page=0&page_size=0&updated_after=2026-12-01T00%3A00%3A00Z", (*seen)[0].query)
}

func TestConnectionService_Paths(t *testing.T) {
	s, seen := recordingClient(t, `{"id":"conn-1"}`)
	ctx := context.Background()

	got, err := s.Connections.Get(ctx, "conn-1")
	require.NoError(t, err)
	require.Equal(t, "conn-1", got.Id)
	require.Equal(t, seenRequest{http.MethodGet, "/conversations/v1/connections/conn-1", "", ""}, (*seen)[0])
}

func TestConnectionService_ListPage(t *testing.T) {
	s, seen := recordingClient(t, emptyPage)

	_, err := s.Connections.ListPage(context.Background(), &conversation.ListConnectionsOptions{Channel: "email", Permission: "write"})
	require.NoError(t, err)
	require.Equal(t, "/conversations/v1/connections", (*seen)[0].path)
	require.Equal(t, "channel=email&page=0&page_size=0&permission=write", (*seen)[0].query)
}

// The senders endpoint wraps its rows in {data} without paging; the method
// hands back the rows.
func TestConnectionService_ListSenders(t *testing.T) {
	s, seen := recordingClient(t, `{"data":[{"address_id":"addr-1"},{"address_id":"addr-2"}]}`)

	senders, err := s.Connections.ListSenders(context.Background(), "conn-1")
	require.NoError(t, err)
	require.Len(t, senders, 2)
	require.Equal(t, seenRequest{http.MethodGet, "/conversations/v1/connections/conn-1/senders", "", ""}, (*seen)[0])
}

func TestToneProfileService_Resolve(t *testing.T) {
	s, seen := recordingClient(t, `{"id":"tone-1"}`)

	profile, err := s.ToneProfiles.Resolve(context.Background(), conversation.ResolveToneProfileOptions{OwnedById: "user-1", Channel: "email"})
	require.NoError(t, err)
	require.Equal(t, "tone-1", profile.Id)
	require.Equal(t, seenRequest{http.MethodGet, "/conversations/v1/tone-profiles/resolve", "channel=email&owned_by_id=user-1", ""}, (*seen)[0])
}

func TestConversationBriefService_Create(t *testing.T) {
	s, seen := recordingClient(t, `{"id":"brief-1"}`)

	brief, err := s.ConversationBriefs.Create(context.Background(), conversationapi.CreateConversationBriefRequest{Subject: "Renewal call"})
	require.NoError(t, err)
	require.Equal(t, "brief-1", brief.Id)
	require.Equal(t, http.MethodPost, (*seen)[0].method)
	require.Equal(t, "/conversations/v1/conversation-briefs", (*seen)[0].path)
	require.Contains(t, (*seen)[0].body, `"subject":"Renewal call"`)
}

func TestContactService_SearchPage(t *testing.T) {
	s, seen := recordingClient(t, `{"meta":{"page":0,"page_size":100,"items_total":1,"pages_total":1},"data":[{"id":"c-1"}]}`)

	contacts, err := s.Contacts.SearchPage(context.Background(), &conversation.SearchContactsOptions{Q: "ada@example.com"})
	require.NoError(t, err)
	require.Equal(t, "c-1", contacts.Data[0].Id)
	require.Equal(t, "/conversations/v1/contacts", (*seen)[0].path)
	require.Equal(t, "page=0&page_size=0&q=ada%40example.com", (*seen)[0].query)
}
