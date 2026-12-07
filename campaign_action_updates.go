package customerio

import "context"

// UpdateCampaignAction changes an action of a campaign (automation) by
// sending a PUT to /v1/campaigns/{id}/actions/{action_id}, and returns the
// updated action. Only the fields set in req change; campaign actions take
// the same changes as broadcast actions, so req is an
// UpdateBroadcastActionRequest. Messages the campaign sends after the change
// use the new content. Apart from SMS, content made in Design Studio can't be
// changed this way.
func (c *APIClient) UpdateCampaignAction(ctx context.Context, campaignID, actionID int, req *UpdateBroadcastActionRequest) (*CampaignAction, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp campaignActionEnvelope
	if err := c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/campaigns/%d/actions/%d", campaignID, actionID), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Action, nil
}

// UpdateCampaignActionLanguage changes the language variant of a campaign
// action by sending a PUT to
// /v1/campaigns/{id}/actions/{action_id}/language/{language}, and returns
// the updated variant. The language, such as "fr", is escaped as one path
// segment. Only the fields set in req change. Content made in Design Studio
// can't be changed this way.
func (c *APIClient) UpdateCampaignActionLanguage(ctx context.Context, campaignID, actionID int, language string, req *UpdateBroadcastActionRequest) (*CampaignAction, error) {
	if campaignID <= 0 {
		return nil, ParamError{Param: "campaignID"}
	}
	if actionID <= 0 {
		return nil, ParamError{Param: "actionID"}
	}
	if language == "" {
		return nil, ParamError{Param: "language"}
	}
	if req == nil {
		return nil, ParamError{Param: "req"}
	}

	var resp campaignActionEnvelope
	if err := c.sendBroadcastRequest(ctx, "PUT", formatPath("/v1/campaigns/%d/actions/%d/language/%s", campaignID, actionID, language), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Action, nil
}
