// Code generated from docs/openapi/partnership.public.yaml (Exness Partner API v1.1.0). DO NOT EDIT.

package partnership

import (
	"context"
	"net/url"
	"strconv"

	exness "github.com/doko89/exness-go"
)

// GetExdPartnerWalletBalance calls GET /v1/partnership/exd/partner-wallet.
func (c *Client) GetExdPartnerWalletBalance(ctx context.Context) (*ExdPartnerWallet, error) {
	var out ExdPartnerWallet
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/exd/partner-wallet", Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// TransferExdToClients calls POST /v1/partnership/exd/transfers/clients.
func (c *Client) TransferExdToClients(ctx context.Context, req ExdClientTransferRequest) (*ExdClientTransferOperation, error) {
	var out ExdClientTransferOperation
	err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/exd/transfers/clients", Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCampaign calls GET /v1/partnership/campaigns/{campaign_code}.
func (c *Client) GetCampaign(ctx context.Context, campaignCode string) (*GetCampaignResponse, error) {
	var out GetCampaignResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/campaigns/" + url.PathEscape(campaignCode), Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateCampaign calls PATCH /v1/partnership/campaigns/{campaign_code}.
func (c *Client) UpdateCampaign(ctx context.Context, campaignCode string, req UpdateCampaignRequest) (*UpdateCampaignResponse, error) {
	var out UpdateCampaignResponse
	err := c.c.Do(ctx, exness.Request{Method: "PATCH", Path: "/v1/partnership/campaigns/" + url.PathEscape(campaignCode), Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListCampaigns calls GET /v1/partnership/campaigns.
func (c *Client) ListCampaigns(ctx context.Context, params ListCampaignsParams) (*ListCampaignsResponse, error) {
	q := url.Values{}
	if params.RewardSchema != nil {
		addQueryString(q, "reward_schema", *params.RewardSchema)
	}
	if params.Archived != nil {
		addQueryBool(q, "archived", *params.Archived)
	}
	if params.IsBlocked != nil {
		addQueryBool(q, "is_blocked", *params.IsBlocked)
	}
	if params.IsCustom != nil {
		addQueryBool(q, "is_custom", *params.IsCustom)
	}
	addQueryStringSlice(q, "partner_code", params.PartnerCode)
	var out ListCampaignsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/campaigns", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateCampaign calls POST /v1/partnership/campaigns.
func (c *Client) CreateCampaign(ctx context.Context, req CreateCampaignRequest) (*CreateCampaignResponse, error) {
	var out CreateCampaignResponse
	err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/campaigns", Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateCampaignLink calls POST /v1/partnership/campaigns/{campaign_code}/links.
func (c *Client) CreateCampaignLink(ctx context.Context, campaignCode string, req CreateCampaignLinkRequest) (*CreateCampaignLinkResponse, error) {
	var out CreateCampaignLinkResponse
	err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/campaigns/" + url.PathEscape(campaignCode) + "/links", Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CheckPartnerAffiliation calls POST /v1/partnership/affiliation.
func (c *Client) CheckPartnerAffiliation(ctx context.Context, req CheckPartnerAffiliationRequest) (*CheckPartnerAffiliationResponse, error) {
	var out CheckPartnerAffiliationResponse
	err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/affiliation", Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreatePartnerCode calls POST /v1/partnership/partner/codes.
func (c *Client) CreatePartnerCode(ctx context.Context) (*PartnerCodeCreateResponse, error) {
	var out PartnerCodeCreateResponse
	err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/partner/codes", Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDefaultPartnerLink calls GET /v1/partnership/partner/default-link.
func (c *Client) GetDefaultPartnerLink(ctx context.Context) (*GetDefaultPartnerLinkResponse, error) {
	var out GetDefaultPartnerLinkResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/partner/default-link", Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListPartnerLinks calls GET /v1/partnership/partner/links.
func (c *Client) ListPartnerLinks(ctx context.Context, params ListPartnerLinksParams) (*ListPartnerLinksResponse, error) {
	q := url.Values{}
	if params.IsBlocked != nil {
		addQueryBool(q, "is_blocked", *params.IsBlocked)
	}
	if params.ExcludeRa != nil {
		addQueryBool(q, "exclude_ra", *params.ExcludeRa)
	}
	if params.RewardSchema != nil {
		addQueryString(q, "reward_schema", *params.RewardSchema)
	}
	var out ListPartnerLinksResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/partner/links", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPartnerTierState calls GET /v1/partnership/partner-tier/partner-state.
func (c *Client) GetPartnerTierState(ctx context.Context) (*PartnerTierState, error) {
	var out PartnerTierState
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/partner-tier/partner-state", Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPartnerTierFixPerLotMatrix calls GET /v1/partnership/partner-tier/tier/{tier_id}/fix-per-lot-matrix.
func (c *Client) GetPartnerTierFixPerLotMatrix(ctx context.Context, tierID int) (*FixPerLotMatrix, error) {
	var out FixPerLotMatrix
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/partner-tier/tier/" + strconv.FormatInt(int64(tierID), 10) + "/fix-per-lot-matrix", Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPartnerTierConditions calls GET /v1/partnership/partner-tier/tier-conditions.
func (c *Client) GetPartnerTierConditions(ctx context.Context, params GetPartnerTierConditionsParams) (*TierConditionsResponse, error) {
	q := url.Values{}
	if params.Page != nil {
		addQueryInt64(q, "page", int64(*params.Page))
	}
	if params.PageSize != nil {
		addQueryInt64(q, "page_size", int64(*params.PageSize))
	}
	var out TierConditionsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/partner-tier/tier-conditions", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetLotCommission calls GET /v1/partnership/lot-commission.
func (c *Client) GetLotCommission(ctx context.Context, params GetLotCommissionParams) (*GetLotCommissionResponse, error) {
	q := url.Values{}
	addQueryString(q, "symbol", params.Symbol)
	addQueryString(q, "account_type", params.AccountType)
	var out GetLotCommissionResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/lot-commission", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListReferralAgentLinks calls GET /v1/partnership/referral-agent-links.
func (c *Client) ListReferralAgentLinks(ctx context.Context, params ListReferralAgentLinksParams) (*ReferralAgentLinkListResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	var out ReferralAgentLinkListResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/referral-agent-links", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateReferralAgentLink calls POST /v1/partnership/referral-agent-links.
func (c *Client) CreateReferralAgentLink(ctx context.Context, req CreateReferralAgentLinkRequest) (*ReferralAgentLinkDetails, error) {
	var out ReferralAgentLinkDetails
	err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/referral-agent-links", Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetReferralAgentLink calls GET /v1/partnership/referral-agent-links/{agent_link_id}.
func (c *Client) GetReferralAgentLink(ctx context.Context, agentLinkID int) (*ReferralAgentLinkDetails, error) {
	var out ReferralAgentLinkDetails
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/referral-agent-links/" + strconv.FormatInt(int64(agentLinkID), 10), Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateReferralAgentLink calls PATCH /v1/partnership/referral-agent-links/{agent_link_id}.
func (c *Client) UpdateReferralAgentLink(ctx context.Context, agentLinkID int, req UpdateReferralAgentLinkRequest) (*ReferralAgentLinkUpdateResult, error) {
	var out ReferralAgentLinkUpdateResult
	err := c.c.Do(ctx, exness.Request{Method: "PATCH", Path: "/v1/partnership/referral-agent-links/" + strconv.FormatInt(int64(agentLinkID), 10), Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ArchiveReferralAgentLink calls POST /v1/partnership/referral-agent-links/{agent_link_id}/archive.
func (c *Client) ArchiveReferralAgentLink(ctx context.Context, agentLinkID int) error {
	return c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/referral-agent-links/" + strconv.FormatInt(int64(agentLinkID), 10) + "/archive", Partnership: true}, nil)
}

// ListRebates calls GET /v1/partnership/autorebates.
func (c *Client) ListRebates(ctx context.Context, params ListRebatesParams) (*ListRebatesResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	if params.DateFrom != nil {
		addQueryString(q, "date_from", *params.DateFrom)
	}
	if params.DateTo != nil {
		addQueryString(q, "date_to", *params.DateTo)
	}
	addQueryInt64Slice(q, "group_id", params.GroupID)
	addQueryStringSlice(q, "status", params.Status)
	addQueryStringSlice(q, "rebate_period", params.RebatePeriod)
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRebatesResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListRebateClients calls GET /v1/partnership/autorebates/clients.
func (c *Client) ListRebateClients(ctx context.Context, params ListRebateClientsParams) (*ListRebateClientsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "client_account_type", params.ClientAccountType)
	addQueryStringSlice(q, "partner_account", params.PartnerAccount)
	addQueryStringSlice(q, "partner_code", params.PartnerCode)
	addQueryInt64Slice(q, "group_id", params.GroupID)
	addQueryStringSlice(q, "country", params.Country)
	addQueryStringSlice(q, "client_account", params.ClientAccount)
	addQueryStringSlice(q, "client_uid", params.ClientUID)
	if params.DateFrom != nil {
		addQueryString(q, "date_from", *params.DateFrom)
	}
	if params.DateTo != nil {
		addQueryString(q, "date_to", *params.DateTo)
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRebateClientsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/clients", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRebateClients calls PATCH /v1/partnership/autorebates/clients.
func (c *Client) UpdateRebateClients(ctx context.Context, req UpdateRebateClientsRequest) error {
	return c.c.Do(ctx, exness.Request{Method: "PATCH", Path: "/v1/partnership/autorebates/clients", Body: req, Partnership: true}, nil)
}

// UpdateRebateClient calls PATCH /v1/partnership/autorebates/clients/{client_account}.
func (c *Client) UpdateRebateClient(ctx context.Context, clientAccount int, req UpdateRebateClientRequest) error {
	return c.c.Do(ctx, exness.Request{Method: "PATCH", Path: "/v1/partnership/autorebates/clients/" + strconv.FormatInt(int64(clientAccount), 10), Body: req, Partnership: true}, nil)
}

// ListRebateGroups calls GET /v1/partnership/autorebates/groups.
func (c *Client) ListRebateGroups(ctx context.Context, params ListRebateGroupsParams) (*ListRebateGroupsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "group_type", params.GroupType)
	addQueryInt64Slice(q, "group_id", params.GroupID)
	addQueryStringSlice(q, "rebate_period", params.RebatePeriod)
	addQueryStringSlice(q, "link_code", params.LinkCode)
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRebateGroupsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/groups", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateRebateGroup calls POST /v1/partnership/autorebates/groups.
func (c *Client) CreateRebateGroup(ctx context.Context, req CreateRebateGroupRequest) (*RebateGroup, error) {
	var out RebateGroup
	err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/autorebates/groups", Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRebateGroup calls GET /v1/partnership/autorebates/groups/{group_id}.
func (c *Client) GetRebateGroup(ctx context.Context, groupID int) (*GetRebateGroupResponse, error) {
	var out GetRebateGroupResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/groups/" + strconv.FormatInt(int64(groupID), 10), Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRebateGroup calls PATCH /v1/partnership/autorebates/groups/{group_id}.
func (c *Client) UpdateRebateGroup(ctx context.Context, groupID int, req UpdateRebateGroupRequest) (*RebateGroupUpdate, error) {
	var out RebateGroupUpdate
	err := c.c.Do(ctx, exness.Request{Method: "PATCH", Path: "/v1/partnership/autorebates/groups/" + strconv.FormatInt(int64(groupID), 10), Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteRebateGroup calls DELETE /v1/partnership/autorebates/groups/{group_id}.
func (c *Client) DeleteRebateGroup(ctx context.Context, groupID int) (*DeleteRebateGroupResponse, error) {
	var out DeleteRebateGroupResponse
	err := c.c.Do(ctx, exness.Request{Method: "DELETE", Path: "/v1/partnership/autorebates/groups/" + strconv.FormatInt(int64(groupID), 10), Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListRebateGroupClients calls GET /v1/partnership/autorebates/groups/{group_id}/clients.
func (c *Client) ListRebateGroupClients(ctx context.Context, groupID int, params ListRebateGroupClientsParams) (*ListRebateGroupClientsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "client_account_type", params.ClientAccountType)
	addQueryStringSlice(q, "partner_account", params.PartnerAccount)
	addQueryInt64Slice(q, "group_id", params.GroupID)
	addQueryStringSlice(q, "client_account", params.ClientAccount)
	addQueryStringSlice(q, "destination_client_account", params.DestinationClientAccount)
	addQueryStringSlice(q, "client_uid", params.ClientUID)
	if params.DateFrom != nil {
		addQueryString(q, "date_from", *params.DateFrom)
	}
	if params.DateTo != nil {
		addQueryString(q, "date_to", *params.DateTo)
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRebateGroupClientsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/groups/" + strconv.FormatInt(int64(groupID), 10) + "/clients", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// AddRebateGroupClients calls POST /v1/partnership/autorebates/groups/{group_id}/clients.
func (c *Client) AddRebateGroupClients(ctx context.Context, groupID int, req AddRebateGroupClientsRequest) error {
	return c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/autorebates/groups/" + strconv.FormatInt(int64(groupID), 10) + "/clients", Body: req, Partnership: true}, nil)
}

// RemoveRebateGroupClients calls DELETE /v1/partnership/autorebates/groups/{group_id}/clients.
func (c *Client) RemoveRebateGroupClients(ctx context.Context, groupID int, req RemoveRebateGroupClientsRequest) error {
	return c.c.Do(ctx, exness.Request{Method: "DELETE", Path: "/v1/partnership/autorebates/groups/" + strconv.FormatInt(int64(groupID), 10) + "/clients", Body: req, Partnership: true}, nil)
}

// ListRebateGroupRules calls GET /v1/partnership/autorebates/groups/{group_id}/rules.
func (c *Client) ListRebateGroupRules(ctx context.Context, groupID int) (*ListRebateGroupRulesResponse, error) {
	var out ListRebateGroupRulesResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/groups/" + strconv.FormatInt(int64(groupID), 10) + "/rules", Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateRebateGroupRule calls POST /v1/partnership/autorebates/groups/{group_id}/rules.
func (c *Client) CreateRebateGroupRule(ctx context.Context, groupID int, req CreateRebateGroupRuleRequest) (*RebateRule, error) {
	var out RebateRule
	err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/autorebates/groups/" + strconv.FormatInt(int64(groupID), 10) + "/rules", Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRebateGroupRule calls PATCH /v1/partnership/autorebates/groups/rules/{rule_id}.
func (c *Client) UpdateRebateGroupRule(ctx context.Context, ruleID int, req UpdateRebateGroupRuleRequest) (*RebateRule, error) {
	var out RebateRule
	err := c.c.Do(ctx, exness.Request{Method: "PATCH", Path: "/v1/partnership/autorebates/groups/rules/" + strconv.FormatInt(int64(ruleID), 10), Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteRebateGroupRule calls DELETE /v1/partnership/autorebates/groups/rules/{rule_id}.
func (c *Client) DeleteRebateGroupRule(ctx context.Context, ruleID int) error {
	return c.c.Do(ctx, exness.Request{Method: "DELETE", Path: "/v1/partnership/autorebates/groups/rules/" + strconv.FormatInt(int64(ruleID), 10), Partnership: true}, nil)
}

// ListRebateHistory calls GET /v1/partnership/autorebates/history.
func (c *Client) ListRebateHistory(ctx context.Context, params ListRebateHistoryParams) (*ListRebateHistoryResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRebateHistoryResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/history", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListRebatePayments calls GET /v1/partnership/autorebates/payments.
func (c *Client) ListRebatePayments(ctx context.Context, params ListRebatePaymentsParams) (*ListRebatePaymentsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRebatePaymentsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/payments", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListRebatePaymentRebateRows calls GET /v1/partnership/autorebates/payments/{payment_id}/rebate-rows.
func (c *Client) ListRebatePaymentRebateRows(ctx context.Context, paymentID int, params ListRebatePaymentRebateRowsParams) (*ListRebatePaymentRebateRowsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRebatePaymentRebateRowsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/payments/" + strconv.FormatInt(int64(paymentID), 10) + "/rebate-rows", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListRebateAggregates calls GET /v1/partnership/autorebates/{rebate_id}/aggregates.
func (c *Client) ListRebateAggregates(ctx context.Context, rebateID int, params ListRebateAggregatesParams) (*ListRebateAggregatesResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "client_account", params.ClientAccount)
	addQueryStringSlice(q, "status", params.Status)
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRebateAggregatesResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/" + strconv.FormatInt(int64(rebateID), 10) + "/aggregates", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListRebateClientsByRebate calls GET /v1/partnership/autorebates/{rebate_id}/clients.
func (c *Client) ListRebateClientsByRebate(ctx context.Context, rebateID int, params ListRebateClientsByRebateParams) (*ListRebateClientsByRebateResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRebateClientsByRebateResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/autorebates/" + strconv.FormatInt(int64(rebateID), 10) + "/clients", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRebateRowDestinations calls PATCH /v1/partnership/autorebates/{rebate_id}/clients.
func (c *Client) UpdateRebateRowDestinations(ctx context.Context, rebateID int, req UpdateRebateRowDestinationsRequest) error {
	return c.c.Do(ctx, exness.Request{Method: "PATCH", Path: "/v1/partnership/autorebates/" + strconv.FormatInt(int64(rebateID), 10) + "/clients", Body: req, Partnership: true}, nil)
}

// ListReportClients calls GET /v1/partnership/reports/clients.
func (c *Client) ListReportClients(ctx context.Context, params ListReportClientsParams) (*ListReportClientsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "partner_account", params.PartnerAccount)
	addQueryStringSlice(q, "client_uid", params.ClientUID)
	addQueryStringSlice(q, "short_client_uid", params.ShortClientUID)
	addQueryStringSlice(q, "client_country", params.ClientCountry)
	if params.RegDateFrom != nil {
		addQueryString(q, "reg_date_from", *params.RegDateFrom)
	}
	if params.RegDateTo != nil {
		addQueryString(q, "reg_date_to", *params.RegDateTo)
	}
	if params.TradeFnFrom != nil {
		addQueryString(q, "trade_fn_from", *params.TradeFnFrom)
	}
	if params.TradeFnTo != nil {
		addQueryString(q, "trade_fn_to", *params.TradeFnTo)
	}
	addQueryStringSlice(q, "client_status", params.ClientStatus)
	addQueryStringSlice(q, "client_contact_sharing_status", params.ClientContactSharingStatus)
	addQueryStringSlice(q, "contact_sharing_progress_status", params.ContactSharingProgressStatus)
	if params.LastClientContactSharingDtFrom != nil {
		addQueryString(q, "last_client_contact_sharing_dt_from", *params.LastClientContactSharingDtFrom)
	}
	if params.LastClientContactSharingDtTo != nil {
		addQueryString(q, "last_client_contact_sharing_dt_to", *params.LastClientContactSharingDtTo)
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListReportClientsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/clients", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListRewardReports calls GET /v1/partnership/reports/rewards.
func (c *Client) ListRewardReports(ctx context.Context, params ListRewardReportsParams) (*ListRewardReportsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryString(q, "aggregate_by", params.AggregateBy)
	addQueryStringSlice(q, "client_account", params.ClientAccount)
	addQueryStringSlice(q, "client_account_type", params.ClientAccountType)
	addQueryStringSlice(q, "client_uid", params.ClientUID)
	addQueryStringSlice(q, "country", params.Country)
	addQueryStringSlice(q, "platform", params.Platform)
	if params.Currency != nil {
		addQueryString(q, "currency", *params.Currency)
	}
	addQueryStringSlice(q, "link_code", params.LinkCode)
	addQueryStringSlice(q, "partner_account", params.PartnerAccount)
	addQueryStringSlice(q, "partner_account_name", params.PartnerAccountName)
	if params.RewardDateFrom != nil {
		addQueryString(q, "reward_date_from", *params.RewardDateFrom)
	}
	if params.RewardDateTo != nil {
		addQueryString(q, "reward_date_to", *params.RewardDateTo)
	}
	addQueryStringSlice(q, "subpartner_account", params.SubpartnerAccount)
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListRewardReportsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/rewards", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSecondLevelRewardReports calls GET /v1/partnership/reports/rewards/secondlevel.
func (c *Client) ListSecondLevelRewardReports(ctx context.Context, params ListSecondLevelRewardReportsParams) (*ListSecondLevelRewardReportsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryString(q, "aggregate_by", params.AggregateBy)
	addQueryStringSlice(q, "client_account", params.ClientAccount)
	addQueryStringSlice(q, "client_account_type", params.ClientAccountType)
	addQueryStringSlice(q, "client_uid", params.ClientUID)
	addQueryStringSlice(q, "country", params.Country)
	addQueryStringSlice(q, "platform", params.Platform)
	if params.Currency != nil {
		addQueryString(q, "currency", *params.Currency)
	}
	addQueryStringSlice(q, "link_code", params.LinkCode)
	addQueryStringSlice(q, "partner_account", params.PartnerAccount)
	addQueryStringSlice(q, "partner_account_name", params.PartnerAccountName)
	if params.RewardDateFrom != nil {
		addQueryString(q, "reward_date_from", *params.RewardDateFrom)
	}
	if params.RewardDateTo != nil {
		addQueryString(q, "reward_date_to", *params.RewardDateTo)
	}
	addQueryStringSlice(q, "subpartner_account", params.SubpartnerAccount)
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListSecondLevelRewardReportsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/rewards/secondlevel", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListReportClientAccounts calls GET /v1/partnership/reports/clients/accounts.
func (c *Client) ListReportClientAccounts(ctx context.Context, params ListReportClientAccountsParams) (*ListReportClientAccountsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "partner_account_name", params.PartnerAccountName)
	addQueryStringSlice(q, "partner_account", params.PartnerAccount)
	addQueryStringSlice(q, "partner_code", params.PartnerCode)
	addQueryStringSlice(q, "client_country", params.ClientCountry)
	addQueryStringSlice(q, "platform", params.Platform)
	addQueryStringSlice(q, "client_uid", params.ClientUID)
	addQueryStringSlice(q, "client_account", params.ClientAccount)
	addQueryStringSlice(q, "client_account_type", params.ClientAccountType)
	if params.ClientAccountCreatedFrom != nil {
		addQueryString(q, "client_account_created_from", *params.ClientAccountCreatedFrom)
	}
	if params.ClientAccountCreatedTo != nil {
		addQueryString(q, "client_account_created_to", *params.ClientAccountCreatedTo)
	}
	if params.ClientAccountLastTradeFrom != nil {
		addQueryString(q, "client_account_last_trade_from", *params.ClientAccountLastTradeFrom)
	}
	if params.ClientAccountLastTradeTo != nil {
		addQueryString(q, "client_account_last_trade_to", *params.ClientAccountLastTradeTo)
	}
	if params.Comment != nil {
		addQueryString(q, "comment", *params.Comment)
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListReportClientAccountsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/clients/accounts", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSecondLevelReportClientAccounts calls GET /v1/partnership/reports/clients/accounts/second-level.
func (c *Client) ListSecondLevelReportClientAccounts(ctx context.Context, params ListSecondLevelReportClientAccountsParams) (*ListSecondLevelReportClientAccountsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "partner_account_name", params.PartnerAccountName)
	addQueryStringSlice(q, "partner_account", params.PartnerAccount)
	addQueryStringSlice(q, "subpartner_uid", params.SubpartnerUID)
	addQueryStringSlice(q, "subpartner_account", params.SubpartnerAccount)
	addQueryStringSlice(q, "client_uid", params.ClientUID)
	addQueryStringSlice(q, "client_country", params.ClientCountry)
	addQueryStringSlice(q, "platform", params.Platform)
	if params.ClientAccountCreatedFrom != nil {
		addQueryString(q, "client_account_created_from", *params.ClientAccountCreatedFrom)
	}
	if params.ClientAccountCreatedTo != nil {
		addQueryString(q, "client_account_created_to", *params.ClientAccountCreatedTo)
	}
	if params.ClientAccountLastTradeFrom != nil {
		addQueryString(q, "client_account_last_trade_from", *params.ClientAccountLastTradeFrom)
	}
	if params.ClientAccountLastTradeTo != nil {
		addQueryString(q, "client_account_last_trade_to", *params.ClientAccountLastTradeTo)
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListSecondLevelReportClientAccountsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/clients/accounts/second-level", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateReportClientComment calls POST /v1/partnership/reports/clients/comment.
func (c *Client) CreateReportClientComment(ctx context.Context, req CreateReportClientCommentRequest) (*CreateReportClientCommentResponse, error) {
	var out CreateReportClientCommentResponse
	err := c.c.Do(ctx, exness.Request{Method: "POST", Path: "/v1/partnership/reports/clients/comment", Body: req, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListDailyClientRegistrations calls GET /v1/partnership/reports/clients/registrations/byday.
func (c *Client) ListDailyClientRegistrations(ctx context.Context, params ListDailyClientRegistrationsParams) (*ListDailyClientRegistrationsResponse, error) {
	q := url.Values{}
	addQueryString(q, "reg_date_from", params.RegDateFrom)
	addQueryString(q, "reg_date_to", params.RegDateTo)
	var out ListDailyClientRegistrationsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/clients/registrations/byday", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSubpartnerReports calls GET /v1/partnership/reports/clients/subpartners.
func (c *Client) ListSubpartnerReports(ctx context.Context, params ListSubpartnerReportsParams) (*ListSubpartnerReportsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "partner_account", params.PartnerAccount)
	addQueryStringSlice(q, "partner_account_name", params.PartnerAccountName)
	if params.RegDate != nil {
		addQueryString(q, "reg_date", *params.RegDate)
	}
	if params.RegDateFrom != nil {
		addQueryString(q, "reg_date_from", *params.RegDateFrom)
	}
	if params.RegDateTo != nil {
		addQueryString(q, "reg_date_to", *params.RegDateTo)
	}
	if params.LastSubclientRewardDtFrom != nil {
		addQueryString(q, "last_subclient_reward_dt_from", *params.LastSubclientRewardDtFrom)
	}
	if params.LastSubclientRewardDtTo != nil {
		addQueryString(q, "last_subclient_reward_dt_to", *params.LastSubclientRewardDtTo)
	}
	addQueryStringSlice(q, "subpartner_uid", params.SubpartnerUID)
	addQueryStringSlice(q, "subpartner_account", params.SubpartnerAccount)
	addQueryStringSlice(q, "subpartner_status", params.SubpartnerStatus)
	if params.Comment != nil {
		addQueryString(q, "comment", *params.Comment)
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListSubpartnerReportsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/clients/subpartners", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListConversionReports calls GET /v1/partnership/reports/conversion.
func (c *Client) ListConversionReports(ctx context.Context, params ListConversionReportsParams) (*ListConversionReportsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	if params.DateFrom != nil {
		addQueryString(q, "date_from", *params.DateFrom)
	}
	if params.DateTo != nil {
		addQueryString(q, "date_to", *params.DateTo)
	}
	addQueryStringSlice(q, "country", params.Country)
	addQueryStringSlice(q, "campaign_code", params.CampaignCode)
	if params.CampaignTitle != nil {
		addQueryString(q, "campaign_title", *params.CampaignTitle)
	}
	addQueryStringSlice(q, "tags", params.Tags)
	if params.ReferrerDomain != nil {
		addQueryString(q, "referrer_domain", *params.ReferrerDomain)
	}
	addQueryString(q, "group_by", params.GroupBy)
	addQueryString(q, "ordering", params.Ordering)
	var out ListConversionReportsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/conversion", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetCampaignConversionReport calls GET /v1/partnership/reports/conversion/campaign/{campaign_code}.
func (c *Client) GetCampaignConversionReport(ctx context.Context, campaignCode string, params GetCampaignConversionReportParams) (*GetCampaignConversionReportResponse, error) {
	q := url.Values{}
	if params.DateFrom != nil {
		addQueryString(q, "date_from", *params.DateFrom)
	}
	if params.DateTo != nil {
		addQueryString(q, "date_to", *params.DateTo)
	}
	addQueryStringSlice(q, "country", params.Country)
	if params.CampaignTitle != nil {
		addQueryString(q, "campaign_title", *params.CampaignTitle)
	}
	addQueryStringSlice(q, "tags", params.Tags)
	if params.ReferrerDomain != nil {
		addQueryString(q, "referrer_domain", *params.ReferrerDomain)
	}
	var out GetCampaignConversionReportResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/conversion/campaign/" + url.PathEscape(campaignCode), Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetIbPerformanceReport calls GET /v1/partnership/reports/ib/performance.
func (c *Client) GetIbPerformanceReport(ctx context.Context, params GetIbPerformanceReportParams) (*GetIbPerformanceReportResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "group_by", params.GroupBy)
	if params.LinkClickedFrom != nil {
		addQueryString(q, "link_clicked_from", *params.LinkClickedFrom)
	}
	if params.LinkClickedTo != nil {
		addQueryString(q, "link_clicked_to", *params.LinkClickedTo)
	}
	addQueryStringSlice(q, "country", params.Country)
	addQueryStringSlice(q, "partner_code", params.PartnerCode)
	addQueryStringSlice(q, "campaign_title", params.CampaignTitle)
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out GetIbPerformanceReportResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/ib/performance", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListOrderReports calls GET /v1/partnership/reports/orders.
func (c *Client) ListOrderReports(ctx context.Context, params ListOrderReportsParams) (*ListOrderReportsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "client_account", params.ClientAccount)
	addQueryString(q, "date_from", params.DateFrom)
	addQueryString(q, "date_to", params.DateTo)
	if params.OrderID != nil {
		addQueryInt64(q, "order_id", int64(*params.OrderID))
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListOrderReportsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/orders", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListPendingOrderReports calls GET /v1/partnership/reports/orders/pending.
func (c *Client) ListPendingOrderReports(ctx context.Context, params ListPendingOrderReportsParams) (*ListPendingOrderReportsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	addQueryStringSlice(q, "client_account", params.ClientAccount)
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out ListPendingOrderReportsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/orders/pending", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListProgressRewardReports calls GET /v1/partnership/reports/progress-reward.
func (c *Client) ListProgressRewardReports(ctx context.Context) (*ListProgressRewardReportsResponse, error) {
	var out ListProgressRewardReportsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/progress-reward", Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetProgressRewardDetails calls GET /v1/partnership/reports/progress-reward/{compensation_id}/detailed.
func (c *Client) GetProgressRewardDetails(ctx context.Context, compensationID int, params GetProgressRewardDetailsParams) (*GetProgressRewardDetailsResponse, error) {
	q := url.Values{}
	if params.Limit != nil {
		addQueryInt64(q, "limit", int64(*params.Limit))
	}
	if params.Offset != nil {
		addQueryInt64(q, "offset", int64(*params.Offset))
	}
	if params.Ordering != nil {
		addQueryString(q, "ordering", *params.Ordering)
	}
	var out GetProgressRewardDetailsResponse
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/reports/progress-reward/" + strconv.FormatInt(int64(compensationID), 10) + "/detailed", Query: q, Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPartnerSummary calls GET /v1/partnership/partner/summary.
func (c *Client) GetPartnerSummary(ctx context.Context) (*PartnerSummary, error) {
	var out PartnerSummary
	err := c.c.Do(ctx, exness.Request{Method: "GET", Path: "/v1/partnership/partner/summary", Partnership: true}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
