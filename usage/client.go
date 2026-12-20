// Package usage provides services for usage-service's limits over the
// platform API at /usage/v1.
//
// An org's limit on a meter is the sum of its contributions: the base limits
// every org has from code, plus stored rows that platform staff add for one
// org. Limits.Quantities answers how much an org is allowed, for a service
// that enforces a limit on what it owns. The contribution methods are for
// platform admins, who name a customer's org with OrgID.
//
//	u := usage.New(client)
//	allowed, err := u.Limits.Quantities(ctx, usage.QuantitiesOptions{MeterKey: "organization.child_orgs"})
package usage

import sdk "go.proteos.ai/sdk"

const basePath = "/usage/v1"

// Client groups the usage-service resource services. Construct with New.
type Client struct {
	Limits *LimitService
}

// New builds a Client backed by the given *sdk.Client.
func New(c *sdk.Client) *Client {
	return &Client{Limits: &LimitService{c: c}}
}
