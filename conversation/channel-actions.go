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

const channelActionsBasePath = "/conversations/v1/channel-actions"

// ChannelActionService performs what a channel offers besides messages, such
// as a LinkedIn invitation, profile visit or InMail.
type ChannelActionService struct{ c *sdk.Client }

func (s *ChannelActionService) Perform(ctx context.Context, req conversationapi.PerformChannelActionRequest) (conversationmodel.ChannelAction, error) {
	var out conversationmodel.ChannelAction
	err := s.c.Do(ctx, http.MethodPost, channelActionsBasePath, req, &out)
	return out, err
}

// PerformOnce performs an action at most once per idempotency key: the first
// call with a key performs it, and every later call of the organisation with
// the same key returns that first action as it stands by then, without
// reaching the provider again. Use it where the call can be cut off and run
// again, with a key that names the act (a sequence enrollment and its step,
// not a random value per attempt).
//
// The request of a repeat is not compared with the first one. A request the
// server refused before it created an action (a validation error, a sending
// rule, an invitation that is already open) used no key, so calling again
// evaluates it afresh. An action that failed at the provider stays the answer
// for its key; to try again, use a new key. The key is sent as the
// Idempotency-Key header and is at most
// conversationapi.IdempotencyKeyMaxLength characters.
func (s *ChannelActionService) PerformOnce(ctx context.Context, idempotencyKey string, req conversationapi.PerformChannelActionRequest) (conversationmodel.ChannelAction, error) {
	if strings.TrimSpace(idempotencyKey) == "" {
		return conversationmodel.ChannelAction{}, fmt.Errorf("conversation: PerformOnce needs an idempotency key")
	}
	var out conversationmodel.ChannelAction
	err := s.c.Do(ctx, http.MethodPost, channelActionsBasePath, req, &out,
		httpx.WithRequestHeader(conversationapi.IdempotencyKeyHeader, idempotencyKey))
	return out, err
}

// Cancel withdraws an action that has not completed, such as a pending
// invitation.
func (s *ChannelActionService) Cancel(ctx context.Context, id string) (conversationmodel.ChannelAction, error) {
	var out conversationmodel.ChannelAction
	err := s.c.Do(ctx, http.MethodPost, channelActionsBasePath+"/"+url.PathEscape(id)+"/cancel", nil, &out)
	return out, err
}

func (s *ChannelActionService) Get(ctx context.Context, id string) (conversationmodel.ChannelAction, error) {
	var out conversationmodel.ChannelAction
	err := s.c.Do(ctx, http.MethodGet, channelActionsBasePath+"/"+url.PathEscape(id), nil, &out)
	return out, err
}

func (s *ChannelActionService) List(opts *ListChannelActionsOptions) *sdk.PageIterator[conversationmodel.ChannelAction, ListChannelActionsOptions] {
	o := ListChannelActionsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListChannelActionsOptions) (sdk.ListResult[conversationmodel.ChannelAction], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *ChannelActionService) ListPage(ctx context.Context, opts *ListChannelActionsOptions) (sdk.ListResult[conversationmodel.ChannelAction], error) {
	var out sdk.ListResult[conversationmodel.ChannelAction]
	err := s.c.DoWithQuery(ctx, http.MethodGet, channelActionsBasePath, opts, nil, &out)
	return out, err
}
