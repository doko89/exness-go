// Code generated from docs/openapi/partnership.public.yaml (Exness Partner API v1.1.0). DO NOT EDIT.
// Regenerate by re-running the generator against the OpenAPI file.

package partnership

import (
	"encoding/json"
	"time"
)

type DecimalString string

type ExdPartnerWallet struct {
	CurrentBalance DecimalString `json:"current_balance"`
	IncomeBalance  DecimalString `json:"income_balance"`
	ServiceEnabled bool          `json:"service_enabled"`
	Currency       string        `json:"currency"`
}

type ExdClientTransferRequest struct {
	OperationUID string   `json:"operation_uid"`
	PartnerUID   string   `json:"partner_uid"`
	ClientUids   []string `json:"client_uids"`
	Amount       any      `json:"amount"`
	Currency     *string  `json:"currency,omitempty"`
}

type ExdClientTransferOperation struct {
	IdempotencyKey string    `json:"idempotency_key"`
	PartnerUID     string    `json:"partner_uid"`
	OperationType  string    `json:"operation_type"`
	TotalAmount    string    `json:"total_amount"`
	Status         string    `json:"status"`
	Created        time.Time `json:"created"`
	Updated        time.Time `json:"updated"`
}

type GetCampaignResponseLinksItem struct {
	Link     string   `json:"link"`
	Platform string   `json:"platform"`
	Os       string   `json:"os"`
	Tags     []string `json:"tags"`
}

type GetCampaignResponse struct {
	CampaignCode string                         `json:"campaign_code"`
	Title        string                         `json:"title"`
	LinkCount    int                            `json:"link_count"`
	Archived     bool                           `json:"archived"`
	IsBlocked    bool                           `json:"is_blocked"`
	BaseLink     string                         `json:"base_link"`
	Created      time.Time                      `json:"created"`
	Links        []GetCampaignResponseLinksItem `json:"links"`
	RewardSchema string                         `json:"reward_schema"`
}

type UpdateCampaignRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Archived    *bool   `json:"archived,omitempty"`
}

type UpdateCampaignResponseLinksItem struct {
	Link     string   `json:"link"`
	Platform string   `json:"platform"`
	Os       string   `json:"os"`
	Tags     []string `json:"tags"`
}

type UpdateCampaignResponse struct {
	CampaignCode string                            `json:"campaign_code"`
	Title        string                            `json:"title"`
	LinkCount    int                               `json:"link_count"`
	Archived     bool                              `json:"archived"`
	IsBlocked    bool                              `json:"is_blocked"`
	BaseLink     string                            `json:"base_link"`
	Created      time.Time                         `json:"created"`
	Links        []UpdateCampaignResponseLinksItem `json:"links"`
	RewardSchema string                            `json:"reward_schema"`
}

type ListCampaignsParams struct {
	RewardSchema *string  `json:"reward_schema,omitempty"`
	Archived     *bool    `json:"archived,omitempty"`
	IsBlocked    *bool    `json:"is_blocked,omitempty"`
	IsCustom     *bool    `json:"is_custom,omitempty"`
	PartnerCode  []string `json:"partner_code,omitempty"`
}

type ListCampaignsResponseDataItemLinksItem struct {
	Link      string   `json:"link"`
	Platform  string   `json:"platform"`
	Os        string   `json:"os"`
	Tags      []string `json:"tags"`
	LinkCode  *string  `json:"link_code,omitempty"`
	IsBlocked bool     `json:"is_blocked"`
	IsCustom  bool     `json:"is_custom"`
}

type ListCampaignsResponseDataItem struct {
	CampaignCode string                                   `json:"campaign_code"`
	Title        string                                   `json:"title"`
	LinkCount    int                                      `json:"link_count"`
	Archived     bool                                     `json:"archived"`
	BaseLink     string                                   `json:"base_link"`
	LinkCode     string                                   `json:"link_code"`
	Created      time.Time                                `json:"created"`
	Links        []ListCampaignsResponseDataItemLinksItem `json:"links"`
	RewardSchema string                                   `json:"reward_schema"`
}

type ListCampaignsResponseTotals struct {
	Count int `json:"count"`
}

type ListCampaignsResponse struct {
	Data   []ListCampaignsResponseDataItem `json:"data"`
	Totals ListCampaignsResponseTotals     `json:"totals"`
}

type CreateCampaignRequest struct {
	Title        string  `json:"title"`
	Description  *string `json:"description,omitempty"`
	RewardSchema *string `json:"reward_schema,omitempty"`
	PartnerCode  *string `json:"partner_code,omitempty"`
}

type CreateCampaignResponseLinksItem struct {
	Link      string   `json:"link"`
	Platform  string   `json:"platform"`
	Os        string   `json:"os"`
	Tags      []string `json:"tags"`
	LinkCode  *string  `json:"link_code,omitempty"`
	IsBlocked bool     `json:"is_blocked"`
	IsCustom  bool     `json:"is_custom"`
}

type CreateCampaignResponse struct {
	CampaignCode string                            `json:"campaign_code"`
	Title        string                            `json:"title"`
	LinkCount    int                               `json:"link_count"`
	Archived     bool                              `json:"archived"`
	BaseLink     string                            `json:"base_link"`
	LinkCode     string                            `json:"link_code"`
	Created      time.Time                         `json:"created"`
	Links        []CreateCampaignResponseLinksItem `json:"links"`
	RewardSchema string                            `json:"reward_schema"`
}

