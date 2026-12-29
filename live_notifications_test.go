package customerio_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

const testLiveNotificationID = "01JF8ZQ7X3V5N9K2M4P6R8T0WY"

// expectLiveNotificationPost checks the method, path, auth header and exact
// JSON body of a live notification write.
func expectLiveNotificationPost(t *testing.T, req *http.Request, body []byte, path, want string) {
	t.Helper()
	if req.Method != "POST" {
		t.Errorf("expected POST, got %s", req.Method)
	}
	if req.URL.EscapedPath() != path {
		t.Errorf("expected %s, got %s", path, req.URL.EscapedPath())
	}
	if req.URL.RawQuery != "" {
		t.Errorf("expected no query, got %q", req.URL.RawQuery)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer myKey" {
		t.Errorf("expected Authorization %q, got %q", "Bearer myKey", got)
	}
	expectJSONBody(t, req, body, want)
}

func TestLiveNotificationsRejectInvalidParams(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()
	person := customerio.LiveNotificationIdentifiers{ID: "5"}

	inst, err := api.StartLiveNotification(ctx, nil)
	checkParamError(t, err, "req")
	if inst != nil {
		t.Errorf("expected nil instance, got %#v", inst)
	}
	_, err = api.StartLiveNotification(ctx, &customerio.StartLiveNotificationRequest{NotificationType: "com.example.delivery"})
	checkParamError(t, err, "Identifiers")
	_, err = api.StartLiveNotification(ctx, &customerio.StartLiveNotificationRequest{Identifiers: person})
	checkParamError(t, err, "NotificationType")

	_, err = api.UpdateLiveNotification(ctx, nil)
	checkParamError(t, err, "req")
	_, err = api.UpdateLiveNotification(ctx, &customerio.UpdateLiveNotificationRequest{ContentState: map[string]any{"status": "late"}})
	checkParamError(t, err, "InstanceID")

	_, err = api.EndLiveNotification(ctx, nil)
	checkParamError(t, err, "req")
	_, err = api.EndLiveNotification(ctx, &customerio.EndLiveNotificationRequest{})
	checkParamError(t, err, "InstanceID")

	status, err := api.GetLiveNotification(ctx, "")
	checkParamError(t, err, "instanceID")
	if status != nil {
		t.Errorf("expected nil status, got %#v", status)
	}
}

// TestStartLiveNotificationRequiresAttributesAndContentState checks that a
// start with empty Attributes or ContentState fails with a ParamError before
// anything is sent: the API refuses it with a 422 ("attributes is required
// to start a live notification", and the same for content_state).
func TestStartLiveNotificationRequiresAttributesAndContentState(t *testing.T) {
	api, srv := importServerNeverCalled(t)
	defer srv.Close()
	ctx := context.Background()
	person := customerio.LiveNotificationIdentifiers{ID: "5"}
	state := map[string]any{"status": "Packed"}
	attrs := map[string]any{"order": "1001"}

	for _, empty := range []map[string]any{nil, {}} {
		inst, err := api.StartLiveNotification(ctx, &customerio.StartLiveNotificationRequest{
			Identifiers: person, NotificationType: "com.example.delivery", Attributes: empty, ContentState: state,
		})
		checkParamError(t, err, "attributes")
		if inst != nil {
			t.Errorf("expected nil instance, got %#v", inst)
		}
		_, err = api.StartLiveNotification(ctx, &customerio.StartLiveNotificationRequest{
			Identifiers: person, NotificationType: "com.example.delivery", Attributes: attrs, ContentState: empty,
		})
		checkParamError(t, err, "content_state")
	}
}

