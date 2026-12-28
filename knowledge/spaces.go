package knowledge

import (
	"context"
	"net/http"

	knowledgemodel "go.proteos.ai/model/knowledge"
	knowledgeapi "go.proteos.ai/model/knowledge/api"
	sdk "go.proteos.ai/sdk"
)

const spacesBasePath = "/knowledge/v1/spaces"

// SpaceServiceAPI is the contract a SpaceService satisfies.
type SpaceServiceAPI interface {
	EnsurePersonal(ctx context.Context) (knowledgemodel.KnowledgeSpace, error)
	EnsureContact(ctx context.Context, request knowledgeapi.EnsureContactKnowledgeSpaceRequest) (knowledgemodel.KnowledgeSpace, error)
	Delete(ctx context.Context, slug string) error
}

// SpaceService reaches knowledge spaces — the containers nodes live in.
type SpaceService struct{ c *sdk.Client }

var _ SpaceServiceAPI = (*SpaceService)(nil)

// EnsurePersonal returns the calling user's own personal space, creating it on
// first use. It takes no arguments: whose space it is comes from the token.
func (s *SpaceService) EnsurePersonal(ctx context.Context) (knowledgemodel.KnowledgeSpace, error) {
	var out knowledgemodel.KnowledgeSpace
	err := s.c.Do(ctx, http.MethodPost, spacesBasePath+"/actions/ensure-personal", nil, &out)
	return out, err
}

// EnsureContact returns the space of a contact, creating it on first use.
func (s *SpaceService) EnsureContact(ctx context.Context, request knowledgeapi.EnsureContactKnowledgeSpaceRequest) (knowledgemodel.KnowledgeSpace, error) {
	var out knowledgemodel.KnowledgeSpace
	err := s.c.Do(ctx, http.MethodPost, spacesBasePath+"/actions/ensure-contact", request, &out)
	return out, err
}

// Delete removes an empty space and its access grants.
func (s *SpaceService) Delete(ctx context.Context, slug string) error {
	return s.c.Do(ctx, http.MethodDelete, spacesBasePath+"/"+slug, nil, nil)
}
