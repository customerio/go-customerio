package customerio

import (
	"context"
	"net/url"
	"strconv"
)

// ObjectIDType is the kind of identifier an object ID is, for
// GetObjectAttributes and GetObjectRelationships.
type ObjectIDType string

// The kinds of identifier an object ID can be.
const (
	// ObjectIDTypeObjectID is the ID you or your systems gave the object.
	// The API uses it when no ObjectIDType is set.
	ObjectIDTypeObjectID ObjectIDType = "object_id"
	// ObjectIDTypeCioObjectID is the identifier Customer.io assigns to every
	// object.
	ObjectIDTypeCioObjectID ObjectIDType = "cio_object_id"
)

// ObjectType is a kind of object in the workspace, such as companies or
// accounts. It is returned by ListObjectTypes.
type ObjectType struct {
	// ID identifies the object type; it is the objectTypeID the object calls
	// take. The API sends it as a string; ID holds it as a number.
	ID int `json:"id,string"`
	// Name is the name of the object type, such as "Companies".
	Name string `json:"name"`
	// SingularName is the singular name of the object type, such as
	// "Company".
	SingularName string `json:"singular_name"`
	// Slug is the slug of the object type's page in the Customer.io UI.
	Slug string `json:"slug"`
	// SingularSlug is the singular slug of the object type's page in the
	// Customer.io UI.
	SingularSlug string `json:"singular_slug"`
	// Enabled is true when the object type is enabled.
	Enabled bool `json:"enabled"`
	// Icon is the name of the icon or emoji that represents the object type
	// in the Customer.io UI.
	Icon string `json:"icon,omitempty"`
}

