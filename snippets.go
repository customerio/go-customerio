package customerio

import (
	"context"
	"strings"
)

// Snippet is a piece of reusable content, like a common footer for your
// emails, that messages in the workspace can include by name.
type Snippet struct {
	// Name is the snippet's name, unique in the workspace.
	Name string `json:"name"`
	// Value is the content of the snippet, in plain text or Liquid.
	Value string `json:"value"`
	// UpdatedAt is when the snippet was last updated, as a unix timestamp in
	// seconds.
	UpdatedAt int64 `json:"updated_at"`
}

// SnippetRequest is the snippet to send with CreateSnippet or UpdateSnippet.
type SnippetRequest struct {
	// Name is the required name of the snippet, unique in the workspace. The
	// API trims leading and trailing whitespace from it.
	Name string `json:"name"`
	// Value is the required content of the snippet, in plain text or Liquid.
	// The API trims leading and trailing whitespace from it.
	Value string `json:"value"`
}

// validate returns a ParamError for a nil request or a blank Name or Value,
// which the API refuses.
func (r *SnippetRequest) validate() error {
	if r == nil {
		return ParamError{Param: "req"}
	}
	if strings.TrimSpace(r.Name) == "" {
		return ParamError{Param: "Name"}
	}
	if strings.TrimSpace(r.Value) == "" {
		return ParamError{Param: "Value"}
	}
	return nil
}

// snippetEnvelope is the wire shape of a single snippet in a response.
type snippetEnvelope struct {
	Snippet Snippet `json:"snippet"`
}

// ListSnippets lists the snippets in the workspace by sending a GET to
// /v1/snippets. With no snippets the list is empty.
func (c *APIClient) ListSnippets(ctx context.Context) ([]Snippet, error) {
	var resp struct {
		Snippets []Snippet `json:"snippets"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/snippets", &resp); err != nil {
		return nil, err
	}
	return resp.Snippets, nil
}

// CreateSnippet creates a snippet by sending a POST to /v1/snippets, and
// returns the new snippet. If a snippet with that name already exists, or the
// Liquid in the value doesn't validate, the API answers with a 422, returned
// as a *CustomerIOError. Use UpdateSnippet to create or replace a snippet by
// name.
func (c *APIClient) CreateSnippet(ctx context.Context, req *SnippetRequest) (*Snippet, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}

	var resp snippetEnvelope
	if err := c.sendBroadcastRequest(ctx, "POST", "/v1/snippets", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Snippet, nil
}

// UpdateSnippet creates or updates a snippet by name by sending a PUT to
// /v1/snippets, and returns the snippet. Snippet names are unique: if no
// snippet has req.Name, a new snippet is created; otherwise the existing
// snippet gets req.Value.
func (c *APIClient) UpdateSnippet(ctx context.Context, req *SnippetRequest) (*Snippet, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}

	var resp snippetEnvelope
	if err := c.sendBroadcastRequest(ctx, "PUT", "/v1/snippets", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Snippet, nil
}

// DeleteSnippet deletes a snippet by its name by sending a DELETE to
// /v1/snippets/{name}. The API answers with no body. Only a snippet that is
// not in use can be deleted: for one in use the API answers with a 400, and
// for a name that doesn't exist with a 404, both returned as a
// *CustomerIOError.
func (c *APIClient) DeleteSnippet(ctx context.Context, name string) error {
	if strings.TrimSpace(name) == "" {
		return ParamError{Param: "name"}
	}

	return c.sendBroadcastRequest(ctx, "DELETE", formatPath("/v1/snippets/%s", name), nil, nil)
}
