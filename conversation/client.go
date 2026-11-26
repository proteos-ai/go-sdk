package conversation

import sdk "go.proteos.ai/sdk"

// Client groups the conversation-service resource services. Construct with
// New, then access them via the public fields:
//
//	c := conversation.New(client)
//	t, err := c.ConversationTypes.Get(ctx, "sales-discovery")
type Client struct {
	ConversationTypes                *ConversationTypeService
	ConversationTagDefinitions       *ConversationTagDefinitionService
	ConversationTagSets              *ConversationTagSetService
	ConversationObjectiveDefinitions *ConversationObjectiveDefinitionService
	ConversationObjectives           *ConversationObjectiveService
	ContactGroups                    *ContactGroupService
	ContactRecordLinks               *ContactRecordLinkService
	MessageTemplates                 *MessageTemplateService
}

// New builds a Client backed by the given *sdk.Client.
func New(c *sdk.Client) *Client {
	return &Client{
		ConversationTypes:                &ConversationTypeService{c: c},
		ConversationTagDefinitions:       &ConversationTagDefinitionService{c: c},
		ConversationTagSets:              &ConversationTagSetService{c: c},
		ConversationObjectiveDefinitions: &ConversationObjectiveDefinitionService{c: c},
		ConversationObjectives:           &ConversationObjectiveService{c: c},
		ContactGroups:                    &ContactGroupService{c: c},
		ContactRecordLinks:               &ContactRecordLinkService{c: c},
		MessageTemplates:                 &MessageTemplateService{c: c},
	}
}