// ObjectSearchPage is one page of objects matching a FindObjects filter.
type ObjectSearchPage struct {
	// Identifiers holds the object_id and cio_object_id of each object on
	// this page.
	Identifiers []ObjectIdentifiers `json:"identifiers"`
	// IDs holds the object_id of each object on this page, in the same order
	// as Identifiers.
	IDs []string `json:"ids"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// FindObjectsOptions pages FindObjects. The zero value returns the first page
// with the API's defaults.
type FindObjectsOptions struct {
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most objects to return on a page. The API defaults to 50
	// and allows at most 1000.
	Limit int
}

func (o FindObjectsOptions) values() url.Values {
	q := url.Values{}
	setPage(q, o.Start, o.Limit)
	return q
}

// Object is an object's attributes, returned by GetObjectAttributes.
type Object struct {
	// ObjectTypeID identifies the object's type. The API sends it as a
	// string; ObjectTypeID holds it as a number.
	ObjectTypeID int `json:"object_type_id,string"`
	// Identifiers holds the object's object_id and cio_object_id.
	Identifiers ObjectIdentifiers `json:"identifiers"`
	// Attributes holds the object's attributes. The API returns every
	// attribute value as a string.
	Attributes map[string]string `json:"attributes"`
	// Timestamps maps each attribute name to when it was set, as a unix
	// timestamp in seconds.
	Timestamps map[string]int64 `json:"timestamps"`
}

// ObjectRelationship is a person related to an object.
type ObjectRelationship struct {
	// ObjectTypeID is the object_type_id the API sends with the entry, as a
	// number. The related entries are people, and for them the API sends 0,
	// not the object's type.
	ObjectTypeID int `json:"object_type_id,string"`
	// ObjectTypeDisabled is true when the object's type is disabled in the
	// workspace.
	ObjectTypeDisabled bool `json:"object_type_disabled,omitempty"`
	// Identifiers holds the person's id, email and cio_id. ID and Email are
	// nil when the person doesn't have them.
	Identifiers CustomerIdentifiers `json:"identifiers"`
}

// ObjectRelationshipPage is one page of the people related to an object.
type ObjectRelationshipPage struct {
	// Relationships holds the relationships on this page.
	Relationships []ObjectRelationship `json:"cio_relationships"`
	// Next is the Start value for the next page; empty on the last page.
	Next string `json:"next"`
}

// ObjectRelationshipsOptions sets the identifier kind and pages
// GetObjectRelationships. The zero value returns the first page with the
// API's defaults.
type ObjectRelationshipsOptions struct {
	// IDType is the kind of identifier objectID is. The API defaults to
	// ObjectIDTypeObjectID.
	IDType ObjectIDType
	// Start is the Next value of the previous page.
	Start string
	// Limit is the most relationships to return on a page. The API defaults
	// to 50 and allows at most 1000.
	Limit int
}

func (o ObjectRelationshipsOptions) values() url.Values {
	q := url.Values{}
	// setIDType only sets the id_type query parameter, so it serves objects too.
	setIDType(q, IdentifierType(o.IDType))
	setPage(q, o.Start, o.Limit)
	return q
}

// ListObjectTypes lists the workspace's object types by sending a GET to
// /v1/object_types. Use it to find the ID of the object type you want to
// read.
func (c *APIClient) ListObjectTypes(ctx context.Context) ([]ObjectType, error) {
	var resp struct {
		Types []ObjectType `json:"types"`
	}
	if err := c.doBroadcastRequest(ctx, "/v1/object_types", &resp); err != nil {
		return nil, err
	}
	return resp.Types, nil
}

// FindObjects finds the objects of one type matching a filter, one page at a
// time, by sending a POST to /v1/objects. It only reads: no object is
// created or changed. The filter is the JSON object filter, such as
// {"and": [{"object_attribute": {"field": "name", "operator": "exists",
// "type_id": "1"}}]}; each object_attribute condition needs a type_id that
// matches objectTypeID. An object type that doesn't exist returns an empty
// page. An object can appear on more than one page. Pass the returned Next as
// opts.Start to read the next page.
func (c *APIClient) FindObjects(ctx context.Context, objectTypeID int, filter map[string]any, opts FindObjectsOptions) (*ObjectSearchPage, error) {
	if objectTypeID <= 0 {
		return nil, ParamError{Param: "objectTypeID"}
	}
	if len(filter) == 0 {
		return nil, ParamError{Param: "filter"}
	}

	// The API reads object_type_id as a string and refuses a JSON number.
	payload := map[string]any{
		"object_type_id": strconv.Itoa(objectTypeID),
		"filter":         filter,
	}
	var resp ObjectSearchPage
	if err := c.sendBroadcastRequest(ctx, "POST", withQuery("/v1/objects", opts.values()), payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetObjectAttributes reads an object's attributes by sending a GET to
// /v1/objects/{object_type_id}/{object_id}/attributes. idType is the kind of
// identifier objectID is; leave it empty for the API's default,
// ObjectIDTypeObjectID.
func (c *APIClient) GetObjectAttributes(ctx context.Context, objectTypeID int, objectID string, idType ObjectIDType) (*Object, error) {
	if objectTypeID <= 0 {
		return nil, ParamError{Param: "objectTypeID"}
	}
	if objectID == "" {
		return nil, ParamError{Param: "objectID"}
	}

	q := url.Values{}
	setIDType(q, IdentifierType(idType))
	var resp struct {
		Object Object `json:"object"`
	}
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/objects/%d/%s/attributes", objectTypeID, objectID), q), &resp); err != nil {
		return nil, err
	}
	return &resp.Object, nil
}

// GetObjectRelationships lists the people related to an object, one page at a
// time, by sending a GET to /v1/objects/{object_type_id}/{object_id}/relationships.
// An entry can appear on more than one page. Pass the returned Next as
// opts.Start to read the next page.
func (c *APIClient) GetObjectRelationships(ctx context.Context, objectTypeID int, objectID string, opts ObjectRelationshipsOptions) (*ObjectRelationshipPage, error) {
	if objectTypeID <= 0 {
		return nil, ParamError{Param: "objectTypeID"}
	}
	if objectID == "" {
		return nil, ParamError{Param: "objectID"}
	}

	var resp ObjectRelationshipPage
	if err := c.doBroadcastRequest(ctx, withQuery(formatPath("/v1/objects/%d/%s/relationships", objectTypeID, objectID), opts.values()), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
