package customerio

import "context"

// ListIPAddresses lists the IP addresses Customer.io sends from, by sending a
// GET to /v1/info/ip_addresses. Allowlist them if a firewall, or your Custom
// SMTP provider's IP access settings, deny access to unknown addresses. They
// apply to all message types and webhooks, except push notifications.
//
// Each item is an IP address as a plain string, such as "35.188.196.183".
// The call takes no parameters and needs no particular key: the list is the
// same for every workspace in a region, and the EU list differs from the US
// one, so use the client's region (WithRegion) for the workspaces you send
// from. The API answers 429, a *CustomerIOError, when it is called too often.
func (c *APIClient) ListIPAddresses(ctx context.Context) ([]string, error) {
	var resp struct {
		IPAddresses []string `json:"ip_addresses"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/info/ip_addresses", &resp); err != nil {
		return nil, err
	}
	return resp.IPAddresses, nil
}