func TestStartLiveNotification(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"identifiers":{"id":"5"},"notification_type":"io.customer.livenotifications.segments",` +
			`"attributes":{"header":"Order 1001"},"content_state":{"status":"Packed"},"device_id":"device-token",` +
			`"platform":"ios","app_identifier":"com.example.app","push_payload":{"alert":{"title":"Order 1001",` +
			`"body":"Your order is packed","sound":"default"}},"deep_link":"example://orders/1001","expiration":1765200000}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/start", want)
	})
	defer srv.Close()

	inst, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
		Identifiers:      customerio.LiveNotificationIdentifiers{ID: "5"},
		NotificationType: "io.customer.livenotifications.segments",
		Attributes:       map[string]any{"header": "Order 1001"},
		ContentState:     map[string]any{"status": "Packed"},
		DeviceID:         "device-token",
		Platform:         "ios",
		AppIdentifier:    "com.example.app",
		PushPayload: &customerio.LiveNotificationPushPayload{
			Alert: &customerio.LiveNotificationAlert{Title: "Order 1001", Body: "Your order is packed", Sound: "default"},
		},
		DeepLink:   "example://orders/1001",
		Expiration: 1765200000,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.LiveNotificationInstance{InstanceID: testLiveNotificationID}
	if !reflect.DeepEqual(inst, want) {
		t.Errorf("want %#v got %#v", want, inst)
	}
}

func TestStartLiveNotificationSendsOneIdentifier(t *testing.T) {
	cases := []struct {
		name        string
		identifiers customerio.LiveNotificationIdentifiers
		want        string
	}{
		{"email", customerio.LiveNotificationIdentifiers{Email: "person@example.com"}, `{"email":"person@example.com"}`},
		{"phone", customerio.LiveNotificationIdentifiers{Phone: "+12065550101"}, `{"phone":"+12065550101"}`},
		{"internal", customerio.LiveNotificationIdentifiers{Internal: "a3000001"}, `{"internal":"a3000001"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
				want := `{"identifiers":` + c.want + `,"notification_type":"com.example.delivery","attributes":{"order":"1001"},"content_state":{"status":"Packed"}}`
				expectLiveNotificationPost(t, req, body, "/v1/live_notifications/start", want)
			})
			defer srv.Close()

			_, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
				Identifiers:      c.identifiers,
				NotificationType: "com.example.delivery",
				Attributes:       map[string]any{"order": "1001"},
				ContentState:     map[string]any{"status": "Packed"},
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestStartLiveNotificationSendsCioID checks that a start with only CioID set
// passes the identifiers check and sends the value as given under cio_id,
// with no internal key.
func TestStartLiveNotificationSendsCioID(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"identifiers":{"cio_id":"03000001"},"notification_type":"com.example.delivery",` +
			`"attributes":{"order":"1001"},"content_state":{"status":"Packed"}}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/start", want)
	})
	defer srv.Close()

	inst, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
		Identifiers:      customerio.LiveNotificationIdentifiers{CioID: "03000001"},
		NotificationType: "com.example.delivery",
		Attributes:       map[string]any{"order": "1001"},
		ContentState:     map[string]any{"status": "Packed"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.LiveNotificationInstance{InstanceID: testLiveNotificationID}
	if !reflect.DeepEqual(inst, want) {
		t.Errorf("want %#v got %#v", want, inst)
	}
}

// TestStartLiveNotificationCioIDRefused checks that the API's 400 for a
// CioID it can't read, like one with the "cio_" prefix, comes back as a
// *CustomerIOError.
func TestStartLiveNotificationCioIDRefused(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"errors":[{"detail":"invalid cio_id identifier \"cio_03000001\"","status":"400"}]}`, nil)
	defer srv.Close()

	inst, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
		Identifiers:      customerio.LiveNotificationIdentifiers{CioID: "cio_03000001"},
		NotificationType: "com.example.delivery",
		Attributes:       map[string]any{"order": "1001"},
		ContentState:     map[string]any{"status": "Packed"},
	})
	checkStatusError(t, err, http.StatusBadRequest)
	if inst != nil {
		t.Errorf("expected nil instance, got %#v", inst)
	}
}

// TestStartLiveNotificationSendsInstanceID checks that a start with its own
// InstanceID sends it as instance_id and returns the ID the API answers with.
func TestStartLiveNotificationSendsInstanceID(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"instance_id":"` + testLiveNotificationID + `","identifiers":{"id":"5"},"notification_type":"com.example.delivery",` +
			`"attributes":{"order":"1001"},"content_state":{"status":"Packed"}}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/start", want)
	})
	defer srv.Close()

	inst, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
		InstanceID:       testLiveNotificationID,
		Identifiers:      customerio.LiveNotificationIdentifiers{ID: "5"},
		NotificationType: "com.example.delivery",
		Attributes:       map[string]any{"order": "1001"},
		ContentState:     map[string]any{"status": "Packed"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.LiveNotificationInstance{InstanceID: testLiveNotificationID}
	if !reflect.DeepEqual(inst, want) {
		t.Errorf("want %#v got %#v", want, inst)
	}
}

