package customerio

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// AccountRegion is the answer of CustomerIO.GetAccountRegion: where the
// client's credentials belong.
type AccountRegion struct {
	// URL is the Track API URL to use with the credentials:
	// https://track.customer.io or https://track-eu.customer.io.
	URL string `json:"url"`
	// Region is the region of the account, RegionUS or RegionEU. It applies
	// to every Customer.io API, so it can be passed to WithRegion.
	Region Region `json:"region"`
	// EnvironmentID is the ID of the workspace the credentials are for.
	EnvironmentID int `json:"environment_id"`
}

// GetAccountRegion looks up the region and Track API URL for the client's
// credentials, and the workspace they are for, by sending a GET to
// /api/v1/accounts/region. Use it to pick the region for the other calls. A
// public (pk_) key is refused with a 403 *CustomerIOError.
func (c *CustomerIO) GetAccountRegion(ctx context.Context) (*AccountRegion, error) {
	body, _, err := c.send(ctx, "GET", c.URL+"/api/v1/accounts/region", nil)
	if err != nil {
		return nil, err
	}
	var region AccountRegion
	if err := json.Unmarshal(body, &region); err != nil {
		return nil, err
	}
	return &region, nil
}

// SubmitForm submits a form response by sending a POST to
// /api/v1/forms/{form_id}/submit. formID is your identifier for the form: an
// ID Customer.io does not recognize creates a new form connection, and later
// submissions with the same ID count as the same form.
//
// data maps form field names to the values the person submitted. It must
// hold exactly one identifier, "id" or "email" depending on the workspace's
// identifiers (or a field mapped to one); a person who doesn't exist yet is
// created. Other fields map to attributes of the same name by default.
// Customer.io ignores the reserved keys form_id, form_name, form_type,
// form_url and form_url_param.
//
// A public (pk_) key is refused with a 403 *CustomerIOError. It returns a
// ParamError, without sending anything, when formID or data is empty.
func (c *CustomerIO) SubmitForm(ctx context.Context, formID string, data map[string]string) error {
	if formID == "" {
		return ParamError{Param: "formID"}
	}
	if len(data) == 0 {
		return ParamError{Param: "data"}
	}
	_, _, err := c.send(ctx, "POST", c.URL+formatPath("/api/v1/forms/%s/submit", formID), map[string]any{"data": data})
	return err
}

// send makes a Track API call with the client's credentials and returns the
// body and status of a 2xx answer. Any other status is a *CustomerIOError.
func (c *CustomerIO) send(ctx context.Context, method, url string, body any) ([]byte, int, error) {
	respBody, statusCode, err := doHTTP(ctx, c.Client, method, url, c.UserAgent, body, func(req *http.Request) {
		if c.bearer {
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
			return
		}
		req.Header.Set("Authorization", fmt.Sprintf("Basic %v", c.auth()))
	})
	if err != nil {
		return nil, 0, err
	}
	if statusCode < 200 || statusCode > 299 {
		return nil, statusCode, &CustomerIOError{
			status: statusCode,
			url:    url,
			body:   respBody,
		}
	}
	return respBody, statusCode, nil
}