type CreateCampaignLinkRequest struct {
	Domain      string   `json:"domain"`
	Page        *string  `json:"page,omitempty"`
	Platform    *string  `json:"platform,omitempty"`
	Os          *string  `json:"os,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	PartnerCode *string  `json:"partner_code,omitempty"`
}

type CreateCampaignLinkResponse struct {
	Link      string   `json:"link"`
	Platform  string   `json:"platform"`
	Os        string   `json:"os"`
	Tags      []string `json:"tags"`
	LinkCode  *string  `json:"link_code,omitempty"`
	IsBlocked bool     `json:"is_blocked"`
	IsCustom  bool     `json:"is_custom"`
}

type CheckPartnerAffiliationRequest struct {
	Email string `json:"email"`
}

type CheckPartnerAffiliationResponse struct {
	Affiliation bool     `json:"affiliation"`
	Accounts    []string `json:"accounts"`
	ClientUID   *string  `json:"client_uid,omitempty"`
}

type PartnerLink struct {
	RewardSchema   string  `json:"reward_schema"`
	LinkCode       string  `json:"link_code"`
	IsDefault      bool    `json:"is_default"`
	IsBlocked      bool    `json:"is_blocked"`
	IsCustom       bool    `json:"is_custom"`
	PartnerAccount *string `json:"partner_account,omitempty"`
}

type PartnerCodeCreateResponse PartnerLink

type GetDefaultPartnerLinkResponse struct {
	FullDefaultLink string `json:"full_default_link"`
	Domain          string `json:"domain"`
	Code            string `json:"code"`
	Path            string `json:"path"`
	URL             string `json:"url"`
}

type ListPartnerLinksParams struct {
	IsBlocked    *bool   `json:"is_blocked,omitempty"`
	ExcludeRa    *bool   `json:"exclude_ra,omitempty"`
	RewardSchema *string `json:"reward_schema,omitempty"`
}

type ListPartnerLinksResponseDataItem struct {
	RewardSchema   string  `json:"reward_schema"`
	LinkCode       string  `json:"link_code"`
	IsDefault      bool    `json:"is_default"`
	IsBlocked      bool    `json:"is_blocked"`
	IsCustom       bool    `json:"is_custom"`
	PartnerAccount *string `json:"partner_account,omitempty"`
}

type ListPartnerLinksResponse struct {
	Data  []ListPartnerLinksResponseDataItem `json:"data"`
	Total int                                `json:"total"`
}

type IBCandidate struct {
	KycPassed         bool `json:"kyc_passed"`
	Clients           bool `json:"clients"`
	ReadyForPromotion bool `json:"ready_for_promotion"`
	Promoted          bool `json:"promoted"`
}

type PartnerTierStateQualificationTier struct {
	ID    *int    `json:"id,omitempty"`
	Name  *string `json:"name,omitempty"`
	Group *string `json:"group,omitempty"`
	Order *int    `json:"order,omitempty"`
}

type PartnerTierState struct {
	ClientsCount          int                                `json:"clients_count"`
	UsdVolume             float64                            `json:"usd_volume"`
	SubpartnersCount      int                                `json:"subpartners_count"`
	SubpartnersUsdVolume  float64                            `json:"subpartners_usd_volume"`
	RegisteredDt          time.Time                          `json:"registered_dt"`
	TierID                int                                `json:"tier_id"`
	TierName              string                             `json:"tier_name"`
	TierGroup             string                             `json:"tier_group"`
	TierOrder             int                                `json:"tier_order"`
	GracePeriodStartDt    *time.Time                         `json:"grace_period_start_dt,omitempty"`
	GracePeriodFinishDt   *time.Time                         `json:"grace_period_finish_dt,omitempty"`
	IsSecondLvl           bool                               `json:"is_second_lvl"`
	IBCandidate           *IBCandidate                       `json:"ib_candidate,omitempty"`
	Commission            map[string][]int                   `json:"commission,omitempty"`
	IsIB                  *bool                              `json:"is_ib,omitempty"`
	QualificationTier     *PartnerTierStateQualificationTier `json:"qualification_tier,omitempty"`
	LastGracePeriodStatus *string                            `json:"last_grace_period_status,omitempty"`
}

type FixPerLotTierReward struct {
	TierID      int      `json:"tier_id"`
	TierName    string   `json:"tier_name"`
	FirstLevel  float64  `json:"first_level"`
	SecondLevel *float64 `json:"second_level,omitempty"`
}

type FixPerLotGroup struct {
	Name    string                `json:"name"`
	Symbols []string              `json:"symbols"`
	Tiers   []FixPerLotTierReward `json:"tiers"`
}

type FixPerLotMatrix struct {
	Raw  []FixPerLotGroup `json:"raw,omitempty"`
	Zero []FixPerLotGroup `json:"zero,omitempty"`
}

type GetPartnerTierConditionsParams struct {
	Page     *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}

type TierConditionsRowCommission struct {
	FormulaForex     []int `json:"formula_forex"`
	FormulaClassicV2 []int `json:"formula_classic_v2"`
}

type TierConditionsRowConditionsItem struct {
	ID                   int     `json:"id"`
	UsdVolume            float64 `json:"usd_volume"`
	SubpartnersUsdVolume float64 `json:"subpartners_usd_volume"`
	ClientsCount         int     `json:"clients_count"`
	SubpartnersCount     int     `json:"subpartners_count"`
	IsDiscretionary      bool    `json:"is_discretionary"`
	IsIB                 bool    `json:"is_ib"`
	IsSecondLevel        bool    `json:"is_second_level"`
}

type TierConditionsRow struct {
	ID         int                               `json:"id"`
	Name       string                            `json:"name"`
	Group      string                            `json:"group"`
	Order      int                               `json:"order"`
	Commission *TierConditionsRowCommission      `json:"commission,omitempty"`
	Conditions []TierConditionsRowConditionsItem `json:"conditions"`
}

type TierConditionsMeta struct {
	Count int `json:"count"`
}

type TierConditionsResponse struct {
	Data []TierConditionsRow `json:"data"`
	Meta TierConditionsMeta  `json:"meta"`
}

type GetLotCommissionParams struct {
	Symbol      string `json:"symbol"`
	AccountType string `json:"account_type"`
}

type GetLotCommissionResponse struct {
	AccountType string             `json:"account_type"`
	Symbol      string             `json:"symbol"`
	Multipliers map[string]float64 `json:"multipliers"`
}

type ListReferralAgentLinksParams struct {
	Limit  *int `json:"limit,omitempty"`
	Offset *int `json:"offset,omitempty"`
}

type ReferralAgentListItem struct {
	ID                 int       `json:"id"`
	UID                string    `json:"uid"`
	Alias              string    `json:"alias"`
	Account            string    `json:"account"`
	PartnerAccount     string    `json:"partner_account"`
	LinkCode           string    `json:"link_code"`
	Status             string    `json:"status"`
	SharePerc          float64   `json:"share_perc"`
	Clients            int       `json:"clients"`
	SharedReports      []string  `json:"shared_reports"`
	AgentCommissionUsd *float64  `json:"agent_commission_usd,omitempty"`
	RewardUsd          *float64  `json:"reward_usd,omitempty"`
	Created            time.Time `json:"created"`
}

type CountTotals struct {
	Count int `json:"count"`
}

type ReferralAgentLinkListResponse struct {
	Data   []ReferralAgentListItem `json:"data"`
	Totals CountTotals             `json:"totals"`
}

type CreateReferralAgentLinkRequest struct {
	Alias string `json:"alias"`
	Email string `json:"email"`
}

type ReferralAgentLinkDetails struct {
	ID             int      `json:"id"`
	Alias          string   `json:"alias"`
	LinkCode       string   `json:"link_code"`
	Email          *string  `json:"email,omitempty"`
	Account        string   `json:"account"`
	PartnerAccount string   `json:"partner_account"`
	Status         string   `json:"status"`
	SharePerc      float64  `json:"share_perc"`
	SharedReports  []string `json:"shared_reports"`
}

type UpdateReferralAgentLinkRequest struct {
	Alias string `json:"alias"`
}

type ReferralAgentLinkUpdateResult struct {
	ID    int    `json:"id"`
	Alias string `json:"alias"`
}

type ListRebatesParams struct {
	Limit        *int     `json:"limit,omitempty"`
	Offset       *int     `json:"offset,omitempty"`
	DateFrom     *string  `json:"date_from,omitempty"`
	DateTo       *string  `json:"date_to,omitempty"`
	GroupID      []int64  `json:"group_id,omitempty"`
	Status       []string `json:"status,omitempty"`
	RebatePeriod []string `json:"rebate_period,omitempty"`
	Ordering     *string  `json:"ordering,omitempty"`
}

type ListRebatesResponseDataItem struct {
	ID                   int     `json:"id"`
	ClientsCount         int     `json:"clients_count"`
	ClientsApprovedCount int     `json:"clients_approved_count"`
	ClientsRejectedCount int     `json:"clients_rejected_count"`
	RewardUsd            float64 `json:"reward_usd"`
	TopayRebateUsd       float64 `json:"topay_rebate_usd"`
	Status               string  `json:"status"`
	RejectedRebateUsd    float64 `json:"rejected_rebate_usd"`
	ErrorRebateUsd       float64 `json:"error_rebate_usd"`
	ProcessedRebateUsd   float64 `json:"processed_rebate_usd"`
	GroupID              *int    `json:"group_id,omitempty"`
	GroupName            *string `json:"group_name,omitempty"`
	ClientsPendingCount  int     `json:"clients_pending_count"`
	PendingRewardUsd     float64 `json:"pending_reward_usd"`
	ClientsAccountsCount int     `json:"clients_accounts_count"`
	PeriodStartDate      *string `json:"period_start_date,omitempty"`
	PeriodEndDate        *string `json:"period_end_date,omitempty"`
	RebatePeriod         *string `json:"rebate_period,omitempty"`
}

type ListRebatesResponseTotals struct {
	Count               int     `json:"count"`
	ClientsPendingCount *int    `json:"clients_pending_count,omitempty"`
	TopayRebateUsd      float64 `json:"topay_rebate_usd"`
	PendingRebateUsd    float64 `json:"pending_rebate_usd"`
	PendingRewardUsd    float64 `json:"pending_reward_usd"`
	RewardUsd           float64 `json:"reward_usd"`
}

type ListRebatesResponse struct {
	Data   []ListRebatesResponseDataItem `json:"data"`
	Totals ListRebatesResponseTotals     `json:"totals"`
}

type ListRebateClientsParams struct {
	Limit             *int     `json:"limit,omitempty"`
	Offset            *int     `json:"offset,omitempty"`
	ClientAccountType []string `json:"client_account_type,omitempty"`
	PartnerAccount    []string `json:"partner_account,omitempty"`
	PartnerCode       []string `json:"partner_code,omitempty"`
	GroupID           []int64  `json:"group_id,omitempty"`
	Country           []string `json:"country,omitempty"`
	ClientAccount     []string `json:"client_account,omitempty"`
	ClientUID         []string `json:"client_uid,omitempty"`
	DateFrom          *string  `json:"date_from,omitempty"`
	DateTo            *string  `json:"date_to,omitempty"`
	Ordering          *string  `json:"ordering,omitempty"`
}

type ListRebateClientsResponseDataItemRebateSize struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

type ListRebateClientsResponseDataItem struct {
	ID                       int                                          `json:"id"`
	ClientUID                *string                                      `json:"client_uid,omitempty"`
	PartnerAccount           string                                       `json:"partner_account"`
	ClientAccount            string                                       `json:"client_account"`
	GroupID                  *int                                         `json:"group_id,omitempty"`
	VolumeLots               *float64                                     `json:"volume_lots,omitempty"`
	VolumeUsd                *float64                                     `json:"volume_usd,omitempty"`
	Reward                   *float64                                     `json:"reward,omitempty"`
	RewardUsd                *float64                                     `json:"reward_usd,omitempty"`
	ProcessedRebate          float64                                      `json:"processed_rebate"`
	ProcessedRebateUsd       float64                                      `json:"processed_rebate_usd"`
	RebatePercent            float64                                      `json:"rebate_percent"`
	RebateGroupPercent       *int                                         `json:"rebate_group_percent,omitempty"`
	GroupTitle               *string                                      `json:"group_title,omitempty"`
	ClientAccountType        string                                       `json:"client_account_type"`
	Country                  string                                       `json:"country"`
	PartnerCurrency          string                                       `json:"partner_currency"`
	PartnerCode              *string                                      `json:"partner_code,omitempty"`
	RegDate                  string                                       `json:"reg_date"`
	DestinationClientAccount *string                                      `json:"destination_client_account,omitempty"`
	RebateSize               *ListRebateClientsResponseDataItemRebateSize `json:"rebate_size,omitempty"`
}

type ListRebateClientsResponseTotals struct {
	Count              int     `json:"count"`
	GroupTitle         *string `json:"group_title,omitempty"`
	AssignClientsCount int     `json:"assign_clients_count"`
}

type ListRebateClientsResponse struct {
	Data   []ListRebateClientsResponseDataItem `json:"data"`
	Totals ListRebateClientsResponseTotals     `json:"totals"`
}

type UpdateRebateClientsRequest struct {
	ClientAccount []int   `json:"client_account"`
	RebatePercent float64 `json:"rebate_percent"`
}

type UpdateRebateClientRequest struct {
	RebatePercent            *float64 `json:"rebate_percent,omitempty"`
	DestinationClientAccount *int     `json:"destination_client_account,omitempty"`
}

type ListRebateGroupsParams struct {
	Limit        *int     `json:"limit,omitempty"`
	Offset       *int     `json:"offset,omitempty"`
	GroupType    []string `json:"group_type,omitempty"`
	GroupID      []int64  `json:"group_id,omitempty"`
	RebatePeriod []string `json:"rebate_period,omitempty"`
	LinkCode     []string `json:"link_code,omitempty"`
	Ordering     *string  `json:"ordering,omitempty"`
}

type ListRebateGroupsResponseDataItemRebateSize struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

type ListRebateGroupsResponseDataItem struct {
	ID                int                                        `json:"id"`
	PartnerUID        string                                     `json:"partner_uid"`
	GroupTitle        string                                     `json:"group_title"`
	GroupType         string                                     `json:"group_type"`
	ClientsCount      *int                                       `json:"clients_count,omitempty"`
	RebatePercent     *float64                                   `json:"rebate_percent,omitempty"`
	Created           time.Time                                  `json:"created"`
	IsDefault         bool                                       `json:"is_default"`
	RebateSize        ListRebateGroupsResponseDataItemRebateSize `json:"rebate_size"`
	RebatePeriod      string                                     `json:"rebate_period"`
	RebatePeriodValue *int                                       `json:"rebate_period_value,omitempty"`
	RebatePeriodStart *string                                    `json:"rebate_period_start,omitempty"`
	RebatePeriodEnd   *string                                    `json:"rebate_period_end,omitempty"`
	LinkCode          *string                                    `json:"link_code,omitempty"`
}

type ListRebateGroupsResponseTotals struct {
	Count   int `json:"count"`
	Clients int `json:"clients"`
}

type ListRebateGroupsResponse struct {
	Data   []ListRebateGroupsResponseDataItem `json:"data"`
	Totals ListRebateGroupsResponseTotals     `json:"totals"`
}

type CreateRebateGroupRequest struct {
	GroupTitle    string   `json:"group_title"`
	RebatePercent *float64 `json:"rebate_percent,omitempty"`
	GroupType     *string  `json:"group_type,omitempty"`
	IsDefault     *bool    `json:"is_default,omitempty"`
}

type RebateGroupRebateSize struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

type RebateGroup struct {
	ID                int                   `json:"id"`
	PartnerUID        string                `json:"partner_uid"`
	GroupTitle        string                `json:"group_title"`
	GroupType         string                `json:"group_type"`
	ClientsCount      *int                  `json:"clients_count,omitempty"`
	RebatePercent     *float64              `json:"rebate_percent,omitempty"`
	Created           time.Time             `json:"created"`
	IsDefault         bool                  `json:"is_default"`
	RebateSize        RebateGroupRebateSize `json:"rebate_size"`
	RebatePeriod      string                `json:"rebate_period"`
	RebatePeriodValue *int                  `json:"rebate_period_value,omitempty"`
	RebatePeriodStart *string               `json:"rebate_period_start,omitempty"`
	RebatePeriodEnd   *string               `json:"rebate_period_end,omitempty"`
	LinkCode          *string               `json:"link_code,omitempty"`
}

type GetRebateGroupResponseRebateSize struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

type GetRebateGroupResponse struct {
	ID                int                              `json:"id"`
	PartnerUID        string                           `json:"partner_uid"`
	GroupTitle        string                           `json:"group_title"`
	GroupType         string                           `json:"group_type"`
	ClientsCount      *int                             `json:"clients_count,omitempty"`
	RebatePercent     *float64                         `json:"rebate_percent,omitempty"`
	Created           time.Time                        `json:"created"`
	IsDefault         bool                             `json:"is_default"`
	RebateSize        GetRebateGroupResponseRebateSize `json:"rebate_size"`
	RebatePeriod      string                           `json:"rebate_period"`
	RebatePeriodValue *int                             `json:"rebate_period_value,omitempty"`
	RebatePeriodStart *string                          `json:"rebate_period_start,omitempty"`
	RebatePeriodEnd   *string                          `json:"rebate_period_end,omitempty"`
	LinkCode          *string                          `json:"link_code,omitempty"`
}

type UpdateRebateGroupRequest struct {
	GroupTitle        *string `json:"group_title,omitempty"`
	RebatePercent     float64 `json:"rebate_percent"`
	GroupType         *string `json:"group_type,omitempty"`
	IsDefault         *bool   `json:"is_default,omitempty"`
	RebatePeriod      *string `json:"rebate_period,omitempty"`
	RebatePeriodValue *int    `json:"rebate_period_value,omitempty"`
	LinkCode          *string `json:"link_code,omitempty"`
}

type RebateGroupUpdateRebateSize struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

type RebateGroupUpdate struct {
	ID                int                         `json:"id"`
	PartnerUID        string                      `json:"partner_uid"`
	GroupTitle        string                      `json:"group_title"`
	GroupType         string                      `json:"group_type"`
	ClientsCount      *int                        `json:"clients_count,omitempty"`
	RebatePercent     *float64                    `json:"rebate_percent,omitempty"`
	Created           time.Time                   `json:"created"`
	IsDefault         bool                        `json:"is_default"`
	RebateSize        RebateGroupUpdateRebateSize `json:"rebate_size"`
	RebatePeriod      string                      `json:"rebate_period"`
	RebatePeriodValue *int                        `json:"rebate_period_value,omitempty"`
	RebatePeriodStart *string                     `json:"rebate_period_start,omitempty"`
	RebatePeriodEnd   *string                     `json:"rebate_period_end,omitempty"`
	LinkCode          *string                     `json:"link_code,omitempty"`
	NeedApprove       bool                        `json:"need_approve"`
}

type DeleteRebateGroupResponse struct {
	Status string `json:"status"`
}

type ListRebateGroupClientsParams struct {
	Limit                    *int     `json:"limit,omitempty"`
	Offset                   *int     `json:"offset,omitempty"`
	ClientAccountType        []string `json:"client_account_type,omitempty"`
	PartnerAccount           []string `json:"partner_account,omitempty"`
	GroupID                  []int64  `json:"group_id,omitempty"`
	ClientAccount            []string `json:"client_account,omitempty"`
	DestinationClientAccount []string `json:"destination_client_account,omitempty"`
	ClientUID                []string `json:"client_uid,omitempty"`
	DateFrom                 *string  `json:"date_from,omitempty"`
	DateTo                   *string  `json:"date_to,omitempty"`
	Ordering                 *string  `json:"ordering,omitempty"`
}

type ListRebateGroupClientsResponseDataItemRebateSize struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

type ListRebateGroupClientsResponseDataItem struct {
	ID                       int                                               `json:"id"`
	ClientUID                *string                                           `json:"client_uid,omitempty"`
	PartnerAccount           string                                            `json:"partner_account"`
	ClientAccount            string                                            `json:"client_account"`
	GroupID                  *int                                              `json:"group_id,omitempty"`
	VolumeLots               *float64                                          `json:"volume_lots,omitempty"`
	VolumeUsd                *float64                                          `json:"volume_usd,omitempty"`
	Reward                   *float64                                          `json:"reward,omitempty"`
	RewardUsd                *float64                                          `json:"reward_usd,omitempty"`
	ProcessedRebate          float64                                           `json:"processed_rebate"`
	ProcessedRebateUsd       float64                                           `json:"processed_rebate_usd"`
	RebatePercent            float64                                           `json:"rebate_percent"`
	RebateGroupPercent       *int                                              `json:"rebate_group_percent,omitempty"`
	GroupTitle               *string                                           `json:"group_title,omitempty"`
	ClientAccountType        string                                            `json:"client_account_type"`
	Country                  string                                            `json:"country"`
	PartnerCurrency          string                                            `json:"partner_currency"`
	PartnerCode              *string                                           `json:"partner_code,omitempty"`
	RegDate                  string                                            `json:"reg_date"`
	DestinationClientAccount *string                                           `json:"destination_client_account,omitempty"`
	RebateSize               *ListRebateGroupClientsResponseDataItemRebateSize `json:"rebate_size,omitempty"`
}

type ListRebateGroupClientsResponseTotals struct {
	Count              int     `json:"count"`
	GroupTitle         *string `json:"group_title,omitempty"`
	AssignClientsCount int     `json:"assign_clients_count"`
}

type ListRebateGroupClientsResponse struct {
	Data   []ListRebateGroupClientsResponseDataItem `json:"data"`
	Totals ListRebateGroupClientsResponseTotals     `json:"totals"`
}

type AddRebateGroupClientsRequest struct {
	ClientAccount []int `json:"client_account"`
}

type RemoveRebateGroupClientsRequest struct {
	ClientAccount []int `json:"client_account"`
}

type ListRebateGroupRulesResponseTotals struct {
	Count int `json:"count"`
}

type ListRebateGroupRulesResponseDataItem struct {
	ID              int       `json:"id"`
	GroupID         int       `json:"group_id"`
	Name            string    `json:"name"`
	IsDefault       bool      `json:"is_default"`
	IsActive        bool      `json:"is_active"`
	Priority        *int      `json:"priority,omitempty"`
	RebateSize      float64   `json:"rebate_size"`
	AccountTypes    []string  `json:"account_types,omitempty"`
	MinRewardTvUsd  *float64  `json:"min_reward_tv_usd,omitempty"`
	MaxRewardTvUsd  *float64  `json:"max_reward_tv_usd,omitempty"`
	MinRewardTvLots *float64  `json:"min_reward_tv_lots,omitempty"`
	MaxRewardTvLots *float64  `json:"max_reward_tv_lots,omitempty"`
	Created         time.Time `json:"created"`
	Updated         time.Time `json:"updated"`
}

type ListRebateGroupRulesResponse struct {
	Totals ListRebateGroupRulesResponseTotals     `json:"totals"`
	Data   []ListRebateGroupRulesResponseDataItem `json:"data"`
}

type CreateRebateGroupRuleRequest struct {
	Name string `json:"name"`
}

type RebateRule struct {
	ID              int       `json:"id"`
	GroupID         int       `json:"group_id"`
	Name            string    `json:"name"`
	IsDefault       bool      `json:"is_default"`
	IsActive        bool      `json:"is_active"`
	Priority        *int      `json:"priority,omitempty"`
	RebateSize      float64   `json:"rebate_size"`
	AccountTypes    []string  `json:"account_types,omitempty"`
	MinRewardTvUsd  *float64  `json:"min_reward_tv_usd,omitempty"`
	MaxRewardTvUsd  *float64  `json:"max_reward_tv_usd,omitempty"`
	MinRewardTvLots *float64  `json:"min_reward_tv_lots,omitempty"`
	MaxRewardTvLots *float64  `json:"max_reward_tv_lots,omitempty"`
	Created         time.Time `json:"created"`
	Updated         time.Time `json:"updated"`
}

type UpdateRebateGroupRuleRequest struct {
	Name            *string  `json:"name,omitempty"`
	RebateSize      *float64 `json:"rebate_size,omitempty"`
	AccountTypes    []string `json:"account_types,omitempty"`
	MinRewardTvUsd  *float64 `json:"min_reward_tv_usd,omitempty"`
	MaxRewardTvUsd  *float64 `json:"max_reward_tv_usd,omitempty"`
	MinRewardTvLots *float64 `json:"min_reward_tv_lots,omitempty"`
	MaxRewardTvLots *float64 `json:"max_reward_tv_lots,omitempty"`
	Priority        *int     `json:"priority,omitempty"`
}

type ListRebateHistoryParams struct {
	Limit    *int    `json:"limit,omitempty"`
	Offset   *int    `json:"offset,omitempty"`
	Ordering *string `json:"ordering,omitempty"`
}

type ListRebateHistoryResponseDataItem struct {
	ID                       int     `json:"id"`
	PartnerAccount           string  `json:"partner_account"`
	ClientAccount            string  `json:"client_account"`
	ClientAccountType        *string `json:"client_account_type,omitempty"`
	RebateGroupTitle         *string `json:"rebate_group_title,omitempty"`
	VolumeLots               float64 `json:"volume_lots"`
	Reward                   float64 `json:"reward"`
	RewardUsd                float64 `json:"reward_usd"`
	Rebate                   float64 `json:"rebate"`
	RebateUsd                float64 `json:"rebate_usd"`
	RebatePercent            float64 `json:"rebate_percent"`
	Status                   string  `json:"status"`
	ErrorCode                *string `json:"error_code,omitempty"`
	DestinationClientAccount *string `json:"destination_client_account,omitempty"`
	ProcessedDate            *string `json:"processed_date,omitempty"`
	RewardDate               string  `json:"reward_date"`
	GroupID                  *int    `json:"group_id,omitempty"`
}

type ListRebateHistoryResponseTotals struct {
	ID                   *int     `json:"id,omitempty"`
	Date                 *string  `json:"date,omitempty"`
	ClientsCount         int      `json:"clients_count"`
	ClientsApprovedCount *int     `json:"clients_approved_count,omitempty"`
	ClientsRejectedCount *int     `json:"clients_rejected_count,omitempty"`
	RewardUsd            float64  `json:"reward_usd"`
	TopayRebateUsd       float64  `json:"topay_rebate_usd"`
	Status               *string  `json:"status,omitempty"`
	RejectedRebateUsd    *float64 `json:"rejected_rebate_usd,omitempty"`
	ErrorRebateUsd       *float64 `json:"error_rebate_usd,omitempty"`
	ProcessedRebateUsd   *float64 `json:"processed_rebate_usd,omitempty"`
	GroupID              *int     `json:"group_id,omitempty"`
	GroupName            *string  `json:"group_name,omitempty"`
	ClientsPendingCount  *int     `json:"clients_pending_count,omitempty"`
	PendingRewardUsd     float64  `json:"pending_reward_usd"`
}

type ListRebateHistoryResponse struct {
	Data   []ListRebateHistoryResponseDataItem `json:"data"`
	Totals ListRebateHistoryResponseTotals     `json:"totals"`
}

type ListRebatePaymentsParams struct {
	Limit    *int    `json:"limit,omitempty"`
	Offset   *int    `json:"offset,omitempty"`
	Ordering *string `json:"ordering,omitempty"`
}

type ListRebatePaymentsResponseDataItem struct {
	ID                       int     `json:"id"`
	PartnerAccount           string  `json:"partner_account"`
	Status                   string  `json:"status"`
	ClientAccount            string  `json:"client_account"`
	ClientAccountType        *string `json:"client_account_type,omitempty"`
	DestinationClientAccount *string `json:"destination_client_account,omitempty"`
	Reward                   float64 `json:"reward"`
	RewardUsd                float64 `json:"reward_usd"`
	VolumeLots               float64 `json:"volume_lots"`
	Rebate                   float64 `json:"rebate"`
	RebateUsd                float64 `json:"rebate_usd"`
	ProcessedDate            *string `json:"processed_date,omitempty"`
	ErrorCode                *string `json:"error_code,omitempty"`
}

type ListRebatePaymentsResponseTotals struct {
	Count              int     `json:"count"`
	Reward             float64 `json:"reward"`
	RewardUsd          float64 `json:"reward_usd"`
	VolumeLots         float64 `json:"volume_lots"`
	ProcessedRebate    float64 `json:"processed_rebate"`
	ProcessedRebateUsd float64 `json:"processed_rebate_usd"`
	RejectedRebateUsd  float64 `json:"rejected_rebate_usd"`
	ErrorRebateUsd     float64 `json:"error_rebate_usd"`
}

type ListRebatePaymentsResponse struct {
	Data   []ListRebatePaymentsResponseDataItem `json:"data"`
	Totals ListRebatePaymentsResponseTotals     `json:"totals"`
}

type ListRebatePaymentRebateRowsParams struct {
	Limit    *int    `json:"limit,omitempty"`
	Offset   *int    `json:"offset,omitempty"`
	Ordering *string `json:"ordering,omitempty"`
}

type ListRebatePaymentRebateRowsResponseDataItem struct {
	ID                       int     `json:"id"`
	PartnerAccount           string  `json:"partner_account"`
	ClientAccount            string  `json:"client_account"`
	ClientAccountType        *string `json:"client_account_type,omitempty"`
	RebateGroupTitle         *string `json:"rebate_group_title,omitempty"`
	VolumeLots               float64 `json:"volume_lots"`
	Reward                   float64 `json:"reward"`
	RewardUsd                float64 `json:"reward_usd"`
	Rebate                   float64 `json:"rebate"`
	RebateUsd                float64 `json:"rebate_usd"`
	RebatePercent            float64 `json:"rebate_percent"`
	Status                   string  `json:"status"`
	ErrorCode                *string `json:"error_code,omitempty"`
	DestinationClientAccount *string `json:"destination_client_account,omitempty"`
	ProcessedDate            *string `json:"processed_date,omitempty"`
	RewardDate               string  `json:"reward_date"`
	GroupID                  *int    `json:"group_id,omitempty"`
}

type ListRebatePaymentRebateRowsResponseTotals struct {
	Status                   *string `json:"status,omitempty"`
	ErrorCode                *string `json:"error_code,omitempty"`
	PartnerAccount           *string `json:"partner_account,omitempty"`
	ClientAccount            *string `json:"client_account,omitempty"`
	DestinationClientAccount *string `json:"destination_client_account,omitempty"`
	ProcessedDate            *string `json:"processed_date,omitempty"`
	VolumeLots               float64 `json:"volume_lots"`
	RewardUsd                float64 `json:"reward_usd"`
	TopayRebateUsd           float64 `json:"topay_rebate_usd"`
	RejectedRebateUsd        float64 `json:"rejected_rebate_usd"`
	ErrorRebateUsd           float64 `json:"error_rebate_usd"`
	ProcessedRebateUsd       float64 `json:"processed_rebate_usd"`
	TotalRebateUsd           float64 `json:"total_rebate_usd"`
	ClientsCount             int     `json:"clients_count"`
}

type ListRebatePaymentRebateRowsResponse struct {
	Data   []ListRebatePaymentRebateRowsResponseDataItem `json:"data"`
	Totals ListRebatePaymentRebateRowsResponseTotals     `json:"totals"`
}

type ListRebateAggregatesParams struct {
	Limit         *int     `json:"limit,omitempty"`
	Offset        *int     `json:"offset,omitempty"`
	ClientAccount []string `json:"client_account,omitempty"`
	Status        []string `json:"status,omitempty"`
	Ordering      *string  `json:"ordering,omitempty"`
}

type ListRebateAggregatesResponseDataItem struct {
	RebateRowsIds            []int   `json:"rebate_rows_ids"`
	PartnerAccount           string  `json:"partner_account"`
	ClientAccount            string  `json:"client_account"`
	ClientAccountType        *string `json:"client_account_type,omitempty"`
	DestinationClientAccount *string `json:"destination_client_account,omitempty"`
	VolumeLots               float64 `json:"volume_lots"`
	RebatePercent            float64 `json:"rebate_percent"`
	Reward                   float64 `json:"reward"`
	RewardUsd                float64 `json:"reward_usd"`
	Rebate                   float64 `json:"rebate"`
	RebateUsd                float64 `json:"rebate_usd"`
	Status                   string  `json:"status"`
	ErrorCode                *string `json:"error_code,omitempty"`
}

type ListRebateAggregatesResponseTotals struct {
	ID                   *int     `json:"id,omitempty"`
	Date                 *string  `json:"date,omitempty"`
	ClientsCount         int      `json:"clients_count"`
	ClientsApprovedCount *int     `json:"clients_approved_count,omitempty"`
	ClientsRejectedCount *int     `json:"clients_rejected_count,omitempty"`
	RewardUsd            *float64 `json:"reward_usd,omitempty"`
	TopayRebateUsd       *float64 `json:"topay_rebate_usd,omitempty"`
	Status               *string  `json:"status,omitempty"`
	RejectedRebateUsd    *float64 `json:"rejected_rebate_usd,omitempty"`
	ErrorRebateUsd       *float64 `json:"error_rebate_usd,omitempty"`
	ProcessedRebateUsd   *float64 `json:"processed_rebate_usd,omitempty"`
	GroupID              *int     `json:"group_id,omitempty"`
	GroupName            *string  `json:"group_name,omitempty"`
	ClientsPendingCount  *int     `json:"clients_pending_count,omitempty"`
	PendingRewardUsd     *float64 `json:"pending_reward_usd,omitempty"`
}

type ListRebateAggregatesResponse struct {
	Data   []ListRebateAggregatesResponseDataItem `json:"data"`
	Totals ListRebateAggregatesResponseTotals     `json:"totals"`
}

type ListRebateClientsByRebateParams struct {
	Limit    *int    `json:"limit,omitempty"`
	Offset   *int    `json:"offset,omitempty"`
	Ordering *string `json:"ordering,omitempty"`
}

type ListRebateClientsByRebateResponseDataItem struct {
	ID                       int     `json:"id"`
	PartnerAccount           string  `json:"partner_account"`
	ClientAccount            string  `json:"client_account"`
	ClientAccountType        *string `json:"client_account_type,omitempty"`
	RebateGroupTitle         *string `json:"rebate_group_title,omitempty"`
	VolumeLots               float64 `json:"volume_lots"`
	Reward                   float64 `json:"reward"`
	RewardUsd                float64 `json:"reward_usd"`
	Rebate                   float64 `json:"rebate"`
	RebateUsd                float64 `json:"rebate_usd"`
	RebatePercent            float64 `json:"rebate_percent"`
	Status                   string  `json:"status"`
	ErrorCode                *string `json:"error_code,omitempty"`
	DestinationClientAccount *string `json:"destination_client_account,omitempty"`
	ProcessedDate            *string `json:"processed_date,omitempty"`
	RewardDate               string  `json:"reward_date"`
	GroupID                  *int    `json:"group_id,omitempty"`
}

type ListRebateClientsByRebateResponseTotals struct {
	ID                   int     `json:"id"`
	Date                 string  `json:"date"`
	ClientsCount         int     `json:"clients_count"`
	ClientsApprovedCount int     `json:"clients_approved_count"`
	ClientsRejectedCount int     `json:"clients_rejected_count"`
	RewardUsd            float64 `json:"reward_usd"`
	TopayRebateUsd       float64 `json:"topay_rebate_usd"`
	Status               string  `json:"status"`
	RejectedRebateUsd    float64 `json:"rejected_rebate_usd"`
	ErrorRebateUsd       float64 `json:"error_rebate_usd"`
	ProcessedRebateUsd   float64 `json:"processed_rebate_usd"`
	GroupID              *int    `json:"group_id,omitempty"`
	GroupName            *string `json:"group_name,omitempty"`
	ClientsPendingCount  int     `json:"clients_pending_count"`
	PendingRewardUsd     float64 `json:"pending_reward_usd"`
}

type ListRebateClientsByRebateResponse struct {
	Data   []ListRebateClientsByRebateResponseDataItem `json:"data"`
	Totals ListRebateClientsByRebateResponseTotals     `json:"totals"`
}

type UpdateRebateRowDestinationsRequest struct {
	RebateRowID              *int  `json:"rebate_row_id,omitempty"`
	RebateRowIds             []int `json:"rebate_row_ids,omitempty"`
	DestinationClientAccount int   `json:"destination_client_account"`
}

type ListReportClientsParams struct {
	Limit                          *int     `json:"limit,omitempty"`
	Offset                         *int     `json:"offset,omitempty"`
	PartnerAccount                 []string `json:"partner_account,omitempty"`
	ClientUID                      []string `json:"client_uid,omitempty"`
	ShortClientUID                 []string `json:"short_client_uid,omitempty"`
	ClientCountry                  []string `json:"client_country,omitempty"`
	RegDateFrom                    *string  `json:"reg_date_from,omitempty"`
	RegDateTo                      *string  `json:"reg_date_to,omitempty"`
	TradeFnFrom                    *string  `json:"trade_fn_from,omitempty"`
	TradeFnTo                      *string  `json:"trade_fn_to,omitempty"`
	ClientStatus                   []string `json:"client_status,omitempty"`
	ClientContactSharingStatus     []string `json:"client_contact_sharing_status,omitempty"`
	ContactSharingProgressStatus   []string `json:"contact_sharing_progress_status,omitempty"`
	LastClientContactSharingDtFrom *string  `json:"last_client_contact_sharing_dt_from,omitempty"`
	LastClientContactSharingDtTo   *string  `json:"last_client_contact_sharing_dt_to,omitempty"`
	Ordering                       *string  `json:"ordering,omitempty"`
}

type ListReportClientsResponseDataItem struct {
	PartnerAccount              string     `json:"partner_account"`
	ClientUID                   string     `json:"client_uid"`
	RegDate                     string     `json:"reg_date"`
	ClientCountry               string     `json:"client_country"`
	VolumeLots                  float64    `json:"volume_lots"`
	VolumeMlnUsd                float64    `json:"volume_mln_usd"`
	RewardUsd                   string     `json:"reward_usd"`
	TradeFn                     *string    `json:"trade_fn,omitempty"`
	ClientContactSharingStatus  string     `json:"client_contact_sharing_status"`
	ClientStatus                string     `json:"client_status"`
	LastPartnerContactSharingDt *time.Time `json:"last_partner_contact_sharing_dt,omitempty"`
	Comment                     *string    `json:"comment,omitempty"`
	RebateAmountUsd             float64    `json:"rebate_amount_usd"`
	KycPassed                   bool       `json:"kyc_passed"`
	FtdReceived                 bool       `json:"ftd_received"`
	FttMade                     bool       `json:"ftt_made"`
	LastClientContactSharingDt  *time.Time `json:"last_client_contact_sharing_dt,omitempty"`
	ClientBalance               int        `json:"client_balance"`
	ClientEquity                int        `json:"client_equity"`
	DepositAmount               int        `json:"deposit_amount"`
	FtdAmount                   int        `json:"ftd_amount"`
	LastWeekFailedDepositCount  int        `json:"last_week_failed_deposit_count"`
}

type ListReportClientsResponseTotals struct {
	Count               int        `json:"count"`
	VolumeLots          float64    `json:"volume_lots"`
	VolumeMlnUsd        float64    `json:"volume_mln_usd"`
	RewardUsd           string     `json:"reward_usd"`
	ServerDt            *time.Time `json:"server_dt,omitempty"`
	AvailableForRequest int        `json:"available_for_request"`
}

type ListReportClientsResponse struct {
	Data   []ListReportClientsResponseDataItem `json:"data"`
	Totals ListReportClientsResponseTotals     `json:"totals"`
}

type ListRewardReportsParams struct {
	Limit              *int     `json:"limit,omitempty"`
	Offset             *int     `json:"offset,omitempty"`
	AggregateBy        string   `json:"aggregate_by"`
	ClientAccount      []string `json:"client_account,omitempty"`
	ClientAccountType  []string `json:"client_account_type,omitempty"`
	ClientUID          []string `json:"client_uid,omitempty"`
	Country            []string `json:"country,omitempty"`
	Platform           []string `json:"platform,omitempty"`
	Currency           *string  `json:"currency,omitempty"`
	LinkCode           []string `json:"link_code,omitempty"`
	PartnerAccount     []string `json:"partner_account,omitempty"`
	PartnerAccountName []string `json:"partner_account_name,omitempty"`
	RewardDateFrom     *string  `json:"reward_date_from,omitempty"`
	RewardDateTo       *string  `json:"reward_date_to,omitempty"`
	SubpartnerAccount  []string `json:"subpartner_account,omitempty"`
	Ordering           *string  `json:"ordering,omitempty"`
}

type ListRewardReportsResponseDataItem struct {
	ClientAccount      *string   `json:"client_account,omitempty"`
	ClientAccountType  *string   `json:"client_account_type,omitempty"`
	ClientUID          *string   `json:"client_uid,omitempty"`
	Country            *string   `json:"country,omitempty"`
	Platform           *string   `json:"platform,omitempty"`
	Currency           string    `json:"currency"`
	LinkCode           *string   `json:"link_code,omitempty"`
	OrdersCount        int       `json:"orders_count"`
	PartnerAccount     string    `json:"partner_account"`
	PartnerAccountName *string   `json:"partner_account_name,omitempty"`
	Reward             string    `json:"reward"`
	RewardDate         time.Time `json:"reward_date"`
	RewardUsd          string    `json:"reward_usd"`
	SubpartnerAccount  *string   `json:"subpartner_account,omitempty"`
	VolumeLots         float64   `json:"volume_lots"`
	VolumeMlnUsd       float64   `json:"volume_mln_usd"`
}

type ListRewardReportsResponseTotals struct {
	Count        int      `json:"count"`
	VolumeMlnUsd float64  `json:"volume_mln_usd"`
	VolumeLots   float64  `json:"volume_lots"`
	Reward       string   `json:"reward"`
	RewardUsd    string   `json:"reward_usd"`
	OrdersCount  int      `json:"orders_count"`
	Currency     []string `json:"currency"`
}

type ListRewardReportsResponse struct {
	Data   []ListRewardReportsResponseDataItem `json:"data"`
	Totals ListRewardReportsResponseTotals     `json:"totals"`
}

type ListSecondLevelRewardReportsParams struct {
	Limit              *int     `json:"limit,omitempty"`
	Offset             *int     `json:"offset,omitempty"`
	AggregateBy        string   `json:"aggregate_by"`
	ClientAccount      []string `json:"client_account,omitempty"`
	ClientAccountType  []string `json:"client_account_type,omitempty"`
	ClientUID          []string `json:"client_uid,omitempty"`
	Country            []string `json:"country,omitempty"`
	Platform           []string `json:"platform,omitempty"`
	Currency           *string  `json:"currency,omitempty"`
	LinkCode           []string `json:"link_code,omitempty"`
	PartnerAccount     []string `json:"partner_account,omitempty"`
	PartnerAccountName []string `json:"partner_account_name,omitempty"`
	RewardDateFrom     *string  `json:"reward_date_from,omitempty"`
	RewardDateTo       *string  `json:"reward_date_to,omitempty"`
	SubpartnerAccount  []string `json:"subpartner_account,omitempty"`
	Ordering           *string  `json:"ordering,omitempty"`
}

type ListSecondLevelRewardReportsResponseDataItem struct {
	ClientAccount      *string   `json:"client_account,omitempty"`
	ClientAccountType  *string   `json:"client_account_type,omitempty"`
	ClientUID          *string   `json:"client_uid,omitempty"`
	Country            *string   `json:"country,omitempty"`
	Platform           *string   `json:"platform,omitempty"`
	Currency           string    `json:"currency"`
	LinkCode           *string   `json:"link_code,omitempty"`
	OrdersCount        int       `json:"orders_count"`
	PartnerAccount     string    `json:"partner_account"`
	PartnerAccountName *string   `json:"partner_account_name,omitempty"`
	Reward             string    `json:"reward"`
	RewardDate         time.Time `json:"reward_date"`
	RewardUsd          string    `json:"reward_usd"`
	SubpartnerAccount  *string   `json:"subpartner_account,omitempty"`
	VolumeLots         float64   `json:"volume_lots"`
	VolumeMlnUsd       float64   `json:"volume_mln_usd"`
}

type ListSecondLevelRewardReportsResponseTotals struct {
	Count        int      `json:"count"`
	VolumeMlnUsd float64  `json:"volume_mln_usd"`
	VolumeLots   float64  `json:"volume_lots"`
	Reward       string   `json:"reward"`
	RewardUsd    string   `json:"reward_usd"`
	OrdersCount  int      `json:"orders_count"`
	Currency     []string `json:"currency"`
}

type ListSecondLevelRewardReportsResponse struct {
	Data   []ListSecondLevelRewardReportsResponseDataItem `json:"data"`
	Totals ListSecondLevelRewardReportsResponseTotals     `json:"totals"`
}

type ListReportClientAccountsParams struct {
	Limit                      *int     `json:"limit,omitempty"`
	Offset                     *int     `json:"offset,omitempty"`
	PartnerAccountName         []string `json:"partner_account_name,omitempty"`
	PartnerAccount             []string `json:"partner_account,omitempty"`
	PartnerCode                []string `json:"partner_code,omitempty"`
	ClientCountry              []string `json:"client_country,omitempty"`
	Platform                   []string `json:"platform,omitempty"`
	ClientUID                  []string `json:"client_uid,omitempty"`
	ClientAccount              []string `json:"client_account,omitempty"`
	ClientAccountType          []string `json:"client_account_type,omitempty"`
	ClientAccountCreatedFrom   *string  `json:"client_account_created_from,omitempty"`
	ClientAccountCreatedTo     *string  `json:"client_account_created_to,omitempty"`
	ClientAccountLastTradeFrom *string  `json:"client_account_last_trade_from,omitempty"`
	ClientAccountLastTradeTo   *string  `json:"client_account_last_trade_to,omitempty"`
	Comment                    *string  `json:"comment,omitempty"`
	Ordering                   *string  `json:"ordering,omitempty"`
}

type ListReportClientAccountsResponseDataItem struct {
	ID                     int     `json:"id"`
	PartnerAccount         string  `json:"partner_account"`
	PartnerAccountName     string  `json:"partner_account_name"`
	PartnerAccountCurrency string  `json:"partner_account_currency"`
	PartnerCode            *string `json:"partner_code,omitempty"`
	ClientUID              *string `json:"client_uid,omitempty"`
	ClientAccount          string  `json:"client_account"`
	ClientAccountType      *string `json:"client_account_type,omitempty"`
	ClientCountry          string  `json:"client_country"`
	Platform               *string `json:"platform,omitempty"`
	ClientAccountCreated   string  `json:"client_account_created"`
	ClientAccountLastTrade *string `json:"client_account_last_trade,omitempty"`
	VolumeLots             string  `json:"volume_lots"`
	VolumeMlnUsd           string  `json:"volume_mln_usd"`
	Reward                 string  `json:"reward"`
	RewardUsd              string  `json:"reward_usd"`
	Comment                *string `json:"comment,omitempty"`
}

type ListReportClientAccountsResponseTotals struct {
	Count                  int      `json:"count"`
	ClientsCount           int      `json:"clients_count"`
	VolumeMlnUsd           string   `json:"volume_mln_usd"`
	VolumeLots             string   `json:"volume_lots"`
	Reward                 string   `json:"reward"`
	RewardUsd              string   `json:"reward_usd"`
	PartnerAccountCurrency []string `json:"partner_account_currency"`
}

type ListReportClientAccountsResponse struct {
	Data   []ListReportClientAccountsResponseDataItem `json:"data"`
	Totals ListReportClientAccountsResponseTotals     `json:"totals"`
}

type ListSecondLevelReportClientAccountsParams struct {
	Limit                      *int     `json:"limit,omitempty"`
	Offset                     *int     `json:"offset,omitempty"`
	PartnerAccountName         []string `json:"partner_account_name,omitempty"`
	PartnerAccount             []string `json:"partner_account,omitempty"`
	SubpartnerUID              []string `json:"subpartner_uid,omitempty"`
	SubpartnerAccount          []string `json:"subpartner_account,omitempty"`
	ClientUID                  []string `json:"client_uid,omitempty"`
	ClientCountry              []string `json:"client_country,omitempty"`
	Platform                   []string `json:"platform,omitempty"`
	ClientAccountCreatedFrom   *string  `json:"client_account_created_from,omitempty"`
	ClientAccountCreatedTo     *string  `json:"client_account_created_to,omitempty"`
	ClientAccountLastTradeFrom *string  `json:"client_account_last_trade_from,omitempty"`
	ClientAccountLastTradeTo   *string  `json:"client_account_last_trade_to,omitempty"`
	Ordering                   *string  `json:"ordering,omitempty"`
}

type ListSecondLevelReportClientAccountsResponseDataItem struct {
	ID                     int     `json:"id"`
	PartnerAccount         string  `json:"partner_account"`
	PartnerAccountName     string  `json:"partner_account_name"`
	PartnerAccountCurrency string  `json:"partner_account_currency"`
	SubpartnerUID          *string `json:"subpartner_uid,omitempty"`
	SubpartnerAccount      *string `json:"subpartner_account,omitempty"`
	ClientUID              *string `json:"client_uid,omitempty"`
	ClientAccount          *string `json:"client_account,omitempty"`
	ClientCountry          string  `json:"client_country"`
	Platform               *string `json:"platform,omitempty"`
	ClientAccountCreated   string  `json:"client_account_created"`
	ClientAccountLastTrade *string `json:"client_account_last_trade,omitempty"`
	VolumeLots             string  `json:"volume_lots"`
	VolumeMlnUsd           string  `json:"volume_mln_usd"`
	Reward                 string  `json:"reward"`
	RewardUsd              string  `json:"reward_usd"`
	Comment                *string `json:"comment,omitempty"`
}

type ListSecondLevelReportClientAccountsResponseTotals struct {
	Count                  int      `json:"count"`
	ClientsCount           int      `json:"clients_count"`
	VolumeMlnUsd           string   `json:"volume_mln_usd"`
	VolumeLots             string   `json:"volume_lots"`
	Reward                 string   `json:"reward"`
	RewardUsd              string   `json:"reward_usd"`
	PartnerAccountCurrency []string `json:"partner_account_currency"`
}

type ListSecondLevelReportClientAccountsResponse struct {
	Data   []ListSecondLevelReportClientAccountsResponseDataItem `json:"data"`
	Totals ListSecondLevelReportClientAccountsResponseTotals     `json:"totals"`
}

type CreateReportClientCommentRequest struct {
	PartnerAccount string  `json:"partner_account"`
	ClientAccount  string  `json:"client_account"`
	Comment        string  `json:"comment"`
	CommentType    *string `json:"comment_type,omitempty"`
}

type CreateReportClientCommentResponse struct {
	Status string `json:"status"`
}

type ListDailyClientRegistrationsParams struct {
	RegDateFrom string `json:"reg_date_from"`
	RegDateTo   string `json:"reg_date_to"`
}

type ListDailyClientRegistrationsResponseDataItem struct {
	Amount  int    `json:"amount"`
	RegDate string `json:"reg_date"`
}

type ListDailyClientRegistrationsResponseTotals struct {
	Amount int `json:"amount"`
}

type ListDailyClientRegistrationsResponse struct {
	Data   []ListDailyClientRegistrationsResponseDataItem `json:"data"`
	Totals ListDailyClientRegistrationsResponseTotals     `json:"totals"`
}

type ListSubpartnerReportsParams struct {
	Limit                     *int     `json:"limit,omitempty"`
	Offset                    *int     `json:"offset,omitempty"`
	PartnerAccount            []string `json:"partner_account,omitempty"`
	PartnerAccountName        []string `json:"partner_account_name,omitempty"`
	RegDate                   *string  `json:"reg_date,omitempty"`
	RegDateFrom               *string  `json:"reg_date_from,omitempty"`
	RegDateTo                 *string  `json:"reg_date_to,omitempty"`
	LastSubclientRewardDtFrom *string  `json:"last_subclient_reward_dt_from,omitempty"`
	LastSubclientRewardDtTo   *string  `json:"last_subclient_reward_dt_to,omitempty"`
	SubpartnerUID             []string `json:"subpartner_uid,omitempty"`
	SubpartnerAccount         []string `json:"subpartner_account,omitempty"`
	SubpartnerStatus          []string `json:"subpartner_status,omitempty"`
	Comment                   *string  `json:"comment,omitempty"`
	Ordering                  *string  `json:"ordering,omitempty"`
}

type ListSubpartnerReportsResponseDataItem struct {
	PartnerAccount         string     `json:"partner_account"`
	RegDate                string     `json:"reg_date"`
	SubclientsCount        int        `json:"subclients_count"`
	SubclientsVolumeLots   float64    `json:"subclients_volume_lots"`
	SubclientsVolumeMlnUsd float64    `json:"subclients_volume_mln_usd"`
	LastSubclientRewardDt  *time.Time `json:"last_subclient_reward_dt,omitempty"`
	PartnerAccountName     *string    `json:"partner_account_name,omitempty"`
	SubpartnerUID          string     `json:"subpartner_uid"`
	SubpartnerAccount      string     `json:"subpartner_account"`
	SubpartnerTier         string     `json:"subpartner_tier"`
	SubpartnerTierOrder    int        `json:"subpartner_tier_order"`
	SubclientCommissionUsd float64    `json:"subclient_commission_usd"`
	Comment                *string    `json:"comment,omitempty"`
}

type ListSubpartnerReportsResponseTotals struct {
	CountSubpartners        int      `json:"count_subpartners"`
	CountSubpartnersAccount int      `json:"count_subpartners_account"`
	SubclientsCount         *int     `json:"subclients_count,omitempty"`
	SubclientsVolumeLots    *float64 `json:"subclients_volume_lots,omitempty"`
	SubclientsVolumeMlnUsd  *float64 `json:"subclients_volume_mln_usd,omitempty"`
}

type ListSubpartnerReportsResponse struct {
	Data   []ListSubpartnerReportsResponseDataItem `json:"data"`
	Totals ListSubpartnerReportsResponseTotals     `json:"totals"`
}

type ListConversionReportsParams struct {
	Limit          *int     `json:"limit,omitempty"`
	Offset         *int     `json:"offset,omitempty"`
	DateFrom       *string  `json:"date_from,omitempty"`
	DateTo         *string  `json:"date_to,omitempty"`
	Country        []string `json:"country,omitempty"`
	CampaignCode   []string `json:"campaign_code,omitempty"`
	CampaignTitle  *string  `json:"campaign_title,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	ReferrerDomain *string  `json:"referrer_domain,omitempty"`
	GroupBy        string   `json:"group_by"`
	Ordering       string   `json:"ordering"`
}