// TestStartLiveNotificationOmitsEmptyInstanceID checks that a start without
// an InstanceID sends no instance_id key at all, so the body is the same as
// before the field existed and the API generates the ID.
func TestStartLiveNotificationOmitsEmptyInstanceID(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"identifiers":{"id":"5"},"notification_type":"com.example.delivery",` +
			`"attributes":{"order":"1001"},"content_state":{"status":"Packed"}}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/start", want)
	})
	defer srv.Close()

	inst, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
		Identifiers:      customerio.LiveNotificationIdentifiers{ID: "5"},
		NotificationType: "com.example.delivery",
		Attributes:       map[string]any{"order": "1001"},
		ContentState:     map[string]any{"status": "Packed"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if inst.InstanceID != testLiveNotificationID {
		t.Errorf("expected the generated instance ID, got %q", inst.InstanceID)
	}
}

// TestStartLiveNotificationInstanceIDConflict checks that the API's 409 for an
// InstanceID already used for another person or notification type comes
// back as a *CustomerIOError.
func TestStartLiveNotificationInstanceIDConflict(t *testing.T) {
	api, srv := importServer(t, http.StatusConflict, `{"errors":[{"detail":"instance_id is already used","status":"409"}]}`, nil)
	defer srv.Close()

	inst, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
		InstanceID:       testLiveNotificationID,
		Identifiers:      customerio.LiveNotificationIdentifiers{ID: "6"},
		NotificationType: "com.example.delivery",
		Attributes:       map[string]any{"order": "1001"},
		ContentState:     map[string]any{"status": "Packed"},
	})
	checkStatusError(t, err, http.StatusConflict)
	if inst != nil {
		t.Errorf("expected nil instance, got %#v", inst)
	}
}

// TestStartLiveNotificationSendsStaleDate checks that a start with a
// StaleDate sends it as stale_date, in seconds, after expiration.
func TestStartLiveNotificationSendsStaleDate(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"identifiers":{"id":"5"},"notification_type":"com.example.delivery",` +
			`"attributes":{"order":"1001"},"content_state":{"status":"Packed"},"expiration":1767232800,"stale_date":1767227400}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/start", want)
	})
	defer srv.Close()

	staleAt := int64(1767227400)
	inst, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
		Identifiers:      customerio.LiveNotificationIdentifiers{ID: "5"},
		NotificationType: "com.example.delivery",
		Attributes:       map[string]any{"order": "1001"},
		ContentState:     map[string]any{"status": "Packed"},
		Expiration:       1767232800,
		StaleDate:        &staleAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.LiveNotificationInstance{InstanceID: testLiveNotificationID}
	if !reflect.DeepEqual(inst, want) {
		t.Errorf("want %#v got %#v", want, inst)
	}
}

