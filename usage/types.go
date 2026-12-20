package usage

import (
	"time"

	"go.proteos.ai/model/common"
)

// LimitQuantity is how much an org is allowed for one (meter, dimensions,
// period): the sum of its active contributions.
type LimitQuantity struct {
	MeterKey   string            `json:"meter_key"`
	Dimensions map[string]string `json:"dimensions"`
	Period     string            `json:"period"`
	Limit      float64           `json:"limit"`
}

// QuantitiesOptions names the meter, and for a platform admin the org, to
// ask about. OrgID empty is the caller's own org.
type QuantitiesOptions struct {
	MeterKey string `query:"meter_key"`
	OrgID    string `query:"org_id,omitempty"`
}

// LimitSource is what granted a contribution: manual for one set by platform
// staff.
type LimitSource struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`
}

// UsageLimit is one stored contribution to an org's limit.
type UsageLimit struct {
	ID         string            `json:"id"`
	OrgID      string            `json:"org_id"`
	MeterKey   string            `json:"meter_key"`
	Dimensions map[string]string `json:"dimensions"`
	Period     string            `json:"period"`
	Quantity   float64           `json:"quantity"`
	Source     LimitSource       `json:"source"`
	ValidFrom  time.Time         `json:"valid_from"`
	ValidUntil *time.Time        `json:"valid_until,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	CreatedBy  common.UserRef    `json:"created_by"`
	UpdatedAt  time.Time         `json:"updated_at"`
	UpdatedBy  common.UserRef    `json:"updated_by"`
}

// CreateUsageLimitRequest is a manual contribution. Period is none for a
// level such as a number of orgs, and a window (day, month, …) for a meter
// that adds up. OrgID empty is the caller's own org.
type CreateUsageLimitRequest struct {
	OrgID      string            `json:"org_id,omitempty"`
	MeterKey   string            `json:"meter_key"`
	Dimensions map[string]string `json:"dimensions,omitempty"`
	Period     string            `json:"period"`
	Quantity   float64           `json:"quantity"`
	ValidFrom  *time.Time        `json:"valid_from,omitempty"`
	ValidUntil *time.Time        `json:"valid_until,omitempty"`
}

// orgOption names another org than the caller's own on a request.
type orgOption struct {
	OrgID string `query:"org_id,omitempty"`
}

// dataOf is the {data} envelope of usage-service's responses.
type dataOf[T any] struct {
	Data T `json:"data"`
}
