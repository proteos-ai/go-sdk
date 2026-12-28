package conversation

import (
	"context"
	"net/http"
	"net/url"

	conversationmodel "go.proteos.ai/model/conversation"
	conversationapi "go.proteos.ai/model/conversation/api"
	sdk "go.proteos.ai/sdk"
)

// ConversationService reads and updates conversations: the thread, call or
// meeting that messages belong to.
type ConversationService struct{ c *sdk.Client }

func (s *ConversationService) Get(ctx context.Context, id string) (conversationmodel.Conversation, error) {
	var out conversationmodel.Conversation
	err := s.c.Do(ctx, http.MethodGet, conversationsBasePath+"/"+url.PathEscape(id), nil, &out)
	return out, err
}

func (s *ConversationService) List(opts *ListConversationsOptions) *sdk.PageIterator[conversationmodel.Conversation, ListConversationsOptions] {
	o := ListConversationsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListConversationsOptions) (sdk.ListResult[conversationmodel.Conversation], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *ConversationService) ListPage(ctx context.Context, opts *ListConversationsOptions) (sdk.ListResult[conversationmodel.Conversation], error) {
	var out sdk.ListResult[conversationmodel.Conversation]
	err := s.c.DoWithQuery(ctx, http.MethodGet, conversationsBasePath, opts, nil, &out)
	return out, err
}

func (s *ConversationService) Update(ctx context.Context, id string, req conversationapi.UpdateConversationRequest) (conversationmodel.Conversation, error) {
	var out conversationmodel.Conversation
	err := s.c.Do(ctx, http.MethodPatch, conversationsBasePath+"/"+url.PathEscape(id), req, &out)
	return out, err
}

// End closes a conversation.
func (s *ConversationService) End(ctx context.Context, id string) (conversationmodel.Conversation, error) {
	var out conversationmodel.Conversation
	err := s.c.Do(ctx, http.MethodPost, conversationsBasePath+"/"+url.PathEscape(id)+"/end", nil, &out)
	return out, err
}