// TestStartLiveNotificationStaleDateRefused checks that the API's 400 for a
// StaleDate that isn't in the future comes back as a *CustomerIOError.
func TestStartLiveNotificationStaleDateRefused(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"errors":[{"detail":"stale_date must be in the future","status":"400"}]}`, nil)
	defer srv.Close()

	past := int64(1)
	inst, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
		Identifiers:      customerio.LiveNotificationIdentifiers{ID: "5"},
		NotificationType: "com.example.delivery",
		Attributes:       map[string]any{"order": "1001"},
		ContentState:     map[string]any{"status": "Packed"},
		StaleDate:        &past,
	})
	checkStatusError(t, err, http.StatusBadRequest)
	if inst != nil {
		t.Errorf("expected nil instance, got %#v", inst)
	}
}

func TestStartLiveNotificationError(t *testing.T) {
	api, srv := importServer(t, http.StatusNotFound, `{"meta":{"error":"cannot find customer"}}`, nil)
	defer srv.Close()

	inst, err := api.StartLiveNotification(context.Background(), &customerio.StartLiveNotificationRequest{
		Identifiers:      customerio.LiveNotificationIdentifiers{ID: "nobody"},
		NotificationType: "com.example.delivery",
		Attributes:       map[string]any{"order": "1001"},
		ContentState:     map[string]any{"status": "Packed"},
	})
	checkStatusError(t, err, http.StatusNotFound)
	if inst != nil {
		t.Errorf("expected nil instance, got %#v", inst)
	}
}

func TestUpdateLiveNotification(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"instance_id":"` + testLiveNotificationID + `","content_state":{"status":"Out for delivery"},` +
			`"attributes":{"header":"Order 1001"},"push_payload":{"alert":{"title":"Order 1001","body":"On its way"}},` +
			`"deep_link":"example://orders/1001"}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/update", want)
	})
	defer srv.Close()

	inst, err := api.UpdateLiveNotification(context.Background(), &customerio.UpdateLiveNotificationRequest{
		InstanceID:   testLiveNotificationID,
		ContentState: map[string]any{"status": "Out for delivery"},
		Attributes:   map[string]any{"header": "Order 1001"},
		PushPayload: &customerio.LiveNotificationPushPayload{
			Alert: &customerio.LiveNotificationAlert{Title: "Order 1001", Body: "On its way"},
		},
		DeepLink: "example://orders/1001",
	})
	if err != nil {
		t.Fatal(err)
	}
	if inst == nil || inst.InstanceID != testLiveNotificationID {
		t.Errorf("unexpected instance: %#v", inst)
	}
}

func TestUpdateLiveNotificationSilent(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"instance_id":"` + testLiveNotificationID + `","content_state":{"status":"Late"}}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/update", want)
	})
	defer srv.Close()

	_, err := api.UpdateLiveNotification(context.Background(), &customerio.UpdateLiveNotificationRequest{
		InstanceID:   testLiveNotificationID,
		ContentState: map[string]any{"status": "Late"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdateLiveNotificationError(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"meta":{"error":"instance_id must be a valid ULID"}}`, nil)
	defer srv.Close()

	inst, err := api.UpdateLiveNotification(context.Background(), &customerio.UpdateLiveNotificationRequest{
		InstanceID:   "not-a-ulid",
		ContentState: map[string]any{"status": "Late"},
	})
	checkStatusError(t, err, http.StatusBadRequest)
	if inst != nil {
		t.Errorf("expected nil instance, got %#v", inst)
	}
}

// TestUpdateLiveNotificationSendsStaleDate checks that an update with a
// StaleDate sends it as stale_date, in seconds.
func TestUpdateLiveNotificationSendsStaleDate(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"instance_id":"` + testLiveNotificationID + `","content_state":{"status":"Out for delivery"},` +
			`"deep_link":"example://orders/1001","stale_date":1767227400}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/update", want)
	})
	defer srv.Close()

	staleAt := int64(1767227400)
	inst, err := api.UpdateLiveNotification(context.Background(), &customerio.UpdateLiveNotificationRequest{
		InstanceID:   testLiveNotificationID,
		ContentState: map[string]any{"status": "Out for delivery"},
		DeepLink:     "example://orders/1001",
		StaleDate:    &staleAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	if inst == nil || inst.InstanceID != testLiveNotificationID {
		t.Errorf("unexpected instance: %#v", inst)
	}
}

// TestUpdateLiveNotificationSendsZeroStaleDate checks that a StaleDate
// pointing at 0, a time already past, is sent rather than dropped as empty.
func TestUpdateLiveNotificationSendsZeroStaleDate(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"instance_id":"` + testLiveNotificationID + `","content_state":{"status":"Late"},"stale_date":0}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/update", want)
	})
	defer srv.Close()

	zero := int64(0)
	if _, err := api.UpdateLiveNotification(context.Background(), &customerio.UpdateLiveNotificationRequest{
		InstanceID:   testLiveNotificationID,
		ContentState: map[string]any{"status": "Late"},
		StaleDate:    &zero,
	}); err != nil {
		t.Fatal(err)
	}
}

