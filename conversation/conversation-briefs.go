package conversation

import (
	"context"
	"net/http"

	conversationmodel "go.proteos.ai/model/conversation"
	conversationapi "go.proteos.ai/model/conversation/api"
	sdk "go.proteos.ai/sdk"
)

const conversationBriefsBasePath = "/conversations/v1/conversation-briefs"

// ConversationBriefService creates briefs: what a person should know before
// a call or meeting with a contact.
type ConversationBriefService struct{ c *sdk.Client }

func (s *ConversationBriefService) Create(ctx context.Context, req conversationapi.CreateConversationBriefRequest) (conversationmodel.ConversationBrief, error) {
	var out conversationmodel.ConversationBrief
	err := s.c.Do(ctx, http.MethodPost, conversationBriefsBasePath, req, &out)
	return out, err
}