type ListConversionReportsResponseDataItem struct {
	GroupFields []map[string]any `json:"group_fields"`
}

type ListConversionReportsResponseTotals struct {
	Count              int     `json:"count"`
	ClickCount         int     `json:"click_count"`
	RegistrationCount  int     `json:"registration_count"`
	DepositCount       int     `json:"deposit_count"`
	DepositUsd         int     `json:"deposit_usd"`
	TradeStartingCount int     `json:"trade_starting_count"`
	VolumeMlnUsd       float64 `json:"volume_mln_usd"`
	RewardUsd          float64 `json:"reward_usd"`
	VolumeLots         float64 `json:"volume_lots"`
	Conversion         float64 `json:"conversion"`
	ImpressionCount    int     `json:"impression_count"`
	Spend              float64 `json:"spend"`
}

type ListConversionReportsResponse struct {
	Data   []ListConversionReportsResponseDataItem `json:"data"`
	Totals ListConversionReportsResponseTotals     `json:"totals"`
}

type GetCampaignConversionReportParams struct {
	DateFrom       *string  `json:"date_from,omitempty"`
	DateTo         *string  `json:"date_to,omitempty"`
	Country        []string `json:"country,omitempty"`
	CampaignTitle  *string  `json:"campaign_title,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	ReferrerDomain *string  `json:"referrer_domain,omitempty"`
}

type GetCampaignConversionReportResponseDataItem struct {
	ClickCount         int     `json:"click_count"`
	RegistrationCount  int     `json:"registration_count"`
	DepositCount       int     `json:"deposit_count"`
	DepositUsd         int     `json:"deposit_usd"`
	TradeStartingCount int     `json:"trade_starting_count"`
	VolumeMlnUsd       float64 `json:"volume_mln_usd"`
	RewardUsd          float64 `json:"reward_usd"`
	VolumeLots         float64 `json:"volume_lots"`
	Conversion         float64 `json:"conversion"`
	ImpressionCount    int     `json:"impression_count"`
	Spend              float64 `json:"spend"`
	Ctr                float64 `json:"ctr"`
	Roi                float64 `json:"roi"`
	Cpc                float64 `json:"cpc"`
	Cpr                float64 `json:"cpr"`
	Epc                float64 `json:"epc"`
	PartnerLink        string  `json:"partner_link"`
	Campaign           string  `json:"campaign"`
}

type GetCampaignConversionReportResponseTotals struct {
	Count              int     `json:"count"`
	ClickCount         int     `json:"click_count"`
	RegistrationCount  int     `json:"registration_count"`
	DepositCount       int     `json:"deposit_count"`
	DepositUsd         int     `json:"deposit_usd"`
	TradeStartingCount int     `json:"trade_starting_count"`
	VolumeMlnUsd       float64 `json:"volume_mln_usd"`
	RewardUsd          float64 `json:"reward_usd"`
	VolumeLots         float64 `json:"volume_lots"`
	Conversion         float64 `json:"conversion"`
	ImpressionCount    int     `json:"impression_count"`
	Spend              float64 `json:"spend"`
}

type GetCampaignConversionReportResponse struct {
	Data   []GetCampaignConversionReportResponseDataItem `json:"data"`
	Totals GetCampaignConversionReportResponseTotals     `json:"totals"`
}

type GetIbPerformanceReportParams struct {
	Limit           *int     `json:"limit,omitempty"`
	Offset          *int     `json:"offset,omitempty"`
	GroupBy         []string `json:"group_by"`
	LinkClickedFrom *string  `json:"link_clicked_from,omitempty"`
	LinkClickedTo   *string  `json:"link_clicked_to,omitempty"`
	Country         []string `json:"country,omitempty"`
	PartnerCode     []string `json:"partner_code,omitempty"`
	CampaignTitle   []string `json:"campaign_title,omitempty"`
	Ordering        *string  `json:"ordering,omitempty"`
}

type GetIbPerformanceReportResponseDataItem struct {
	GroupFields             []map[string]any `json:"group_fields"`
	ClickCount              int              `json:"click_count"`
	RegistrationCount       int              `json:"registration_count"`
	KycPassed               int              `json:"kyc_passed"`
	FirstDepositCount       int              `json:"first_deposit_count"`
	TradeStartingTrialCount int              `json:"trade_starting_trial_count"`
	TradeStartingRealCount  int              `json:"trade_starting_real_count"`
	VolumeMlnUsd            float64          `json:"volume_mln_usd"`
	VolumeLots              float64          `json:"volume_lots"`
	RewardUsd               float64          `json:"reward_usd"`
}

type GetIbPerformanceReportResponseTotals struct {
	Count                   int     `json:"count"`
	ClickCount              int     `json:"click_count"`
	RegistrationCount       int     `json:"registration_count"`
	KycPassed               int     `json:"kyc_passed"`
	FirstDepositCount       int     `json:"first_deposit_count"`
	DepositUsd              int     `json:"deposit_usd"`
	TradeStartingRealCount  int     `json:"trade_starting_real_count"`
	TradeStartingTrialCount int     `json:"trade_starting_trial_count"`
	VolumeMlnUsd            float64 `json:"volume_mln_usd"`
	VolumeLots              float64 `json:"volume_lots"`
	RewardUsd               float64 `json:"reward_usd"`
}

type GetIbPerformanceReportResponse struct {
	Data   []GetIbPerformanceReportResponseDataItem `json:"data"`
	Totals GetIbPerformanceReportResponseTotals     `json:"totals"`
}

type ListOrderReportsParams struct {
	Limit         *int     `json:"limit,omitempty"`
	Offset        *int     `json:"offset,omitempty"`
	ClientAccount []string `json:"client_account,omitempty"`
	DateFrom      string   `json:"date_from"`
	DateTo        string   `json:"date_to"`
	OrderID       *int     `json:"order_id,omitempty"`
	Ordering      *string  `json:"ordering,omitempty"`
}

type ListOrderReportsResponseDataItem struct {
	Symbol            string     `json:"symbol"`
	FormulaCode       string     `json:"formula_code"`
	VolumeLots        float64    `json:"volume_lots"`
	VolumeMlnUsd      float64    `json:"volume_mln_usd"`
	RewardUsd         float64    `json:"reward_usd"`
	Reward            float64    `json:"reward"`
	Currency          string     `json:"currency"`
	OpenSpread        *float64   `json:"open_spread,omitempty"`
	CloseSpread       *float64   `json:"close_spread,omitempty"`
	OpenDate          *time.Time `json:"open_date,omitempty"`
	CloseDate         time.Time  `json:"close_date"`
	ClientAccountType string     `json:"client_account_type"`
	AvgSpread         *float64   `json:"avg_spread,omitempty"`
	Date              string     `json:"date"`
	PartnerAccount    string     `json:"partner_account"`
	ClientAccount     string     `json:"client_account"`
	OrderID           string     `json:"order_id"`
}

type ListOrderReportsResponseTotals struct {
	ClientAccountType []string `json:"client_account_type"`
	Count             int      `json:"count"`
	RewardUsd         float64  `json:"reward_usd"`
	VolumeLots        float64  `json:"volume_lots"`
	VolumeMlnUsd      float64  `json:"volume_mln_usd"`
	Currency          []string `json:"currency"`
}

type ListOrderReportsResponse struct {
	Data   []ListOrderReportsResponseDataItem `json:"data"`
	Totals ListOrderReportsResponseTotals     `json:"totals"`
}

type ListPendingOrderReportsParams struct {
	Limit         *int     `json:"limit,omitempty"`
	Offset        *int     `json:"offset,omitempty"`
	ClientAccount []string `json:"client_account,omitempty"`
	Ordering      *string  `json:"ordering,omitempty"`
}

type ListPendingOrderReportsResponseDataItem struct {
	ClientAccount     string  `json:"client_account"`
	ClientAccountType string  `json:"client_account_type"`
	CountOrders       int     `json:"count_orders"`
	VolumeLots        float64 `json:"volume_lots"`
	VolumeMlnUsd      float64 `json:"volume_mln_usd"`
	Currency          string  `json:"currency"`
}

type ListPendingOrderReportsResponseTotals struct {
	Count        int     `json:"count"`
	CountOrders  int     `json:"count_orders"`
	VolumeLots   float64 `json:"volume_lots"`
	VolumeMlnUsd float64 `json:"volume_mln_usd"`
}

type ListPendingOrderReportsResponse struct {
	Data   []ListPendingOrderReportsResponseDataItem `json:"data"`
	Totals ListPendingOrderReportsResponseTotals     `json:"totals"`
}

type ListProgressRewardReportsResponseDataItemCommissionPercentageValue struct {
	OldTier float64 `json:"old_tier"`
	NewTier float64 `json:"new_tier"`
}

type ListProgressRewardReportsResponseDataItem struct {
	CompensationID          int                                                                           `json:"compensation_id"`
	PaymentDate             time.Time                                                                     `json:"payment_date"`
	CompensationPeriodStart time.Time                                                                     `json:"compensation_period_start"`
	CompensationPeriodEnd   time.Time                                                                     `json:"compensation_period_end"`
	OldTierGroupID          int                                                                           `json:"old_tier_group_id"`
	NewTierGroupID          int                                                                           `json:"new_tier_group_id"`
	CompensationAmount      float64                                                                       `json:"compensation_amount"`
	CommissionPercentage    map[string]ListProgressRewardReportsResponseDataItemCommissionPercentageValue `json:"commission_percentage"`
}

type ListProgressRewardReportsResponseTotals struct {
	Count         int  `json:"count"`
	AbTestEnabled bool `json:"ab_test_enabled"`
}

type ListProgressRewardReportsResponse struct {
	Data   []ListProgressRewardReportsResponseDataItem `json:"data"`
	Totals ListProgressRewardReportsResponseTotals     `json:"totals"`
}

type GetProgressRewardDetailsParams struct {
	Limit    *int    `json:"limit,omitempty"`
	Offset   *int    `json:"offset,omitempty"`
	Ordering *string `json:"ordering,omitempty"`
}

type GetProgressRewardDetailsResponseDataItem struct {
	ID                      int       `json:"id"`
	ClientAccount           string    `json:"client_account"`
	RewardDate              time.Time `json:"reward_date"`
	AccountType             string    `json:"account_type"`
	OrderID                 int       `json:"order_id"`
	ProgressRewardAmountUsd float64   `json:"progress_reward_amount_usd"`
	InitialRewardUsd        float64   `json:"initial_reward_usd"`
	InitialRewardSize       float64   `json:"initial_reward_size"`
	OldRewardSize           float64   `json:"old_reward_size"`
	NewRewardSize           float64   `json:"new_reward_size"`
}

type GetProgressRewardDetailsResponseTotals struct {
	Count                     int       `json:"count"`
	ProgressRewardAmountUsd   float64   `json:"progress_reward_amount_usd"`
	ProgressRewardPeriodStart time.Time `json:"progress_reward_period_start"`
	ProgressRewardPeriodEnd   time.Time `json:"progress_reward_period_end"`
}

type GetProgressRewardDetailsResponse struct {
	Data   []GetProgressRewardDetailsResponseDataItem `json:"data"`
	Totals GetProgressRewardDetailsResponseTotals     `json:"totals"`
}

type Money struct {
	Amount   DecimalString `json:"amount"`
	Currency string        `json:"currency"`
}

type PartnerAccount struct {
	Account         string    `json:"account"`
	AccountType     string    `json:"account_type"`
	AccountPlatform *string   `json:"account_platform,omitempty"`
	Equity          Money     `json:"equity"`
	Archived        bool      `json:"archived"`
	IsHidden        bool      `json:"is_hidden"`
	Created         time.Time `json:"created"`
}

type PartnerSummary struct {
	UID                  string            `json:"uid"`
	EntityID             *string           `json:"entity_id,omitempty"`
	Entity               *string           `json:"entity,omitempty"`
	Name                 string            `json:"name"`
	Country              string            `json:"country"`
	SummaryReward        *Money            `json:"summary_reward,omitempty"`
	CpaRewardPending     *Money            `json:"cpa_reward_pending,omitempty"`
	CpaRewardRejected    *Money            `json:"cpa_reward_rejected,omitempty"`
	ClientsCount         int               `json:"clients_count"`
	SummaryEquity        *Money            `json:"summary_equity,omitempty"`
	Accounts             []PartnerAccount  `json:"accounts"`
	RegDate              time.Time         `json:"reg_date"`
	Permissions          map[string]string `json:"permissions"`
	HasSharedReport      bool              `json:"has_shared_report"`
	FakeEmail            *string           `json:"fake_email,omitempty"`
	IsBlocked            bool              `json:"is_blocked"`
	RewardSchemas        []string          `json:"reward_schemas"`
	DefaultLink          string            `json:"default_link"`
	KycGracePeriodStatus *string           `json:"kyc_grace_period_status,omitempty"`
}

type BadRequestErrorResponse struct {
	Code         int             `json:"code"`
	ErrorMessage string          `json:"error_message"`
	RetryAfter   *time.Time      `json:"retry_after,omitempty"`
	Description  *string         `json:"description,omitempty"`
	Message      string          `json:"message"`
	Details      json.RawMessage `json:"details,omitempty"`
}

type AuthorizationFailedErrorResponse struct {
	Code         int             `json:"code"`
	ErrorMessage string          `json:"error_message"`
	RetryAfter   *time.Time      `json:"retry_after,omitempty"`
	Description  *string         `json:"description,omitempty"`
	Message      string          `json:"message"`
	Details      json.RawMessage `json:"details,omitempty"`
}

type ForbiddenErrorResponse struct {
	Code         int             `json:"code"`
	ErrorMessage string          `json:"error_message"`
	RetryAfter   *time.Time      `json:"retry_after,omitempty"`
	Description  *string         `json:"description,omitempty"`
	Message      string          `json:"message"`
	Details      json.RawMessage `json:"details,omitempty"`
}

type NotFoundErrorResponse struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Details json.RawMessage `json:"details,omitempty"`
}

type TooManyRequestsErrorResponse struct {
	Code         int             `json:"code"`
	ErrorMessage string          `json:"error_message"`
	RetryAfter   *time.Time      `json:"retry_after,omitempty"`
	Description  *string         `json:"description,omitempty"`
	Message      string          `json:"message"`
	Details      json.RawMessage `json:"details,omitempty"`
}

type GatewayTimeoutErrorResponse struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Details json.RawMessage `json:"details,omitempty"`
}

type InternalServerErrorResponse struct {
	Code         int             `json:"code"`
	ErrorMessage string          `json:"error_message"`
	RetryAfter   *time.Time      `json:"retry_after,omitempty"`
	Description  *string         `json:"description,omitempty"`
	Message      string          `json:"message"`
	Details      json.RawMessage `json:"details,omitempty"`
}

type BadGatewayErrorResponse struct {
	Code         int        `json:"code"`
	ErrorMessage string     `json:"error_message"`
	RetryAfter   *time.Time `json:"retry_after,omitempty"`
	Description  *string    `json:"description,omitempty"`
}

type ServiceUnavailableErrorResponse struct {
	Code         int        `json:"code"`
	ErrorMessage string     `json:"error_message"`
	RetryAfter   *time.Time `json:"retry_after,omitempty"`
	Description  *string    `json:"description,omitempty"`
}

type CampaignUpdateBadRequestErrorResponse struct {
	Code         int             `json:"code"`
	ErrorMessage string          `json:"error_message"`
	RetryAfter   *time.Time      `json:"retry_after,omitempty"`
	Description  *string         `json:"description,omitempty"`
	Message      string          `json:"message"`
	Details      json.RawMessage `json:"details,omitempty"`
}

type CampaignCreateBadRequestErrorResponse struct {
	Code         int             `json:"code"`
	ErrorMessage string          `json:"error_message"`
	RetryAfter   *time.Time      `json:"retry_after,omitempty"`
	Description  *string         `json:"description,omitempty"`
	Message      string          `json:"message"`
	Details      json.RawMessage `json:"details,omitempty"`
}

type PublicApiErrorCode string

const (
	PublicApiErrorCodeValidationError       PublicApiErrorCode = "ValidationError"
	PublicApiErrorCodeNotUnique             PublicApiErrorCode = "NotUnique"
	PublicApiErrorCodeManyItems             PublicApiErrorCode = "ManyItems"
	PublicApiErrorCodeAuthenticationFailed  PublicApiErrorCode = "AuthenticationFailed"
	PublicApiErrorCodePermissionDenied      PublicApiErrorCode = "PermissionDenied"
	PublicApiErrorCodeNotFound              PublicApiErrorCode = "NotFound"
	PublicApiErrorCodeThrottled             PublicApiErrorCode = "Throttled"
	PublicApiErrorCodeError                 PublicApiErrorCode = "Error"
	PublicApiErrorCodeServiceTransportError PublicApiErrorCode = "ServiceTransportError"
)

type PartnershipErrorResponse struct {
	Code    PublicApiErrorCode `json:"code"`
	Message string             `json:"message"`
	Details json.RawMessage    `json:"details,omitempty"`
}

type RequestProcessingErrorResponse struct {
	Code         int        `json:"code"`
	ErrorMessage string     `json:"error_message"`
	RetryAfter   *time.Time `json:"retry_after,omitempty"`
	Description  *string    `json:"description,omitempty"`
}

type ErrorDetail struct {
	Field   *string `json:"field,omitempty"`
	Code    *string `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}