// TestUpdateLiveNotificationStaleDateRefused checks that the API's 400 for a
// StaleDate out of range comes back as a *CustomerIOError.
func TestUpdateLiveNotificationStaleDateRefused(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"errors":[{"detail":"stale_date must be a unix timestamp (seconds) no more than 8h0m0s from now","status":"400"}]}`, nil)
	defer srv.Close()

	ms := int64(1767227400000)
	inst, err := api.UpdateLiveNotification(context.Background(), &customerio.UpdateLiveNotificationRequest{
		InstanceID:   testLiveNotificationID,
		ContentState: map[string]any{"status": "Late"},
		StaleDate:    &ms,
	})
	checkStatusError(t, err, http.StatusBadRequest)
	if inst != nil {
		t.Errorf("expected nil instance, got %#v", inst)
	}
}

func TestEndLiveNotification(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"instance_id":"` + testLiveNotificationID + `","content_state":{"status":"Delivered"},` +
			`"push_payload":{"alert":{"title":"Order 1001","body":"Delivered","sound":"chime"}}}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/end", want)
	})
	defer srv.Close()

	inst, err := api.EndLiveNotification(context.Background(), &customerio.EndLiveNotificationRequest{
		InstanceID:   testLiveNotificationID,
		ContentState: map[string]any{"status": "Delivered"},
		PushPayload: &customerio.LiveNotificationPushPayload{
			Alert: &customerio.LiveNotificationAlert{Title: "Order 1001", Body: "Delivered", Sound: "chime"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if inst == nil || inst.InstanceID != testLiveNotificationID {
		t.Errorf("unexpected instance: %#v", inst)
	}
}

func TestEndLiveNotificationBare(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/end", `{"instance_id":"`+testLiveNotificationID+`"}`)
	})
	defer srv.Close()

	if _, err := api.EndLiveNotification(context.Background(), &customerio.EndLiveNotificationRequest{InstanceID: testLiveNotificationID}); err != nil {
		t.Fatal(err)
	}
}

// TestEndLiveNotificationSendsDismissalDate checks that an end with a
// DismissalDate sends it as dismissal_date, in seconds.
func TestEndLiveNotificationSendsDismissalDate(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"instance_id":"` + testLiveNotificationID + `","content_state":{"status":"Delivered"},"dismissal_date":1767225600}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/end", want)
	})
	defer srv.Close()

	dismissAt := int64(1767225600)
	inst, err := api.EndLiveNotification(context.Background(), &customerio.EndLiveNotificationRequest{
		InstanceID:    testLiveNotificationID,
		ContentState:  map[string]any{"status": "Delivered"},
		DismissalDate: &dismissAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &customerio.LiveNotificationInstance{InstanceID: testLiveNotificationID}
	if !reflect.DeepEqual(inst, want) {
		t.Errorf("want %#v got %#v", want, inst)
	}
}

// TestEndLiveNotificationSendsZeroDismissalDate checks that a DismissalDate
// pointing at 0, which removes the activity right away, is sent rather than
// dropped as empty.
func TestEndLiveNotificationSendsZeroDismissalDate(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"instance_id":"` + testLiveNotificationID + `","dismissal_date":0}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/end", want)
	})
	defer srv.Close()

	zero := int64(0)
	if _, err := api.EndLiveNotification(context.Background(), &customerio.EndLiveNotificationRequest{
		InstanceID:    testLiveNotificationID,
		DismissalDate: &zero,
	}); err != nil {
		t.Fatal(err)
	}
}

// TestEndLiveNotificationOmitsNilDismissalDate checks that an end without a
// DismissalDate sends no dismissal_date key at all, so the body is the same
// as before the field existed.
func TestEndLiveNotificationOmitsNilDismissalDate(t *testing.T) {
	api, srv := importServer(t, http.StatusOK, `{"instance_id":"`+testLiveNotificationID+`"}`, func(req *http.Request, body []byte) {
		want := `{"instance_id":"` + testLiveNotificationID + `","content_state":{"status":"Delivered"},` +
			`"attributes":{"header":"Order 1001"},"deep_link":"example://orders/1001"}`
		expectLiveNotificationPost(t, req, body, "/v1/live_notifications/end", want)
	})
	defer srv.Close()

	if _, err := api.EndLiveNotification(context.Background(), &customerio.EndLiveNotificationRequest{
		InstanceID:   testLiveNotificationID,
		ContentState: map[string]any{"status": "Delivered"},
		Attributes:   map[string]any{"header": "Order 1001"},
		DeepLink:     "example://orders/1001",
	}); err != nil {
		t.Fatal(err)
	}
}

// TestEndLiveNotificationDismissalDateRefused checks that the API's 400 for a
// DismissalDate out of range comes back as a *CustomerIOError.
func TestEndLiveNotificationDismissalDateRefused(t *testing.T) {
	api, srv := importServer(t, http.StatusBadRequest, `{"errors":[{"detail":"dismissal_date must be a unix timestamp (seconds) no more than 4h0m0s from now","status":"400"}]}`, nil)
	defer srv.Close()

	ms := int64(1767225600000)
	inst, err := api.EndLiveNotification(context.Background(), &customerio.EndLiveNotificationRequest{
		InstanceID:    testLiveNotificationID,
		DismissalDate: &ms,
	})
	checkStatusError(t, err, http.StatusBadRequest)
	if inst != nil {
		t.Errorf("expected nil instance, got %#v", inst)
	}
}

func TestEndLiveNotificationError(t *testing.T) {
	api, srv := importServer(t, http.StatusForbidden, `{"meta":{"error":"forbidden"}}`, nil)
	defer srv.Close()

	inst, err := api.EndLiveNotification(context.Background(), &customerio.EndLiveNotificationRequest{InstanceID: testLiveNotificationID})
	checkStatusError(t, err, http.StatusForbidden)
	if inst != nil {
		t.Errorf("expected nil instance, got %#v", inst)
	}
}

func TestGetLiveNotification(t *testing.T) {
	response := `{"instance_id":"` + testLiveNotificationID + `","notification_type":"io.customer.livenotifications.segments",` +
		`"platform":"ios","state":"ended","failure_reason":null,"started_at":1765190000,"ended_at":1765193600,` +
		`"expires_at":1765211600,"last_delivery":{"id":"dlv_1","operation":"end","status":"sent","source":"api","created_at":1765193600}}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/live_notifications/"+testLiveNotificationID, nil)
	})
	defer srv.Close()

	status, err := api.GetLiveNotification(context.Background(), testLiveNotificationID)
	if err != nil {
		t.Fatal(err)
	}
	endedAt, expiresAt := int64(1765193600), int64(1765211600)
	want := &customerio.LiveNotificationStatus{
		InstanceID:       testLiveNotificationID,
		NotificationType: "io.customer.livenotifications.segments",
		Platform:         "ios",
		State:            "ended",
		StartedAt:        1765190000,
		EndedAt:          &endedAt,
		ExpiresAt:        &expiresAt,
		LastDelivery: &customerio.LiveNotificationDelivery{
			ID:        "dlv_1",
			Operation: "end",
			Status:    "sent",
			Source:    "api",
			CreatedAt: 1765193600,
		},
	}
	if !reflect.DeepEqual(status, want) {
		t.Errorf("want %#v got %#v", want, status)
	}
}

