// Package billing provides services for billing-service over the platform
// API at /billing/v1.
//
// Credits pay for usage above an org's limits. CreditGrants.Create is for
// platform admins, who give a customer's org credits, such as a commitment
// tier agreed in sales; it counts at once.
//
//	b := billing.New(client)
//	grant, err := b.CreditGrants.Create(ctx, billing.CreateCreditGrantRequest{
//		OrgID: "org-customer", Description: "Commitment tier Q1", Quantity: "500000",
//		Source: billing.CreditSource{Type: billing.CreditSourceManual},
//	})
package billing

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go.proteos.ai/model/common"
	sdk "go.proteos.ai/sdk"
)

const basePath = "/billing/v1"

// Client groups the billing-service resource services. Construct with New.
type Client struct {
	CreditGrants *CreditGrantService
}

// New builds a Client backed by the given *sdk.Client.
func New(c *sdk.Client) *Client {
	return &Client{CreditGrants: &CreditGrantService{c: c}}
}

// CreditGrantService manages the credits an org holds.
type CreditGrantService struct{ c *sdk.Client }

// Create gives the org credits, active at once. Platform admins only.
func (s *CreditGrantService) Create(ctx context.Context, in CreateCreditGrantRequest) (CreditGrant, error) {
	var out struct {
		Data CreditGrant `json:"data"`
	}
	err := s.c.Do(ctx, http.MethodPost, basePath+"/credit-grants", in, &out)
	return out.Data, err
}

// CreditSourceType says where credits came from. Platform admins give
// manual (such as a commitment tier) or promotion credits.
type CreditSourceType string

const (
	CreditSourceInvoice   CreditSourceType = "invoice"
	CreditSourceManual    CreditSourceType = "manual"
	CreditSourcePromotion CreditSourceType = "promotion"
)

type CreditSource struct {
	Type CreditSourceType `json:"type"`
	ID   string           `json:"id,omitempty"`
}

// CreateCreditGrantRequest gives OrgID credits. Quantity is a decimal with
// up to four places, such as "500000" or "0.15", kept exact on the wire.
type CreateCreditGrantRequest struct {
	OrgID       string       `json:"org_id"`
	Description string       `json:"description"`
	Quantity    json.Number  `json:"quantity"`
	Source      CreditSource `json:"source"`
}

// CreditGrant is credits an org holds, with what is left of them.
type CreditGrant struct {
	ID          string         `json:"id"`
	OrgID       string         `json:"org_id"`
	Status      string         `json:"status"`
	Description string         `json:"description"`
	Quantity    json.Number    `json:"quantity"`
	Remaining   json.Number    `json:"remaining"`
	Source      CreditSource   `json:"source"`
	ExpiresAt   *time.Time     `json:"expires_at,omitempty"`
	ActivatedAt *time.Time     `json:"activated_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	CreatedBy   common.UserRef `json:"created_by"`
}
