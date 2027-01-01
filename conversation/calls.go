package conversation

import (
	"context"
	"net/http"

	conversationmodel "go.proteos.ai/model/conversation"
	conversationapi "go.proteos.ai/model/conversation/api"
	sdk "go.proteos.ai/sdk"
)

const callsBasePath = "/conversations/v1/calls"

// CallService places phone calls that a voice agent makes.
type CallService struct{ c *sdk.Client }

// Place has the agent call the number now and returns the call's
// conversation. The caller needs write permission on conversations,
// connections and messages.
func (s *CallService) Place(ctx context.Context, req conversationapi.PlaceCallRequest) (conversationmodel.Conversation, error) {
	var out conversationmodel.Conversation
	err := s.c.Do(ctx, http.MethodPost, callsBasePath, req, &out)
	return out, err
}