func TestGetLiveNotificationFailed(t *testing.T) {
	response := `{"instance_id":"` + testLiveNotificationID + `","notification_type":"com.example.delivery","state":"failed",` +
		`"failure_reason":"no device","started_at":1765190000,"ended_at":null,"expires_at":null,"last_delivery":null}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, nil)
	defer srv.Close()

	status, err := api.GetLiveNotification(context.Background(), testLiveNotificationID)
	if err != nil {
		t.Fatal(err)
	}
	if status.State != "failed" || status.FailureReason == nil || *status.FailureReason != "no device" {
		t.Errorf("unexpected failure: %#v", status)
	}
	if status.Platform != "" || status.EndedAt != nil || status.ExpiresAt != nil || status.LastDelivery != nil {
		t.Errorf("expected empty platform and nil timestamps and delivery, got %#v", status)
	}
}

func TestGetLiveNotificationEscapesInstanceID(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusOK, `{}`, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/live_notifications/a%2Fb%3Fc", nil)
	})
	defer srv.Close()

	if _, err := api.GetLiveNotification(context.Background(), "a/b?c"); err != nil {
		t.Fatal(err)
	}
}

func TestGetLiveNotificationError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusNotFound, `{"meta":{"error":"live notification not found"}}`, nil)
	defer srv.Close()

	status, err := api.GetLiveNotification(context.Background(), testLiveNotificationID)
	checkStatusError(t, err, http.StatusNotFound)
	if status != nil {
		t.Errorf("expected nil status, got %#v", status)
	}
}
