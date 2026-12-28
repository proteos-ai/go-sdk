package conversation

import (
	"context"
	"net/http"
	"net/url"

	conversationmodel "go.proteos.ai/model/conversation"
	conversationapi "go.proteos.ai/model/conversation/api"
	sdk "go.proteos.ai/sdk"
)

const connectionsBasePath = "/conversations/v1/connections"

// ConnectionService reads the mailboxes and channel accounts messages are
// sent from. These are conversation-service connections, not the connector
// platform's (go.proteos.ai/sdk/connectors).
type ConnectionService struct{ c *sdk.Client }

func (s *ConnectionService) Get(ctx context.Context, id string) (conversationmodel.Connection, error) {
	var out conversationmodel.Connection
	err := s.c.Do(ctx, http.MethodGet, connectionsBasePath+"/"+url.PathEscape(id), nil, &out)
	return out, err
}

func (s *ConnectionService) List(opts *ListConnectionsOptions) *sdk.PageIterator[conversationmodel.Connection, ListConnectionsOptions] {
	o := ListConnectionsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListConnectionsOptions) (sdk.ListResult[conversationmodel.Connection], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *ConnectionService) ListPage(ctx context.Context, opts *ListConnectionsOptions) (sdk.ListResult[conversationmodel.Connection], error) {
	var out sdk.ListResult[conversationmodel.Connection]
	err := s.c.DoWithQuery(ctx, http.MethodGet, connectionsBasePath, opts, nil, &out)
	return out, err
}

// ListSenders returns the addresses a sending-platform email connection can
// send from. The endpoint is not paginated.
func (s *ConnectionService) ListSenders(ctx context.Context, connectionId string) ([]conversationmodel.EmailSender, error) {
	var out conversationapi.GetManyConnectionSendersResponse
	err := s.c.Do(ctx, http.MethodGet, connectionsBasePath+"/"+url.PathEscape(connectionId)+"/senders", nil, &out)
	return out.Data, err
}
