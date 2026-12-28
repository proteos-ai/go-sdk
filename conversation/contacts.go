package conversation

import (
	"context"
	"net/http"

	conversationmodel "go.proteos.ai/model/conversation"
	sdk "go.proteos.ai/sdk"
)

const contactsBasePath = "/conversations/v1/contacts"

// ContactService finds the people conversations are held with.
type ContactService struct{ c *sdk.Client }

func (s *ContactService) Search(opts *SearchContactsOptions) *sdk.PageIterator[conversationmodel.Contact, SearchContactsOptions] {
	o := SearchContactsOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in SearchContactsOptions) (sdk.ListResult[conversationmodel.Contact], error) {
		in.Page = page
		return s.SearchPage(ctx, &in)
	}, o)
}

func (s *ContactService) SearchPage(ctx context.Context, opts *SearchContactsOptions) (sdk.ListResult[conversationmodel.Contact], error) {
	var out sdk.ListResult[conversationmodel.Contact]
	err := s.c.DoWithQuery(ctx, http.MethodGet, contactsBasePath, opts, nil, &out)
	return out, err
}
