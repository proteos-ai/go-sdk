package conversation

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	conversationmodel "go.proteos.ai/model/conversation"
	conversationapi "go.proteos.ai/model/conversation/api"
	sdk "go.proteos.ai/sdk"
	"go.proteos.ai/sdk/internal/httpx"
)

const messagesBasePath = "/conversations/v1/messages"

// MessageService sends, drafts and reads messages. A send or a draft names
// its connection and recipients, or the message it replies to;
// conversation-service applies the sending rules, picks the sender and
// signature the request leaves open, and renders a named template.
type MessageService struct{ c *sdk.Client }

// Send sends a message now. A send the sending rules refuse fails with the
// rule's error; CheckSendEligibility asks beforehand without sending.
func (s *MessageService) Send(ctx context.Context, req conversationapi.SendMessageRequest) (conversationmodel.Message, error) {
	var out conversationmodel.Message
	err := s.c.Do(ctx, http.MethodPost, messagesBasePath+"/send", req, &out)
	return out, err
}

// SendOnce sends a message at most once per idempotency key: the first call
// with a key sends, and every later call of the organisation with the same
// key returns that first message as it stands by then (pending, sent or
// failed) without sending again. Use it where the call can be cut off and
// run again, with a key that names the send (a sequence enrollment and its
// step, not a random value per attempt).
//
// The request of a repeat is not compared with the first one. A send the
// server refused before it created a message (a validation error, a sending
// rule) used no key, so calling again evaluates it afresh. A message that
// failed at the provider stays the answer for its key; to try again, use a
// new key. The key is sent as the Idempotency-Key header and is at most
// conversationapi.IdempotencyKeyMaxLength characters.
func (s *MessageService) SendOnce(ctx context.Context, idempotencyKey string, req conversationapi.SendMessageRequest) (conversationmodel.Message, error) {
	if strings.TrimSpace(idempotencyKey) == "" {
		return conversationmodel.Message{}, fmt.Errorf("conversation: SendOnce needs an idempotency key")
	}
	var out conversationmodel.Message
	err := s.c.Do(ctx, http.MethodPost, messagesBasePath+"/send", req, &out,
		httpx.WithRequestHeader(conversationapi.IdempotencyKeyHeader, idempotencyKey))
	return out, err
}

// Draft stores an outbound message for a person to review. Nothing reaches
// the channel until SendDraft.
func (s *MessageService) Draft(ctx context.Context, req conversationapi.SendMessageRequest) (conversationmodel.Message, error) {
	var out conversationmodel.Message
	err := s.c.Do(ctx, http.MethodPost, messagesBasePath+"/draft", req, &out)
	return out, err
}

// UpdateDraft replaces what a person can edit on a draft.
func (s *MessageService) UpdateDraft(ctx context.Context, id string, req conversationapi.UpdateDraftRequest) (conversationmodel.Message, error) {
	var out conversationmodel.Message
	err := s.c.Do(ctx, http.MethodPut, messagesBasePath+"/"+url.PathEscape(id)+"/draft", req, &out)
	return out, err
}

// SendDraft sends a stored draft as it stands.
func (s *MessageService) SendDraft(ctx context.Context, id string) (conversationmodel.Message, error) {
	var out conversationmodel.Message
	err := s.c.Do(ctx, http.MethodPost, messagesBasePath+"/"+url.PathEscape(id)+"/send", nil, &out)
	return out, err
}

// RejectDraft declines a draft; it is kept and never sent.
func (s *MessageService) RejectDraft(ctx context.Context, id string) (conversationmodel.Message, error) {
	var out conversationmodel.Message
	err := s.c.Do(ctx, http.MethodPost, messagesBasePath+"/"+url.PathEscape(id)+"/reject", nil, &out)
	return out, err
}

func (s *MessageService) Get(ctx context.Context, id string) (conversationmodel.Message, error) {
	var out conversationmodel.Message
	err := s.c.Do(ctx, http.MethodGet, messagesBasePath+"/"+url.PathEscape(id), nil, &out)
	return out, err
}

// ListByConversation iterates the messages of one conversation.
func (s *MessageService) ListByConversation(conversationId string, opts *ListMessagesOptions) *sdk.PageIterator[conversationmodel.Message, ListMessagesOptions] {
	o := ListMessagesOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListMessagesOptions) (sdk.ListResult[conversationmodel.Message], error) {
		in.Page = page
		return s.ListByConversationPage(ctx, conversationId, &in)
	}, o)
}

func (s *MessageService) ListByConversationPage(ctx context.Context, conversationId string, opts *ListMessagesOptions) (sdk.ListResult[conversationmodel.Message], error) {
	var out sdk.ListResult[conversationmodel.Message]
	err := s.c.DoWithQuery(ctx, http.MethodGet, conversationsBasePath+"/"+url.PathEscape(conversationId)+"/messages", opts, nil, &out)
	return out, err
}

// CheckSendEligibility asks whether a send with this addressing may go out
// now and, when it may not, the earliest time it may. Nothing is sent or
// stored.
func (s *MessageService) CheckSendEligibility(ctx context.Context, req conversationapi.SendEligibilityRequest) (conversationmodel.SendEligibility, error) {
	var out conversationmodel.SendEligibility
	err := s.c.Do(ctx, http.MethodPost, messagesBasePath+"/send-eligibility", req, &out)
	return out, err
}
