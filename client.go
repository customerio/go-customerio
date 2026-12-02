package customerio

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Client is one client for the Track and App APIs, authenticated with a single
// key sent as a Bearer token. Create one with NewClient.
type Client struct {
	track  *CustomerIO
	api    *APIClient
	region Region
	public bool
}

// KeyCapabilityError is returned when the key's type rules out a call, before
// any request is made. A public pk_ key can use the Track API but not the App
// API, so Client.API returns a *KeyCapabilityError for it.
//
// Check for it with errors.As:
//
//	var capErr *customerio.KeyCapabilityError
//	if errors.As(err, &capErr) {
//		// use a secret (sk_) key for capErr.Capability
//	}
type KeyCapabilityError struct {
	// Capability is what the key can't do. Client.API reports "transactional",
	// the name the Node, Python and Ruby clients use for the App API.
	Capability string
}

// Error describes what the key can't do and which key to use instead.
func (e *KeyCapabilityError) Error() string {
	return fmt.Sprintf("customerio: this key can't use the App API (%s): public keys (pk_) are for tracking only; use a secret key (sk_)", e.Capability)
}

// NewClient prepares one client for the Track and App APIs from a single key,
// sent as a Bearer token, see: https://customer.io/docs/api/
//
// For pk_us_, sk_us_, pk_eu_ and sk_eu_ keys the region comes from the key, and
// WithRegion, if given, must match it. A key without a prefix (a legacy App API
// key) uses RegionUS unless WithRegion says otherwise.
//
// WithHTTPClient and WithUserAgent apply to both APIs. WithURL also applies to
// both, and must start with https:// since the key goes out with every request.
//
// NewClient returns an error if the key is empty, WithRegion contradicts the
// key's region, or WithURL is not an https:// URL.
func NewClient(key string, opts ...Option) (*Client, error) {
	// Keys read from secret files often end in a newline, which would hide the prefix.
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, errors.New("customerio: key is required")
	}

	public, keyRegion, prefixed := parseKey(key)
	region := RegionUS
	if prefixed {
		region = keyRegion
	}

	for _, opt := range opts {
		o, ok := opt.(option)
		if !ok {
			continue
		}
		if o.url != "" {
			if err := requireHTTPS(o.url); err != nil {
				return nil, err
			}
		}
		if o.region != "" {
			// A prefixed key belongs to one region, so the other one can only fail.
			if prefixed && o.region != keyRegion {
				return nil, fmt.Errorf("customerio: region %s does not match the %s region of this key", o.region, keyRegion)
			}
			region = o.region
		}
	}

	track := NewTrackClient("", key, append([]Option{WithRegion(region)}, opts...)...)
	track.bearer = true

	return &Client{
		track:  track,
		api:    NewAPIClient(key, append([]Option{WithRegion(region)}, opts...)...),
		region: region,
		public: public,
	}, nil
}

// Track returns the Track API client (Identify, Track, AddDevice, Suppress, ...),
// authenticated with the key as a Bearer token instead of a site ID and API key.
// Every call returns the same client.
func (c *Client) Track() *CustomerIO {
	return c.track
}

// API returns the App API client (SendEmail, TriggerBroadcast, CreateImport, ...),
// authenticated with the key. A public pk_ key can't use the App API, so API
// returns a *KeyCapabilityError for it without making a request.
func (c *Client) API() (*APIClient, error) {
	if c.public {
		return nil, &KeyCapabilityError{Capability: "transactional"}
	}
	return c.api, nil
}

// Region returns the region the client talks to: the key's region for a
// prefixed key, otherwise the WithRegion given, otherwise RegionUS. A WithURL
// override changes where requests go but not the reported region.
func (c *Client) Region() Region {
	return c.region
}

// parseKey reads the type and region from a key in the shared format,
// {pk|sk}_{us|eu}_{random}. The server checks the rest of the key; the client
// only reads the prefix to pick a host and spot public keys. prefixed is false
// for a legacy key.
func parseKey(key string) (public bool, region Region, prefixed bool) {
	kind, rest, ok := strings.Cut(key, "_")
	if !ok || (kind != "pk" && kind != "sk") {
		return false, "", false
	}
	name, _, ok := strings.Cut(rest, "_")
	if !ok {
		return false, "", false
	}
	switch Region(name) {
	case RegionUS, RegionEU:
		return kind == "pk", Region(name), true
	}
	return false, "", false
}

// requireHTTPS rejects a URL override that would send the key in clear text.
func requireHTTPS(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("customerio: WithURL is not a valid URL")
	}
	if u.Scheme != "https" {
		return errors.New("customerio: WithURL must start with https://")
	}
	return nil
}
