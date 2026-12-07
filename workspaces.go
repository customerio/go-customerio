package customerio

import "context"

// Workspace describes a workspace in your account and its usage. It is
// returned by ListWorkspaces. Customer.io caches the counts, so they may be up
// to two hours old.
type Workspace struct {
	// ID identifies the workspace.
	ID int `json:"id"`
	// Name is the name of the workspace.
	Name string `json:"name"`
	// MessagesSent counts the messages sent through any channel (email, SMS,
	// in-app, push, Slack) in the current billing period.
	MessagesSent int `json:"messages_sent"`
	// BillableMessagesSent counts the emails sent that are considered for
	// billing in the current billing period.
	BillableMessagesSent int `json:"billable_messages_sent"`
	// People is the current count of people profiles in the workspace. It
	// updates roughly every hour.
	People int `json:"people"`
	// ObjectTypes is the current count of object types in the workspace. It
	// updates roughly every hour.
	ObjectTypes int `json:"object_types"`
	// Objects is the current count of object profiles in the workspace. It
	// updates roughly every hour.
	Objects int `json:"objects"`
}

// ListWorkspaces lists the workspaces in your account, by sending a GET to
// /v1/workspaces. The list covers every workspace in the account, not only the
// one the client's key belongs to, and each workspace carries its message
// counts for the current billing period and its current people and object
// counts. The call takes no parameters.
func (c *APIClient) ListWorkspaces(ctx context.Context) ([]Workspace, error) {
	var resp struct {
		Workspaces []Workspace `json:"workspaces"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/workspaces", &resp); err != nil {
		return nil, err
	}
	return resp.Workspaces, nil
}
