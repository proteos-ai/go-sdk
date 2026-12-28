package conversation

import (
	"context"
	"net/http"

	conversationmodel "go.proteos.ai/model/conversation"
	sdk "go.proteos.ai/sdk"
)

const toneProfilesBasePath = "/conversations/v1/tone-profiles"

// ToneProfileService reads the tone a person writes in.
type ToneProfileService struct{ c *sdk.Client }

// Resolve returns the tone profile that applies when a user writes on a
// channel to a contact. OwnedById is required.
func (s *ToneProfileService) Resolve(ctx context.Context, opts ResolveToneProfileOptions) (conversationmodel.ToneProfile, error) {
	var out conversationmodel.ToneProfile
	err := s.c.DoWithQuery(ctx, http.MethodGet, toneProfilesBasePath+"/resolve", opts, nil, &out)
	return out, err
}
