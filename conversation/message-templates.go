package conversation

import (
	"context"
	"net/http"
	"net/url"

	conversationmodel "go.proteos.ai/model/conversation"
	conversationapi "go.proteos.ai/model/conversation/api"
	sdk "go.proteos.ai/sdk"
)

const messageTemplatesBasePath = "/conversations/v1/message-templates"

// MessageTemplateService manages the org's message templates — reusable
// messages and snippets whose subject and body are Liquid templates,
// deployable via `pro module deploy` (message-templates/<key>.json).
type MessageTemplateService struct{ c *sdk.Client }

func (s *MessageTemplateService) List(opts *ListMessageTemplatesOptions) *sdk.PageIterator[conversationmodel.MessageTemplate, ListMessageTemplatesOptions] {
	o := ListMessageTemplatesOptions{}
	if opts != nil {
		o = *opts
	}
	if o.PageSize == 0 {
		o.PageSize = sdk.DefaultPageSize
	}
	return sdk.NewPageIterator(func(ctx context.Context, page int, in ListMessageTemplatesOptions) (sdk.ListResult[conversationmodel.MessageTemplate], error) {
		in.Page = page
		return s.ListPage(ctx, &in)
	}, o)
}

func (s *MessageTemplateService) ListPage(ctx context.Context, opts *ListMessageTemplatesOptions) (sdk.ListResult[conversationmodel.MessageTemplate], error) {
	var out sdk.ListResult[conversationmodel.MessageTemplate]
	err := s.c.DoWithQuery(ctx, http.MethodGet, messageTemplatesBasePath, opts, nil, &out)
	return out, err
}

// ListAllOfModule returns every template a module deployed, archived ones
// included: the list endpoint leaves archived templates out unless asked, and
// module state has to see them all.
func (s *MessageTemplateService) ListAllOfModule(ctx context.Context, moduleSlug string) ([]conversationmodel.MessageTemplate, error) {
	current, err := s.List(&ListMessageTemplatesOptions{ModuleSlug: moduleSlug}).All(ctx)
	if err != nil {
		return nil, err
	}
	archived, err := s.List(&ListMessageTemplatesOptions{ModuleSlug: moduleSlug, IsArchived: true}).All(ctx)
	if err != nil {
		return nil, err
	}
	return append(current, archived...), nil
}

// Get reads a template by id or by key.
func (s *MessageTemplateService) Get(ctx context.Context, idOrKey string) (conversationmodel.MessageTemplate, error) {
	var out conversationmodel.MessageTemplate
	err := s.c.Do(ctx, http.MethodGet, messageTemplatesBasePath+"/"+url.PathEscape(idOrKey), nil, &out)
	return out, err
}

func (s *MessageTemplateService) Create(ctx context.Context, req conversationapi.CreateMessageTemplateRequest) (conversationmodel.MessageTemplate, error) {
	var out conversationmodel.MessageTemplate
	err := s.c.Do(ctx, http.MethodPost, messageTemplatesBasePath, req, &out)
	return out, err
}

func (s *MessageTemplateService) Update(ctx context.Context, id string, req conversationapi.UpdateMessageTemplateRequest) (conversationmodel.MessageTemplate, error) {
	var out conversationmodel.MessageTemplate
	err := s.c.Do(ctx, http.MethodPatch, messageTemplatesBasePath+"/"+url.PathEscape(id), req, &out)
	return out, err
}

// UpsertByKey calls `PUT /conversations/v1/message-templates/:key` — the
// idempotent create-or-update path used by `pro module deploy`. An equivalent
// body is a server-side no-op; an empty module_slug keeps the stored
// attribution.
func (s *MessageTemplateService) UpsertByKey(ctx context.Context, key string, req conversationapi.CreateMessageTemplateRequest) (conversationmodel.MessageTemplate, error) {
	var out conversationmodel.MessageTemplate
	req.Key = key
	err := s.c.Do(ctx, http.MethodPut, messageTemplatesBasePath+"/"+url.PathEscape(key), req, &out)
	return out, err
}

func (s *MessageTemplateService) Delete(ctx context.Context, id string) error {
	return s.c.Do(ctx, http.MethodDelete, messageTemplatesBasePath+"/"+url.PathEscape(id), nil, nil)
}

// DeleteByKey deletes the template a key names. The endpoint deletes by id,
// so the key is resolved first.
func (s *MessageTemplateService) DeleteByKey(ctx context.Context, key string) error {
	template, err := s.Get(ctx, key)
	if err != nil {
		return err
	}
	return s.Delete(ctx, template.Id)
}

// Render fills in a stored or an inline template: what a send of it would
// store, with the signature the email would get.
func (s *MessageTemplateService) Render(ctx context.Context, req conversationapi.RenderMessageTemplateRequest) (conversationapi.RenderMessageTemplateResponse, error) {
	var out conversationapi.RenderMessageTemplateResponse
	err := s.c.Do(ctx, http.MethodPost, messageTemplatesBasePath+"/render", req, &out)
	return out, err
}
