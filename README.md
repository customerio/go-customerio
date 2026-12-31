<p align=center>
  <a href="https://customer.io">
    <img src="https://avatars.githubusercontent.com/u/1152079?s=200&v=4" height="60">
  </a>
</p>

![Latest release](https://img.shields.io/github/v/release/customerio/go-customerio)
![Software License](https://img.shields.io/github/license/customerio/go-customerio)
[![CI status](https://github.com/customerio/go-customerio/actions/workflows/main.yml/badge.svg)](https://github.com/customerio/go-customerio/actions/workflows/main.yml)
![Go version](https://img.shields.io/github/go-mod/go-version/customerio/go-customerio)
[![Go Doc](https://img.shields.io/badge/Go_Doc-reference-blue.svg)](https://pkg.go.dev/github.com/customerio/go-customerio/v3)

# Customer.io Journeys Go Client

A Go client library for the [Customer.io Journeys Track API](https://customer.io/docs/api/track). If you send data only to Customer.io, use this library's Track API client, as [About Customer.io's APIs](https://docs.customer.io/integrations/api/customerio-apis/) recommends. If you also send your data to other destinations, use the Pipelines API instead, through this library's [`PipelinesClient`](#sending-data-to-the-pipelines-api) or our [Data Pipelines Go client](https://github.com/customerio/cdp-analytics-go).

## Installation

Add this line to your application's imports:

```go
import (
    // ...
    "github.com/customerio/go-customerio/v3"
)
```

And then execute:

    go get

Or install it yourself:

    $ go get github.com/customerio/go-customerio/v3

## Before we get started: API client vs. JavaScript snippet

It's helpful to know that everything below can also be accomplished
through the [Customer.io JavaScript snippet](https://customer.io/docs/basic-integration.html).

In many cases, using the JavaScript snippet will be easier to integrate with
your app, but there are several reasons why using the API client is useful:

- You're not planning on triggering emails based on how customers interact with
  your website (e.g. users who haven't visited the site in X days)
- You're using the JavaScript snippet, but have a few events you'd like to
  send from your backend system. They will work well together!
- You'd rather not have another JavaScript snippet slowing down your frontend.
  Our snippet is asynchronous (doesn't affect initial page load) and very small, but we understand.

In the end, the decision on whether or not to use the API client or
the JavaScript snippet should be based on what works best for you.
You'll be able to integrate **fully** with [Customer.io](https://customer.io) with either approach.

Create an instance of the Track API or App API client with your [Customer.io credentials](https://fly.customer.io/settings/api_credentials).

## Usage

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/customerio/go-customerio/v3"
)

var (
	// You can find or create new API credentials in your Customer.io
	// account under "Account Settings" => "API Credentials":
	// (https://fly.customer.io/settings/api_credentials)
	siteID      string = "your-site-id"
	trackAPIKey string = "your-track-api-key"
	appAPIKey   string = "your-app-api-key"
)

func main() {
	// Create an instance of the Customer.io Track API client
	track := customerio.NewTrackClient(siteID, trackAPIKey, customerio.WithRegion(customerio.RegionUS))

	// Send an Identify TrackAPI call
	if err := track.Identify("5", map[string]any{
		"email":      "lucy@example.com",
		"created_at": time.Now().Unix(),
		"first_name": "Lucy",
		"plan":       "basic",
	}); err != nil {
		log.Fatal(err)
	}

	// Create an instance of the Customer.io App API Client
	cio := customerio.NewAPIClient(appAPIKey, customerio.WithRegion(customerio.RegionUS))

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	// The request object allows you to specify recipients and message data
	request := customerio.SendEmailRequest{
		Identifiers: map[string]string{
			"id": "customer_1",
		},
		To:      "customer@example.com",
		From:    "business@example.com",
		Subject: "hello, {{ trigger.name }}",
		Body:    "hello from the Customer.io {{ trigger.client }} client",
		MessageData: map[string]any{
			"client": "Go",
			"name":   "gopher",
		},
	}

	// Send the email with a 10 second timeout
	resp, err := cio.SendEmail(ctx, &request)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Resp: %s\n", resp)
}

```

Your account region (`customerio.RegionUS` or `customerio.RegionEU`) is optional. If you do not specify your region, we assume that your account is based in the US (`customerio.RegionUS`).

If your account is based in the EU and you do not provide the correct region, we'll route requests from the US to `customerio.RegionEU` accordingly, however this may cause data to be logged in the US.

By default, clients use a 30 second HTTP timeout. To use a custom timeout, transport, or proxy policy, pass your own `*http.Client` with `customerio.WithHTTPClient`.

### One key

With a secret key (`sk_…`), one client covers both APIs. It sends the key as a Bearer token and picks the US or EU region from the key.

```go
client, err := customerio.NewClient(os.Getenv("CUSTOMERIO_KEY"))
if err != nil {
	log.Fatal(err)
}

// The Track API client: Identify, Track, AddDevice, Suppress, ...
if err := client.Track().Identify("5", map[string]any{"email": "lucy@example.com"}); err != nil {
	log.Fatal(err)
}

// The App API client: SendEmail, TriggerBroadcast, CreateImport, ...
api, err := client.API()
if err != nil {
	log.Fatal(err)
}
resp, err := api.SendEmail(ctx, &request)
```

`NewClient` returns an error if `WithRegion` disagrees with the key's region, or if `WithURL` doesn't start with `https://` (it applies to both APIs). A legacy App API key works too and defaults to `customerio.RegionUS` unless you pass `WithRegion`. A public key (`pk_…`) can track, but `API()` returns a `*customerio.KeyCapabilityError` without making a request.

### Identify logged in customers

Tracking data of logged in customers is a key part of [Customer.io](https://customer.io). In order to send triggered messages, we must know the email address of the customer to send email or the phone number for SMS.

You can also specify any number of customer attributes which help tailor [Customer.io](https://customer.io) to your business.

Attributes you specify are useful in several ways:

- As customer variables in your triggered messages. For instance, if you specify the customer's name, you can personalize the triggered message by using it in the subject or body.

- As a way to filter who should receive a triggered message. For instance, if you pass along the current subscription plan (free / basic / premium) for your customers, you can set up triggers which are only sent to customers who have subscribed to a particular plan (e.g. "premium").

You'll want to identify your customers when they sign up for your product and any time their key information changes. This keeps [Customer.io](https://customer.io) up to date with your customer information.

```go
// Arguments
// customerID (required) - a unique identifier string for this customers
// attributes (required) - a ```map[string]any``` of information about the customer. You can pass any
//                         information that would be useful in your triggers. You
//                         should at least pass in an email, and created_at timestamp.
//                         your values should be parseable as JSON by 'encoding/json'.Marshal

if err := track.Identify("5", map[string]any{
  "email": "bob@example.com",
  "created_at": time.Now().Unix(),
  "first_name": "Bob",
  "plan": "basic",
}); err != nil {
  // handle error
}
```

### Deleting customers

Deleting a customer will remove them, and all their information from
Customer.io. Note: if you're still sending data to Customer.io via
other means (such as the javascript snippet), the customer could be
recreated.

```go
// Arguments
// customerID (required) - a unique identifier for the customer.  This
//                          should be the same id you'd pass into the
//                          `identify` command above.

if err := track.Delete("5"); err != nil {
  // handle error
}
```

### Merge Duplicate Customers

When you merge two people, you pick a primary person and merge a secondary, duplicate person into the primary person. The primary person remains after the merge and the secondary person is deleted. This process is permanent: you cannot recover the secondary person.

Use `Identifier` structs to specify the primary and secondary people to merge. Each identifier specifies a type (`id`, `email`, or `cio_id`) and a value. Merging doesn't take `IdentifierTypePhone`: the API refuses `phone` here, so `MergeCustomers` returns an error without sending.

```go
if err := track.MergeCustomers(
    customerio.Identifier{Type: customerio.IdentifierTypeEmail, Value: "cool.person@company.com"},
    customerio.Identifier{Type: customerio.IdentifierTypeCioID, Value: "C123"},
); err != nil {
    // handle error
}
```

### Tracking a custom event

Now that you're identifying your customers with [Customer.io](https://customer.io), you can now send events like "purchased" or "watchedIntroVideo".

These allow you to more specifically target your users with automated messages, and track conversions when you're sending automated messages to encourage your customers to perform an action.

```go
// Arguments
// customerID (required)  - the id of the customer who you want to associate with the event.
// name (required)        - the name of the event you want to track.
// attributes (optional)  - any related information you'd like to attach to this
//                          event, as a ```map[string]any```.
//                          These attributes can be used in your triggers to control who should
//                          receive the triggered message. You can set any number of data values.

if err := track.Track("5", "purchase", map[string]any{
    "type": "socks",
    "price": "13.99",
}); err != nil {
  // handle error
}
```

Use event options when you need to set top-level event fields like `id`, `timestamp`, or `type`.

```go
if err := track.Track("5", "purchase", map[string]any{
    "type": "socks",
    "price": "13.99",
}, customerio.WithEventTimestamp(time.Now()), customerio.WithEventID("evt_123")); err != nil {
  // handle error
}
```

### Tracking an anonymous event

You can also send anonymous events representing people you haven't identified. An anonymous event requires an `anonymous_id` representing the unknown person and an event `name`. When you identify a person, you can set their `anonymous_id` attribute. If [event merging](https://customer.io/docs/anonymous-events/#turn-on-merging) is turned on in your workspace, and the attribute matches the `anonymous_id` in one or more events that were logged within the last 30 days, we associate those events with the person.

```go
// Arguments
// anonymous_id (required)    - nullable, an identifier representing an unknown person.
// name (required)            - the name of the event you want to track.
// attributes (optional)      - any related information you'd like to attach to this
//                              event, as a ```map[string]any```.
//                              These attributes can be used in your triggers to control who should
//                              receive the triggered message. You can set any number of data values.

if err := track.TrackAnonymous("anonymous_id", "invite", map[string]any{
    "first_name": "Alex",
    "source": "OldApp",
}); err != nil {
  // handle error
}
```
#### Anonymous invite events

If you previously sent [invite events](https://customer.io/docs/anonymous-invite-emails/), you can achieve the same functionality by sending an anonymous event an empty string for the anonymous identifier. To send anonymous invites, your event *must* include a `recipient` attribute.

```go
if err := track.TrackAnonymous("", "invite", map[string]any{
    "first_name": "Alex",
    "recipient": "alex.person@example.com",
}); err != nil {
  // handle error
}
```

### Adding a device to a customer

In order to send push notifications, we need customer device information.

```go
// Arguments
// customerID (required) - a unique identifier string for this customer
// deviceID (required)   - a unique identifier string for this device
// platform (required)   - the platform of the device, currently only accepts 'ios' and 'android'
// data (optional)       - a ```map[string]any``` of information about the device.
//                         You can pass any key/value pairs that would be useful in your triggers.
//                         Your values should be parseable as Json by 'encoding/json'.Marshal

if err := track.AddDevice("5", "messaging token", "android", map[string]any{
"last_used": time.Now().Unix(),
"attribute_name": "attribute_value",
}); err != nil {
  // handle error
}
```

### Deleting devices

Deleting a device will remove it from the customer's device list in Customer.io.

```go
// Arguments
// customerID (required)  - the id of the customer the device you want to delete belongs to
// deviceToken (required) - a unique identifier for the device.
//                          This should be the same id you'd pass into the
//                          `addDevice` command above

if err := track.DeleteDevice("5", "messaging-token"); err != nil {
  // handle error
}
```

### Send Transactional Messages

To use the Customer.io [Transactional API](https://customer.io/docs/transactional-api), create an instance of the API client using an [App API key](https://customer.io/docs/managing-credentials#app-api-keys).

## Email
Create a `customerio.SendEmailRequest` instance, and then use `(c *customerio.APIClient).SendEmail` to send your message. [Learn more about transactional messages and optional `SendEmailRequest` properties](https://customer.io/docs/transactional-api).

You can also send attachments with your message. Use `customerio.SendEmailRequest.Attach` to encode attachments.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS));

// TransactionalMessageId — the ID of the transactional message you want to send.
// To                     — the email address of your recipients.
// Identifiers            — contains the email and/or id of your recipient.
//                          If the person does not exist, Customer.io creates them.
//                          You can leave it out when To is a single address:
//                          the API then uses that address as the email identifier.
// MessageData            — contains properties that you want reference in your message using liquid.
// Attach                 — a helper that encodes attachments to your message.

request := customerio.SendEmailRequest{
  To: "person@example.com",
  TransactionalMessageID: "3",
  MessageData: map[string]any{
    "name": "Person",
    "items": map[string]any{
      "name": "shoes",
      "price": "59.99",
    },
    "products": []any{},
  },
  Identifiers: map[string]string{
    "email": "person@example.com",
  },
}

// (optional) attach a file to your message.
f, err := os.Open("receipt.pdf")
if err != nil {
  // handle error
}
defer f.Close()

request.Attach("receipt.pdf", f)

body, err := client.SendEmail(context.Background(), &request)
if err != nil {
  // handle error
}

fmt.Println(body)
```

## Push
Create a `customerio.SendPushRequest` instance, and then use `(c *customerio.APIClient).SendPush` to send your message. [Learn more about transactional messages and optional `SendPush` properties](https://customer.io/docs/transactional-api).

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS));

request := customerio.SendPushRequest{
  TransactionalMessageID: "3",
  MessageData: map[string]any{
    "name": "Person",
    "items": map[string]any{
      "name": "shoes",
      "price": "59.99",
    },
    "products": []any{},
  },
  Identifiers: map[string]string{
    "id": "example1",
  },
}

// (optional) upsert a particular device for the profile the push is being sent to.
device, err := customerio.NewDevice("device-id", "android", map[string]any{"optional_attr": "value"})
if err != nil {
  // handle error, invalid device params.
}
request.Device = device

body, err := client.SendPush(context.Background(), &request)
if err != nil {
  // handle error
}

fmt.Println(body)
```

## WhatsApp
Create a `customerio.SendWhatsAppRequest` instance, and then use `(c *customerio.APIClient).SendWhatsApp` to send your message. [Learn more about transactional messages and optional `SendWhatsApp` properties](https://customer.io/docs/transactional-api).

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS));

// To — the WhatsApp number (E.164) of your recipient.

request := customerio.SendWhatsAppRequest{
  TransactionalMessageID: "3",
  To: "+15551234567",
  MessageData: map[string]any{
    "name": "Person",
  },
  Identifiers: map[string]string{
    "id": "example1",
  },
}

body, err := client.SendWhatsApp(context.Background(), &request)
if err != nil {
  // handle error
}

fmt.Println(body)
```

## SMS
Create a `customerio.SendSMSRequest` instance, and then use `(c *customerio.APIClient).SendSMS` to send your message. [Learn more about transactional messages and optional `SendSMSRequest` properties](https://customer.io/docs/transactional-api).

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS));

// To is the phone number (E.164) of your recipient.

request := customerio.SendSMSRequest{
  TransactionalMessageID: "3",
  To: "+15551234567",
  MessageData: map[string]any{
    "confirmation_code": "123456",
  },
  Identifiers: map[string]string{
    "id": "example1",
  },
}

body, err := client.SendSMS(context.Background(), &request)
if err != nil {
  // handle error
}

fmt.Println(body)
```

## In-app
Create a `customerio.SendInAppRequest` instance, and then use `(c *customerio.APIClient).SendInApp` to send your message. The message goes to the devices of the person in `Identifiers`. [Learn more about transactional messages and optional `SendInAppRequest` properties](https://customer.io/docs/transactional-api).

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS));

request := customerio.SendInAppRequest{
  TransactionalMessageID: "3",
  MessageData: map[string]any{
    "name": "Person",
  },
  Identifiers: map[string]string{
    "id": "example1",
  },
}

body, err := client.SendInApp(context.Background(), &request)
if err != nil {
  // handle error
}

fmt.Println(body)
```

## Inbox
Create a `customerio.SendInboxMessageRequest` instance, and then use `(c *customerio.APIClient).SendInboxMessage` to send your message. The message goes to the person in `Identifiers`. [Learn more about transactional messages and optional `SendInboxMessageRequest` properties](https://customer.io/docs/transactional-api).

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS));

request := customerio.SendInboxMessageRequest{
  TransactionalMessageID: "3",
  MessageData: map[string]any{
    "order_id": "ORD-5678",
  },
  Identifiers: map[string]string{
    "id": "example1",
  },
}

body, err := client.SendInboxMessage(context.Background(), &request)
if err != nil {
  // handle error
}

fmt.Println(body)
```

## Reading transactional message deliveries and metrics

The `APIClient` reads what a transactional message sent through the App API. List the messages with `ListTransactionalMessages`, then read one's metrics, link clicks and deliveries:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

// Daily counts for the last 7 days, keyed by metric name.
report, err := client.GetTransactionalMessageMetrics(context.Background(), 3, customerio.TransactionalMetricsOptions{
  Period: customerio.MetricsPeriodDays,
  Steps:  7,
})
if err != nil {
  // handle error
}
fmt.Println(report.Series["sent"], report.Series["opened"])

// Clicks per tracked link. Set Unique to count each person once.
links, err := client.GetTransactionalMessageLinkMetrics(context.Background(), 3, customerio.LinkMetricsOptions{})
if err != nil {
  // handle error
}
for _, link := range links {
  fmt.Println(link.Href, link.Series["clicked"])
}

// Delivered messages, 100 at a time.
opts := customerio.TransactionalDeliveriesOptions{Metric: "delivered", Limit: 100}
for {
  page, err := client.GetTransactionalMessageDeliveries(context.Background(), 3, opts)
  if err != nil {
    // handle error
  }
  for _, delivery := range page.Messages {
    fmt.Println(delivery.ID, delivery.Recipient, delivery.Metrics["delivered"])
  }
  if page.Next == "" {
    break
  }
  opts.Start = page.Next
}
```

Without `StartTS` and `EndTS`, `GetTransactionalMessageDeliveries` returns the last 6 months of deliveries.

The `APIClient` also reads a transactional message and its content, one variant per language, and updates that content. The updates change only the fields you set in `UpdateTransactionalContentRequest`, and later sends use the new content. Content made in Design Studio or the drag and drop editor can't be changed this way, except the body, sender and image of a Design Studio SMS.

- `GetTransactionalMessage(ctx context.Context, transactionalID int) (*TransactionalMessage, error)`
- `GetTransactionalMessageContents(ctx context.Context, transactionalID int) ([]TransactionalContent, error)`
- `GetTransactionalMessageContent(ctx context.Context, transactionalID, contentID int) (*TransactionalContent, error)`
- `GetTransactionalMessageLanguage(ctx context.Context, transactionalID int, language string) (*TransactionalContent, error)`
- `UpdateTransactionalMessageContent(ctx context.Context, transactionalID, contentID int, req *UpdateTransactionalContentRequest) (*TransactionalContent, error)`
- `UpdateTransactionalMessageLanguage(ctx context.Context, transactionalID int, language string, req *UpdateTransactionalContentRequest) (*TransactionalContent, error)`

## Triggering API Broadcasts

Use `(c *customerio.APIClient).TriggerBroadcast` to trigger a broadcast campaign. [Learn more about triggering a broadcast here](https://docs.customer.io/journeys/api-triggered-broadcasts/) via the App API.

The `APIClient` also reads your API-triggered broadcasts, their actions and their metrics:

- `ListBroadcasts(ctx context.Context) ([]Broadcast, error)`
- `GetBroadcast(ctx context.Context, broadcastID int) (*Broadcast, error)`
- `GetBroadcastAction(ctx context.Context, broadcastID, actionID int) (*BroadcastAction, error)`
- `GetBroadcastActionLanguage(ctx context.Context, broadcastID, actionID int, language string) (*BroadcastAction, error)`
- `GetBroadcastMetrics(ctx context.Context, broadcastID int, opts MetricsOptions) (*MetricsReport, error)`
- `GetBroadcastMetricsLinks(ctx context.Context, broadcastID int, opts LinkMetricsOptions) ([]LinkMetrics, error)`
- `GetBroadcastActionMetrics(ctx context.Context, broadcastID, actionID int, opts ActionMetricsOptions) (*MetricsReport, error)`
- `GetBroadcastActionMetricsLinks(ctx context.Context, broadcastID, actionID int, opts LinkMetricsOptions) ([]LinkMetrics, error)`

### Segment-based broadcast

Send to everyone who matches a segment:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

resp, err := client.TriggerBroadcast(
  context.Background(),
  broadcastID,
  map[string]any{"name": "gopher"},
  customerio.BroadcastRecipients{
    Segment: map[string]any{"id": 1},
  },
  customerio.BroadcastOptions{},
)
if err != nil {
  // handle error
}
fmt.Println(resp.ID)
```

### Direct recipient broadcast

Send directly to a list of email addresses or customer IDs:

```go
ignore := true
resp, err := client.TriggerBroadcast(
  context.Background(),
  broadcastID,
  map[string]interface{}{"name": "gopher"},
  customerio.BroadcastRecipients{
    Emails: []string{"user@example.com"},
  },
  customerio.BroadcastOptions{
    EmailIgnoreMissing: &ignore,
  },
)
if err != nil {
  // handle error
}
fmt.Println(resp.ID)
```

You can also use `Ids`, `PerUserData`, `DataFileURL`, or `Phones` as the direct recipient field. `BroadcastOptions` carries the per-recipient processing flags (`IDIgnoreMissing`, `EmailIgnoreMissing`, `EmailAddDuplicates`, `PhoneIgnoreMissing`, `PhoneAddDuplicates`); only the flags that apply to the chosen recipient field are sent — others are dropped to match API expectations.

`Phones` matches each number to the `phone` attribute of a person who already exists; include the country code. `PhoneIgnoreMissing` skips numbers that match no one, and `PhoneAddDuplicates` sends to every person who holds a number; both also apply to the `phone` key in `PerUserData` and `DataFileURL` entries.

### Scheduling, pacing and filtering a broadcast

`BroadcastOptions` can also schedule the send (`ScheduledAt`, a unix timestamp in seconds), discard messages that haven't gone out after a while (`ExpiresAfter`, in seconds, up to 30 days), and let people in at a fixed rate (`RateLimit`). These work with any recipients. `BroadcastRecipients.Filter` narrows the audience to the people who also match a filter, such as only the listed people who have a device:

```go
resp, err := client.TriggerBroadcast(
  context.Background(),
  broadcastID,
  map[string]any{"name": "gopher"},
  customerio.BroadcastRecipients{
    Ids: []string{"user-1", "user-2"},
    Filter: map[string]any{
      "device_attribute": map[string]any{"field": "id", "operator": "exists"},
    },
  },
  customerio.BroadcastOptions{
    ScheduledAt:  time.Now().Add(2 * time.Hour).Unix(),
    ExpiresAfter: 3600,
    RateLimit:    &customerio.BroadcastRateLimit{Rate: 1000, Period: "hour"},
  },
)
if err != nil {
  // handle error
}
fmt.Println(resp.ID) // the trigger ID
```

A filter takes `segment`, `attribute` and `device_attribute` conditions, combined with `and`, `or` and `not`. It needs an audience to narrow: `Segment` or a non-empty direct recipient field. For a scheduled send, the audience given by a direct recipient field is fixed when you make the request, while a `Segment` is evaluated when the send fires.

### Following and cancelling a trigger

`TriggerBroadcast` returns the trigger ID. `GetBroadcastTriggerStatus` reads the trigger, `GetBroadcastTriggerErrors` pages through the errors it hit resolving its audience or data file, and `CancelBroadcastTrigger` cancels a scheduled trigger before it fires:

```go
trigger, err := client.GetBroadcastTriggerStatus(context.Background(), broadcastID, resp.ID)
if err != nil {
  // handle error
}
fmt.Println(trigger.ScheduledAt, trigger.ProcessedAt, trigger.AudienceCount)

opts := customerio.BroadcastTriggerErrorsOptions{Limit: 100}
for {
  page, err := client.GetBroadcastTriggerErrors(context.Background(), broadcastID, resp.ID, opts)
  if err != nil {
    // handle error
  }
  for _, msg := range page.Errors {
    fmt.Println(msg)
  }
  // Stop on 0: a Start of 0 returns the first page again.
  if page.Next == 0 || len(page.Errors) == 0 {
    break
  }
  opts.Start = page.Next
}

cancelled, err := client.CancelBroadcastTrigger(context.Background(), broadcastID, resp.ID)
if err != nil {
  // handle error
}
fmt.Println(cancelled.CancelledAt)
```

A trigger with a `RateLimit` can also be cancelled while it sends: no more people enter the broadcast, and those already in continue through the workflow. Cancelling a trigger doesn't cancel the broadcast. When the trigger is resolving its audience, sending without a `RateLimit`, or already sent, the API answers 409, returned as a `*customerio.CustomerIOError`. `GetBroadcastTriggers` lists a broadcast's triggers.

### Updating a broadcast action

Use `(c *customerio.APIClient).UpdateBroadcastAction` to change a broadcast's message or webhook, and `UpdateBroadcastActionLanguage` to change one of its translations. Both change only the fields you set in `UpdateBroadcastActionRequest`; fields left nil are not sent. Find the action IDs with `GetBroadcastActions`.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

subject := "Our spring sale starts today"
action, err := client.UpdateBroadcastAction(context.Background(), 2, 96, &customerio.UpdateBroadcastActionRequest{
  Subject: &subject,
})
if err != nil {
  // handle error
}
fmt.Println(action.Subject)

// The French translation of the same message.
subjectFR := "Nos soldes de printemps commencent aujourd'hui"
_, err = client.UpdateBroadcastActionLanguage(context.Background(), 2, 96, "fr", &customerio.UpdateBroadcastActionRequest{
  Subject: &subjectFR,
})
if err != nil {
  // handle error
}
```

Later sends of the broadcast use the new content. Content made in Design Studio can't be changed this way, except an SMS through `UpdateBroadcastAction`.

### Adding people to a manual segment

Add customers to a manual segment by segment ID. Pass `customerio.WithSegmentIDType` to interpret the supplied ids as `email`, `phone` (`customerio.IdentifierTypePhone`, E.164 numbers like `+14155552671`) or `cio_id` instead of the default `id`. [Learn more about adding customers to a segment](https://docs.customer.io/integrations/api/track/#tag/track-segments/add_to_segment).

```go
// Arguments
// segmentID (required) - the integer ID of the manual segment.
// ids (required)       - a []string of customer identifiers.
// opts (optional)      - SegmentOption values, e.g. WithSegmentIDType to choose
//                        between "id" (default), "email", "phone", or "cio_id".

if err := track.AddPeopleToSegment(context.Background(), 7, []string{"5", "6", "7"}); err != nil {
  // handle error
}
```

To interpret the supplied ids as email addresses or `cio_id`s, pass `WithSegmentIDType`:

```go
if err := track.AddPeopleToSegment(context.Background(), 7,
  []string{"alice@example.com", "bob@example.com"},
  customerio.WithSegmentIDType(customerio.IdentifierTypeEmail),
); err != nil {
  // handle error
}
```

### Removing people from a manual segment

Remove customers from a manual segment by segment ID. Pass `customerio.WithSegmentIDType` to interpret the supplied ids as `email`, `phone` (`customerio.IdentifierTypePhone`, E.164 numbers like `+14155552671`) or `cio_id` instead of the default `id`. [Learn more about removing customers from a segment](https://docs.customer.io/integrations/api/track/#tag/track-segments/remove_from_segment).

```go
// Arguments
// segmentID (required) - the integer ID of the manual segment.
// ids (required)       - a []string of customer identifiers to remove.
// opts (optional)      - SegmentOption values, e.g. WithSegmentIDType to choose
//                        between "id" (default), "email", "phone", or "cio_id".

if err := track.RemovePeopleFromSegment(context.Background(), 7, []string{"5", "6"}); err != nil {
  // handle error
}
```

To interpret the supplied ids as email addresses or `cio_id`s, pass `WithSegmentIDType`:

```go
if err := track.RemovePeopleFromSegment(context.Background(), 7,
  []string{"alice@example.com", "bob@example.com"},
  customerio.WithSegmentIDType(customerio.IdentifierTypeEmail),
); err != nil {
  // handle error
}
```

### Finding your account region

`GetAccountRegion` returns the region (`RegionUS` or `RegionEU`) and Track API URL for the client's credentials, and the ID of the workspace they are for:

```go
region, err := track.GetAccountRegion(context.Background())
if err != nil {
  // handle error
}
fmt.Println(region.Region, region.URL, region.EnvironmentID)
```

### Submitting a form

`SubmitForm` sends a form response. Form values are strings, and `data` holds exactly one identifier, `id` or `email`, depending on your workspace; a person who doesn't exist yet is created. A form ID Customer.io doesn't know creates a new form connection on the *Connections* tab of the *Integrations* page:

```go
err := track.SubmitForm(context.Background(), "newsletter-signup", map[string]string{
  "email":      "jane@example.com",
  "first_name": "Jane",
})
if err != nil {
  // handle error
}
```

### Sending several changes in one request

`Batch` sends Track API v2 operations for any mix of people, objects and deliveries in one request, and `Entity` sends one. Each `BatchOperation` names its `Type` and `Action`; fields an operation doesn't use stay empty:

```go
result, err := track.Batch(context.Background(), []customerio.BatchOperation{
  {Type: "person", Action: "identify", Identifiers: map[string]string{"id": "42"},
    Attributes: map[string]any{"plan": "premium"}},
  {Type: "person", Action: "event", Identifiers: map[string]string{"id": "42"},
    Name: "purchase", Attributes: map[string]any{"total": 9.5}},
  {Type: "object", Action: "identify",
    Identifiers:   map[string]string{"object_type_id": "1", "object_id": "acme"},
    Attributes:    map[string]any{"name": "Acme Corp"},
    Relationships: []customerio.BatchRelationship{{Identifiers: map[string]string{"id": "42"}}}},
})
if err != nil {
  // handle error: nothing in the batch was accepted
}
for _, failure := range result.Failures {
  // the other operations were accepted; this one was refused
  fmt.Println(failure.BatchIndex, failure.Field, failure.Message)
}

err = track.Entity(context.Background(), &customerio.BatchOperation{
  Type: "person", Action: "add_device", Identifiers: map[string]string{"id": "42"},
  Device: &customerio.BatchDevice{Token: "<device token>", Platform: "ios"},
})
```

A batch must be smaller than 500 KB, and each operation 32 KB or smaller.

### Reporting delivery metrics

`ReportMetric` reports an open, a click, a bounce or another metric for a delivery you send through a channel that isn't native to Customer.io. `DeliveryID` is the message's `CIO-Delivery-ID`, and the metrics a delivery takes depend on its channel; empty fields are left out, and a zero `Timestamp` means now:

```go
err := track.ReportMetric(context.Background(), &customerio.ReportMetricRequest{
  DeliveryID: deliveryID,
  Metric:     "clicked",
  Href:       "https://example.com/offer",
})
if err != nil {
  // handle error: an unknown metric is refused with a 400 *customerio.CustomerIOError
}
```

### Unsubscribing a person from your own unsubscribe page

`Unsubscribe` sets the `unsubscribed` attribute of the person a delivery went to and attributes the change to that delivery; pass `false` to resubscribe them. It doesn't change custom subscription attributes: update those with `Identify`:

```go
err := track.Unsubscribe(context.Background(), deliveryID, true)
if err != nil {
  // handle error
}
```

## Importing data from a CSV

Use `(c *customerio.APIClient).CreateImport` to start a CSV import via the App API, and `GetImport` to read its result. The file must be at a public URL. `Type` is one of `ImportTypePeople`, `ImportTypeEvent`, `ImportTypeObject`, `ImportTypeRelationship`, `ImportTypeDevice` or `ImportTypeGeoset`.

This example adds push tokens to people who already exist:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

imp, err := client.CreateImport(context.Background(), &customerio.CreateImportRequest{
  Name:        "Device tokens",
  DataFileURL: "https://example.com/devices.csv",
  Type:        customerio.ImportTypeDevice,
  Identifier:  "id", // or "email"
})
if err != nil {
  // handle error
}

// The import runs in the background. Read it again to follow its state.
imp, err = client.GetImport(context.Background(), imp.ID)
if err != nil {
  // handle error
}
fmt.Println(imp.State, imp.ErrorDownloadURL)
```

A device file needs these columns:

- `id` or `email`, matching `Identifier`.
- `token`, the device token.
- `platform`, either `ios` or `android`.
- `last_used` (optional), a unix timestamp in seconds.

Any other column is saved as a device attribute.

A device import only adds devices to people who already exist. Rows for unknown people are skipped, and so are tokens repeated for another person. `ErrorDownloadURL` can be set even when the import succeeds.

`ErrorDownloadURL` is an App API route that returns a link to the file of skipped rows. Send it a `GET` with your App API key as a Bearer token:

```sh
curl -H "Authorization: Bearer <extapikey>" "<ErrorDownloadURL>"
```

The answer is JSON like `{"url": "https://..."}`. That `url` is a short-lived link to a CSV of the skipped rows with the reason for each.

`ErrorExportID` and `WarningExportID` hold the IDs of the same files as exports, for `GetExport` or `DownloadExport`. They're nil when there's nothing to report.

A geoset import adds geofences to a geofence set that already exists in your workspace. The file can be CSV, GeoJSON or GeoJSONL. Set `GeosetID`, and leave `Identifier`, `PeopleToProcess` and `DataToProcess` empty:

```go
imp, err := client.CreateImport(context.Background(), &customerio.CreateImportRequest{
  Name:        "Store fences",
  DataFileURL: "https://example.com/fences.geojson",
  Type:        customerio.ImportTypeGeoset,
  GeosetID:    "12",
  GeosetMode:  "merge", // or "replace"; merge is the default
})
```

`merge` adds new geofences and updates existing ones. `replace` replaces the set's geofences with the ones in the file. The API accepts a `GeosetID` that matches no set, and the import fails afterward, so read it back with `GetImport` to confirm it succeeded.

## Looking up customers

The `APIClient` reads people through the App API. Find someone by email with `GetCustomersByEmail`, or by a segment and attribute filter with `SearchCustomers`, then read their profile:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

people, err := client.GetCustomersByEmail(context.Background(), "jane@example.com")
if err != nil {
  // handle error
}

for _, person := range people {
  customer, err := client.GetCustomerAttributes(context.Background(), person.CioID, customerio.CustomerLookupOptions{
    IDType: customerio.IdentifierTypeCioID,
  })
  if err != nil {
    // handle error
  }
  fmt.Println(customer.Attributes["plan"], customer.Unsubscribed)
}

// Everyone in segment 4 on the pro plan, 100 at a time.
page, err := client.SearchCustomers(context.Background(), map[string]any{
  "and": []any{
    map[string]any{"segment": map[string]any{"id": 4}},
    map[string]any{"attribute": map[string]any{"field": "plan", "operator": "eq", "value": "pro"}},
  },
}, customerio.SearchCustomersOptions{Limit: 100})
if err != nil {
  // handle error
}
fmt.Println(len(page.Identifiers), page.Next) // pass page.Next as Start for the next page
```

The other per-person calls take the person's ID the same way: `GetCustomerActivities`, `GetCustomerMessages`, `GetCustomerRelationships`, `GetCustomerSegments`, `GetCustomerSubscriptionPreferences` and `GetCustomerOptouts`. `GetCustomersAttributes` reads up to 100 people in one request. Set `IDType` in a call's options to pass an email or `cio_id` instead of the default `id`; `GetCustomerOptouts` takes an `id` or a `cio_id`. Calls that page return a `Next` value to pass as `Start`.

`UpdateCustomerOptouts` opts a person out of, or back in to, specific senders. `Channel` defaults to SMS; senders you don't list stay as they are:

```go
err := client.UpdateCustomerOptouts(context.Background(), "42", []customerio.CustomerOptoutUpdate{
  {From: "+15551234567", Optout: true},                       // SMS
  {From: "+15559876543", Optout: false, Channel: "whatsapp"}, // opt back in
})
if err != nil {
  // handle error
}
```

The change is applied in the background, so `GetCustomerOptouts` may not show it right away.

### Listing opted-out people

`ListOptouts` lists everyone in the workspace who has opted out of a sender, on SMS or WhatsApp. Each entry is one person with the senders they've opted out of:

```go
// People opted out of one sender number, 500 at a time.
opts := customerio.ListOptoutsOptions{From: "+15551234567", Limit: 500}
for {
  page, err := client.ListOptouts(context.Background(), opts)
  if err != nil {
    // handle error
  }
  for _, person := range page.Optouts {
    for _, optout := range person.Optouts {
      fmt.Println(person.CioID, optout.Channel, optout.From)
    }
  }
  if page.Next == "" {
    break
  }
  opts.Start = page.Next
}
```

Every option is optional. Without `From` the list covers every sender. Pages hold 100 people by default and up to 1000 with `Limit`.

### Listing activities

`ListActivities` lists the activities across the workspace, like its activity log, newest first. It returns the same page as `GetCustomerActivities`:

```go
// "purchase" events, 100 at a time.
opts := customerio.ListActivitiesOptions{Type: "event", Name: "purchase", Limit: 100}
for {
  page, err := client.ListActivities(context.Background(), opts)
  if err != nil {
    // handle error
  }
  for _, activity := range page.Activities {
    fmt.Println(activity.Type, activity.Timestamp)
  }
  if page.Next == "" {
    break
  }
  opts.Start = page.Next
}

// One person's activities, looked up by email.
page, err := client.ListActivities(context.Background(), customerio.ListActivitiesOptions{
  CustomerID: "jane@example.com",
  IDType:     customerio.IdentifierTypeEmail,
})
```

Every option is optional. `Name` (an event or attribute name) works only together with `Type`, and `Deleted: true` adds the activities of people who were deleted. Pages hold 10 activities by default and up to 100 with `Limit`. Activity from the past 30 days is always there; older activity may not be.

### Listing messages

`ListMessages` lists the deliveries (individual messages) across the workspace, newest first, with their metrics. It returns the same page as `GetCustomerMessages` and `GetBroadcastMessages`. `GetMessage` reads one delivery by its `ID`, and `GetArchivedMessage` reads the archived copy of what was sent:

```go
// Delivered messages of campaign 23, 100 at a time.
opts := customerio.ListMessagesOptions{CampaignID: 23, Metric: "delivered", Limit: 100}
page, err := client.ListMessages(context.Background(), opts)
if err != nil {
  // handle error
}
for _, message := range page.Messages {
  fmt.Println(message.ID, message.Created)
}
opts.Start = page.Next // read the next page with the same options

message, err := client.GetMessage(context.Background(), page.Messages[0].ID, customerio.GetMessageOptions{
  GetTrackedResponses: true,
})
if err != nil {
  // handle error
}
fmt.Println(message.Metrics, message.TrackedResponses)

archived, err := client.GetArchivedMessage(context.Background(), message.ID)
if err != nil {
  // handle error
}
fmt.Println(archived.Recipient, archived.Subject)
```

Every option is optional. Set at most one of `CampaignID`, `NewsletterID` and `ActionID`, `Drafts: true` lists drafts instead of sent messages, and `GetTrackedResponses: true` adds in-app survey responses. Pages hold 50 deliveries by default and up to 1000 with `Limit`. Without `StartTS` and `EndTS` the list covers the last 6 months. `GetArchivedMessage` is limited to 100 requests a day.

### Managing snippets

Snippets are pieces of reusable content, like a common footer for your emails. `ListSnippets` lists them, `CreateSnippet` creates one, `UpdateSnippet` creates or updates the snippet with that name, and `DeleteSnippet` deletes one by name:

```go
snippets, err := client.ListSnippets(context.Background())
if err != nil {
  // handle error
}
for _, snippet := range snippets {
  fmt.Println(snippet.Name, snippet.UpdatedAt)
}

snippet, err := client.CreateSnippet(context.Background(), &customerio.SnippetRequest{
  Name:  "footer",
  Value: "<p>Thanks for reading, {{ customer.first_name }}</p>",
})
if err != nil {
  // handle error
}

_, err = client.UpdateSnippet(context.Background(), &customerio.SnippetRequest{
  Name:  snippet.Name,
  Value: "<p>Thanks for reading</p>",
})
if err != nil {
  // handle error
}

if err := client.DeleteSnippet(context.Background(), snippet.Name); err != nil {
  // handle error
}
```

A snippet's `Name` is unique in the workspace, and its `Value` is plain text or Liquid; both are required, and the API trims leading and trailing whitespace from them. `CreateSnippet` fails with a 422 when a snippet with that name already exists. Only a snippet that is not in use can be deleted: the API answers 400 for one that is.

### Managing reporting webhooks

Reporting webhooks post message and subscription events, like `email_delivered` or `customer_unsubscribed`, to a URL of yours as they happen. `ListReportingWebhooks` lists them, `CreateReportingWebhook` creates one, `GetReportingWebhook` reads one by ID, `UpdateReportingWebhook` changes one, and `DeleteReportingWebhook` deletes one:

```go
webhook, err := client.CreateReportingWebhook(context.Background(), &customerio.CreateReportingWebhookRequest{
  Name:     "Deliveries",
  Endpoint: "https://example.com/webhook",
  Events:   []string{"email_delivered", "email_bounced"},
})
if err != nil {
  // handle error
}

// Only the fields that are set change.
disabled := true
webhook, err = client.UpdateReportingWebhook(context.Background(), webhook.ID, &customerio.UpdateReportingWebhookRequest{
  Disabled: &disabled,
})
if err != nil {
  // handle error
}

webhooks, err := client.ListReportingWebhooks(context.Background())
if err != nil {
  // handle error
}
for _, w := range webhooks {
  fmt.Println(w.ID, w.Name, w.Disabled)
}

if err := client.DeleteReportingWebhook(context.Background(), webhook.ID); err != nil {
  // handle error
}
```

`Endpoint` is required when you create a webhook. Unless `Disabled` is true, a new webhook starts posting events as soon as it is created, and an enabled webhook needs at least one event. `FullResolution` posts every open and click instead of only unique ones, and `WithContent` adds the message content to `sent` events. In an `UpdateReportingWebhookRequest` every field is a pointer: only the fields you set are sent, so a field left `nil` keeps its value, and `Events` replaces the whole list.

## Reading campaigns

The `APIClient` reads campaigns (automations) through the App API. `ListCampaigns` lists them and `GetCampaign` reads one; `GetCampaignActions` pages through a campaign's messages and webhooks, `GetCampaignAction` reads one, and `GetCampaignActionLanguage` reads one of its translations, such as `"fr"`:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

campaigns, err := client.ListCampaigns(context.Background())
if err != nil {
  // handle error
}
campaign := campaigns[0]

// Actions page like broadcast actions: 10 at a time by default, up to 100.
opts := customerio.BroadcastActionsOptions{Limit: 100}
for {
  page, err := client.GetCampaignActions(context.Background(), campaign.ID, opts)
  if err != nil {
    // handle error
  }
  for _, action := range page.Actions {
    fmt.Println(action.ID, action.Type, action.Name)
  }
  if page.Next == "" {
    break
  }
  opts.Start = page.Next
}

// Daily counts for the first week of January, in New York time.
report, err := client.GetCampaignMetrics(context.Background(), campaign.ID, customerio.CampaignMetricsOptions{
  Version: "2",
  Start:   1735707600,
  End:     1736312400,
  Res:     customerio.MetricsPeriodDays,
  TZ:      "America/New_York",
})
if err != nil {
  // handle error
}
fmt.Println(report.Start, report.Series["sent"], report.Series["opened"])

// How many journeys started each day, and how many of those converted.
journeys, err := client.GetCampaignJourneyMetrics(context.Background(), campaign.ID, 1735707600, 1736312400, customerio.MetricsPeriodDays)
if err != nil {
  // handle error
}
fmt.Println(journeys.Started, journeys.Converted)

// Sent emails, 100 at a time.
messages, err := client.GetCampaignMessages(context.Background(), campaign.ID, customerio.CampaignMessagesOptions{
  Type:  "email",
  Limit: 100,
})
if err != nil {
  // handle error
}
for _, message := range messages.Messages {
  fmt.Println(message.ID, message.Recipient)
}
```

`GetCampaignActionMetrics` reads the same metrics for one action; pass a translated message's `MultiLanguageBranchActionID` to get its totals plus a breakdown per language in `LanguageVariants`. Set `Version: "2"` with `Start`, `End` and `Res` on both metrics calls; without `Version`, the API reports on its older version 1 window, by day in Eastern time. `GetCampaignMetricsLinks` and `GetCampaignActionMetricsLinks` return the clicks per tracked link and take the same `LinkMetricsOptions` as the broadcast and transactional link metrics. `GetCampaignJourneyMetrics` needs all of `start`, `end` and the resolution. `GetCampaignMessages` returns the same page as `ListMessages`; `Drafts: true` lists drafts instead of sent messages.

### Updating a campaign action

Use `(c *customerio.APIClient).UpdateCampaignAction` to change a campaign's message or webhook, and `UpdateCampaignActionLanguage` to change one of its translations. They take the same `UpdateBroadcastActionRequest` as the broadcast action updates and change only the fields you set; fields left nil are not sent. Find the action IDs with `GetCampaignActions`.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

subject := "Welcome aboard"
action, err := client.UpdateCampaignAction(context.Background(), 5, 96, &customerio.UpdateBroadcastActionRequest{
  Subject: &subject,
})
if err != nil {
  // handle error
}
fmt.Println(action.Subject)

// The French translation of the same message.
subjectFR := "Bienvenue"
_, err = client.UpdateCampaignActionLanguage(context.Background(), 5, 96, "fr", &customerio.UpdateBroadcastActionRequest{
  Subject: &subjectFR,
})
if err != nil {
  // handle error
}
```

Messages the campaign sends after the change use the new content. Content made in Design Studio can't be changed this way, except an SMS through `UpdateCampaignAction`.

## Reading one-time sends

The `APIClient` reads one-time sends (called newsletters in the API) through the App API. `ListNewsletters` pages through them and `GetNewsletter` reads one; `GetNewsletterContents` lists a one-time send's content variants (one per language, or per message in an A/B test), `GetNewsletterContent` reads one by its content ID, and `GetNewsletterLanguage` reads the variant in one language, such as `"fr"`, or in the default language when the language is empty:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

// Newest first, 100 at a time; an empty page is the end.
opts := customerio.ListNewslettersOptions{Limit: 100, Sort: "desc"}
for {
  page, err := client.ListNewsletters(context.Background(), opts)
  if err != nil {
    // handle error
  }
  if len(page.Newsletters) == 0 {
    break
  }
  for _, newsletter := range page.Newsletters {
    fmt.Println(newsletter.ID, newsletter.Name, newsletter.SendState)
  }
  opts.Start = page.Next
}

contents, err := client.GetNewsletterContents(context.Background(), 128275)
if err != nil {
  // handle error
}
for _, content := range contents {
  fmt.Println(content.ID, content.Language, content.Subject)
}

// Daily counts for the last week.
report, err := client.GetNewsletterMetrics(context.Background(), 128275, customerio.NewsletterMetricsOptions{
  Period: customerio.MetricsPeriodDays,
  Steps:  7,
})
if err != nil {
  // handle error
}
fmt.Println(report.Series["sent"], report.Series["opened"])

// Opened messages, 100 at a time.
messages, err := client.GetNewsletterMessages(context.Background(), 128275, customerio.NewsletterMessagesOptions{
  Metric: "opened",
  Limit:  100,
})
if err != nil {
  // handle error
}
for _, message := range messages.Messages {
  fmt.Println(message.ID, message.Recipient)
}
```

`GetNewsletterContentMetrics` reads the same metrics for one content variant. `GetNewsletterMetricsLinks` returns the clicks per tracked link and takes the same `LinkMetricsOptions` as the broadcast and campaign link metrics; `GetNewsletterContentMetricsLinks` does the same for one variant, `Unique` included. `GetNewsletterMessages` returns the same page as `ListMessages`. `GetNewsletterLanguage` answers 400 when the one-time send has no variant in that language.

### Updating one-time send variants, translations and A/B test groups

Before a one-time send is sent, you can change its content variants, add and remove translations, and add A/B test groups. `UpdateNewsletterContent` changes one variant by its content ID, and `UpdateNewsletterLanguage` the variant in one language, or the default-language variant when the language is empty. Both take an `UpdateNewsletterContentRequest` and change only the fields you set; fields left nil are not sent. `CreateNewsletterLanguage` adds a translation and `DeleteNewsletterLanguage` removes one; the default language can't be removed.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

subject := "This week"
content, err := client.UpdateNewsletterContent(context.Background(), 128275, 45, &customerio.UpdateNewsletterContentRequest{
  Subject: &subject,
})
if err != nil {
  // handle error
}
fmt.Println(content.Subject)

// Add a French translation. An email needs Subject and Body.
subjectFR, bodyFR := "Cette semaine", "<p>Bonjour</p>"
newsletter, err := client.CreateNewsletterLanguage(context.Background(), 128275, &customerio.CreateNewsletterLanguageRequest{
  Language: "fr",
  Subject:  &subjectFR,
  Body:     &bodyFR,
})
if err != nil {
  // handle error
}
fmt.Println(newsletter.ContentIDs) // includes the new variant

if err := client.DeleteNewsletterLanguage(context.Background(), 128275, "fr"); err != nil {
  // handle error
}
```

`CreateNewsletterLanguageRequest` needs the content the one-time send's channel requires (an email needs `Subject` and `Body`), or the API answers 422; optional content left nil is copied from the default-language variant untranslated.

`CreateNewsletterTestGroup` adds an A/B test group as a copy of the existing content, and `GetNewsletterTestGroups` lists the groups with their content IDs. Once a one-time send has more than one test group, use `GetNewsletterTestGroupLanguage`, `CreateNewsletterTestGroupLanguage`, `UpdateNewsletterTestGroupLanguage` and `DeleteNewsletterTestGroupLanguage`, which take the test group ID (it can be 0) and otherwise work like the calls above.

Content made with the drag-and-drop editor, Design Studio emails, and in-app or inbox message content can't be changed this way.

### Creating, sending and scheduling one-time sends

`CreateNewsletter` creates a one-time send from a `CreateNewsletterRequest`: a `Name`, a channel `Type` (`"email"` when empty), an audience (`Recipients`, a filter over segments and attributes, or `RecipientFileURL`, not both) and the content the channel needs. Without `SendNow` or `ScheduledAt` it is created as a draft. `SendNewsletter` sends a draft now and `ScheduleNewsletter` sends it later; both deliver to the whole audience, real people included, so try them in a test workspace first. `DeleteNewsletter` deletes a one-time send with its content, settings and metrics.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

newsletter, err := client.CreateNewsletter(context.Background(), &customerio.CreateNewsletterRequest{
  Name: "Weekly update",
  Type: "email",
  // Segment conditions sit in an "or" array inside one outer "and" array.
  Recipients: map[string]any{
    "and": []any{map[string]any{"or": []any{map[string]any{"segment": map[string]any{"id": 7}}}}},
  },
  Subject: "This week",
  Body:    "<p>Here's what's new.</p>",
})
if err != nil {
  // handle error
}

// Sends to everyone in segment 7 in an hour.
scheduled, err := client.ScheduleNewsletter(context.Background(), newsletter.ID, &customerio.ScheduleNewsletterRequest{
  ScheduledAt: time.Now().Add(time.Hour).Unix(),
  Timezone:    "America/New_York",
})
if err != nil {
  // handle error
}
fmt.Println(scheduled.SendState) // scheduled

// A ScheduledAt of 0 deschedules it.
if _, err := client.ScheduleNewsletter(context.Background(), newsletter.ID, &customerio.ScheduleNewsletterRequest{ScheduledAt: 0}); err != nil {
  // handle error
}

if err := client.DeleteNewsletter(context.Background(), newsletter.ID); err != nil {
  // handle error
}
```

`ScheduledAt` is always sent, so the zero value deschedules; any other value needs a `Timezone`. `SendNewsletter` takes an optional `SendNewsletterRequest` (a send window and a rate limit) or nil, and answers 400 when the one-time send was already sent.

### Creating and activating a repeatable send

A repeatable send (a "newsletter" in the API) is created with `CreateNewsletter` and a `TriggerMode` of `"api"`. The API does not activate it when it is created: `ActivateNewsletter` activates it, and returns it with `TriggerActivatedAt` set, so that `TriggerNewsletter` can trigger it. Activating sends nothing: the repeatable send sends only when it is triggered. `SendNewsletter` and `ScheduleNewsletter` answer 400 for a repeatable send. On every `Newsletter`, `TriggerMode` is `"api"` for a repeatable send and `"none"` for a one-time send, and `TriggerActivatedAt` is nil until a repeatable send is activated.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

newsletter, err := client.CreateNewsletter(context.Background(), &customerio.CreateNewsletterRequest{
  Name:        "Order shipped",
  Type:        "email",
  TriggerMode: "api",
  Recipients: map[string]any{
    "and": []any{map[string]any{"or": []any{map[string]any{"segment": map[string]any{"id": 7}}}}},
  },
  Subject: "Your order is on its way",
  Body:    "<p>{{trigger.order_id}} has shipped.</p>",
  FromID:  2,
})
if err != nil {
  // handle error
}

active, err := client.ActivateNewsletter(context.Background(), newsletter.ID)
if err != nil {
  // handle error
}
fmt.Println(*active.TriggerActivatedAt)

// Sends the repeatable send to one person.
resp, err := client.TriggerNewsletter(context.Background(), newsletter.ID, &customerio.TriggerNewsletterRequest{
  IDs:  []string{"id1"},
  Data: map[string]any{"order_id": "A-100"},
})
if err != nil {
  // handle error
}
fmt.Println(resp.ID)
```

The repeatable send needs a valid channel, at least one template and a sender. The API answers 400 when it was not created with a `TriggerMode` of `"api"`, is already active or canceled, or uses a setting that repeatable sends do not support; 402 when the workspace's Flex wallet cannot pay for the send; and 404 when it does not exist.

### Triggering a repeatable send

`TriggerNewsletter` triggers a repeatable send (a "newsletter" in the API) and returns the trigger ID; `CancelNewsletterTrigger` cancels that trigger. The repeatable send must be active and not paused, or the API answers 400. A `TriggerNewsletterRequest` takes at most one audience: `Recipients`, `IDs`, `Emails`, `Phones`, `PerUserData` or `DataFileURL`. With none, the trigger goes to the people who match the conditions of the repeatable send. It also takes `Data` for liquid (`{{trigger.<property>}}`), a `Filter` to narrow the audience, the `IDIgnoreMissing`, `Email*` and `Phone*` flags, and `ScheduledAt`, `ExpiresAfter` and `RateLimit`.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

// Sends repeatable send 3 to two people in an hour, skipping an ID that
// matches no person.
ignoreMissing := true
resp, err := client.TriggerNewsletter(context.Background(), 3, &customerio.TriggerNewsletterRequest{
  IDs:             []string{"id1", "id4"},
  IDIgnoreMissing: &ignoreMissing,
  Data:            map[string]any{"headline": "Roadrunner spotted"},
  ScheduledAt:     time.Now().Add(time.Hour).Unix(),
})
if err != nil {
  // handle error
}

cancelled, err := client.CancelNewsletterTrigger(context.Background(), 3, resp.ID)
if err != nil {
  // handle error
}
fmt.Println(cancelled.CancelledAt)
```

A nil list is not sent, but an empty one is, and the API refuses it with a 422 instead of sending to the conditions of the repeatable send. By default the API accepts 1 trigger request every 10 seconds across all repeatable sends and broadcasts in the workspace, and up to 5 unfinished triggers for each repeatable send; past either it answers 429. A cancelled trigger that has not started never sends, and one sending with a rate limit stops at its next batch. When the trigger already ended or is sending without a rate limit, the API answers 409. Refusals are returned as a `*customerio.CustomerIOError`.

## Reading collections

The `APIClient` reads collections through the App API. `ListCollections` lists them and `GetCollection` reads one, without its rows. `GetCollectionContent` reads the rows: all of them with the zero `CollectionContentOptions`, the rows with the given `Keys` (the collection needs a key field), or a page with `Limit` and `Cursor`. With `Keys` set the API ignores `Limit` and `Cursor`. Each key goes as its own `keys` parameter and the API splits a lone key on commas, so a key holding a comma is read as one key only when more than one key is set. Each row is a `map[string]any`.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

collections, err := client.ListCollections(context.Background())
if err != nil {
  // handle error
}
for _, collection := range collections {
  fmt.Println(collection.ID, collection.Name, collection.Rows)
}

// Two rows by key, in that order.
rows, err := client.GetCollectionContent(context.Background(), 12, customerio.CollectionContentOptions{
  Keys: []string{"A-100", "A-101"},
})
if err != nil {
  // handle error
}
fmt.Println(rows.Rows)

// Every row, 1000 at a time.
opts := customerio.CollectionContentOptions{Limit: 1000}
for {
  page, err := client.GetCollectionContent(context.Background(), 12, opts)
  if err != nil {
    // handle error
  }
  for _, row := range page.Rows {
    fmt.Println(row["sku"])
  }
  if page.NextCursor == "" {
    break
  }
  opts.Cursor = page.NextCursor
}
```

With the zero options the API returns the whole collection as JSON Lines, one row per line; `GetCollectionContent` decodes every line into `Rows`, and an empty collection gives no rows. A collection too large to read whole answers 400, and a whole read over 32 MiB returns an error, so page through a very large collection instead.

`GetCollectionWrite` reads the status of a write you submitted, by the ID the write returned. `GetCollectionSync` reads a collection's sync from a collection source and `GetCollectionSyncRejects` pages through the rows it couldn't load; both answer 404 when the collection has no sync. `ListCollectionSources` lists the cloud storage buckets connected as sources and `GetCollectionSource` reads one; the API never returns a source's credentials.

### Creating and updating collections

`CreateCollection` creates a collection from a `CreateCollectionRequest`: a `Name`, and the rows as `Data` or a `URL` of a CSV or JSON file, not both. `KeyField` names the attribute that holds each row's unique key, which writing, deleting or reading rows by key needs; `DeleteField` names an attribute that marks a row for deletion. `UpdateCollection` renames a collection, replaces its rows, or changes its key field or delete field (a pointer to an empty string removes either). `UpdateCollectionContent` replaces every row, sent as a JSON array. `DeleteCollection` deletes a collection and its rows.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

collection, _, err := client.CreateCollection(context.Background(), &customerio.CreateCollectionRequest{
  Name:        "products",
  Data:        []map[string]any{{"sku": "A-100", "price": 19}, {"sku": "A-101", "price": 24}},
  KeyField:    "sku",
  DeleteField: "deleted",
})
if err != nil {
  // handle error
}

// Updates one row and deletes another, by key.
write, err := client.SubmitCollectionWrite(context.Background(), collection.ID, &customerio.SubmitCollectionWriteRequest{
  Data: []map[string]any{{"sku": "A-100", "price": 21}, {"sku": "A-101", "deleted": true}},
})
if err != nil {
  // handle error
}

status, err := client.GetCollectionWrite(context.Background(), collection.ID, write.ID)
if err != nil {
  // handle error
}
fmt.Println(status.State) // queued, then applied
```

`SubmitCollectionWrite` adds, updates or deletes rows by key without replacing the rest; send `Data`, a `URL`, or a file in a collection source as `SourceID` and `Path`. The API queues it and returns the write, which `GetCollectionWrite` reads. `UpdateCollection` also returns a write when it queues a change of the key field or delete field (a 202), and `CreateCollection` from a `URL` and `UpdateCollectionContent` when the rows don't load in time; the write is nil otherwise.

`CreateCollectionSource` connects an S3, Cloud Storage or Azure bucket from a `CreateCollectionSourceRequest` (`Name`, `Provider`, `Bucket`, `Prefix`, `Region` for S3, and `Credentials`); the API reads the bucket before it saves the source. `CheckCollectionSource` checks the credentials can still read it, and `DeleteCollectionSource` disconnects it. `SetCollectionSync` makes a collection load new or changed files from a folder of a source every `PollHours`, `PollCollectionSync` checks the folder now, and `DeleteCollectionSync` stops the sync; the collection needs a key field.

## Managing assets

The `APIClient` manages the files and folders of the asset library through the App API. `CreateAsset` uploads a file as `multipart/form-data` from a `CreateAssetRequest`: the content as an `io.Reader` in `Data` and a `Filename`, plus an optional `Name` (the filename by default) and `ParentFolderID` (the root level by default). The part's content type comes from `ContentType`, or from the extension of `Filename` (`.bmp`, `.jpg`, `.jpeg`, `.png`, `.gif` or `.pdf`). The API accepts those images and PDF files up to 2 MB.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

folder, err := client.CreateAssetFolder(context.Background(), &customerio.CreateAssetFolderRequest{Name: "Banners"})
if err != nil {
  // handle error
}

f, err := os.Open("spring-sale.png")
if err != nil {
  // handle error
}
defer f.Close()

asset, err := client.CreateAsset(context.Background(), &customerio.CreateAssetRequest{
  Data:           f,
  Filename:       "spring-sale.png",
  ParentFolderID: folder.ID,
})
if err != nil {
  // handle error
}
fmt.Println(asset.Path)

// The files directly in the folder, 100 at a time.
page, err := client.ListAssets(context.Background(), customerio.AssetListOptions{
  ParentFolderID:        folder.ID,
  DirectDescendantsOnly: true,
  Limit:                 100,
})
if err != nil {
  // handle error
}
fmt.Println(page.Meta.Pagination.Total)
```

`ListAssets` and `ListAssetFolders` read a page of files or folders: everything with the zero `AssetListOptions`, or what is in `ParentFolderID` and its subfolders (only its direct children with `DirectDescendantsOnly`), a `Page` at a time. `GetAsset` and `GetAssetFolder` read one. `UpdateAsset` and `UpdateAssetFolder` rename a file or folder, or move it with `ParentFolderID` (a pointer to 0 moves it to the root level); the content of a file can't be changed. `DeleteAsset` deletes a file that isn't in use, and `DeleteAssetFolder` an empty folder.

## Reading sender identities

The `APIClient` reads senders (who your messages are "from") through the App API. `ListSenderIdentities` reads them a page at a time:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

// Every sender that isn't hidden, newest first, 50 at a time.
hidden := false
opts := customerio.ListSenderIdentitiesOptions{Limit: 50, Sort: "desc", Hidden: &hidden}
for {
  page, err := client.ListSenderIdentities(context.Background(), opts)
  if err != nil {
    // handle error
  }
  if len(page.SenderIdentities) == 0 {
    break
  }
  for _, sender := range page.SenderIdentities {
    fmt.Println(sender.ID, sender.Address, sender.TemplateType)
  }
  opts.Start = page.Next
}
```

`Hidden` filters on whether a sender is hidden: a pointer to `true` returns only hidden senders, a pointer to `false` only the others, and nil returns both. `GetSenderIdentity` reads one sender, and `GetSenderIdentityUsedBy` lists the campaign messages and the one-time send content IDs that use it; it answers 404 for a sender that no campaign or one-time send message uses.

## Reading the subscription center

The `APIClient` reads your subscription center's topics and channels through the App API, and creates links to a person's standalone subscription center page:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

topics, err := client.ListSubscriptionTopics(context.Background())
if err != nil {
  // handle error
}
for _, topic := range topics {
  fmt.Println(topic.Identifier, topic.Name, topic.SubscribedByDefault)
}

channels, err := client.ListSubscriptionChannels(context.Background())
if err != nil {
  // handle error
}
for _, channel := range channels {
  fmt.Println(channel.Type, channel.Name, channel.SubscribedByDefault)
}

// A link to person 5's subscription center, valid for 24 hours.
token, err := client.GetSubscriptionCenterToken(context.Background(), "5")
if err != nil {
  // handle error
}
fmt.Println(token.URL)
```

Both lists are empty when the workspace has no topics or no channel options. `GetSubscriptionCenterToken` takes the person's ID or their cio_id (without a `cio_` prefix) and answers 400 for a value that matches nobody in the workspace.

## Listing Customer.io's IP addresses

If a firewall, or your Custom SMTP provider's IP access settings, deny access to unknown addresses, allowlist the addresses Customer.io sends from. `ListIPAddresses` returns them as plain strings:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

addresses, err := client.ListIPAddresses(context.Background())
if err != nil {
  // handle error
}
for _, address := range addresses {
  fmt.Println(address)
}
```

The addresses apply to all message types and webhooks, except push notifications. The list is the same for every workspace in a region, but the EU list differs from the US one: call it with the region your workspace is in.

## Managing ESP suppressions

The email service provider (ESP) suppresses addresses that bounce or report spam. `SearchSuppression` tells you whether, and why, an address is suppressed:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))
ctx := context.Background()

result, err := client.SearchSuppression(ctx, "person@example.com")
if err != nil {
  // handle error
}
if result.Category != "" {
  fmt.Println("suppressed as", result.Category)
}
```

`ListSuppressions` reads one list with offset paging, and `ListDomainSuppressions` pages through one sending domain with the `Next` cursor, which is faster for a large list:

```go
page, err := client.ListDomainSuppressions(ctx, "mail.example.com", customerio.SuppressionTypeBounces,
  customerio.DomainSuppressionsOptions{Limit: 1000})
if err != nil {
  // handle error
}
for _, s := range page.Suppressions {
  fmt.Println(s.Email, s.Reason)
}
// Next page: DomainSuppressionsOptions{Limit: 1000, Start: page.Next}
```

`CreateSuppression` and `DeleteSuppression` add an address to, or remove it from, the bounces or spam reports list (`SuppressionTypeBounces` or `SuppressionTypeSpamReports`). The address is suppressed only at the ESP; the person stays in your workspace:

```go
err = client.CreateSuppression(ctx, customerio.SuppressionTypeBounces, "person@example.com")
// ...
err = client.DeleteSuppression(ctx, customerio.SuppressionTypeBounces, "person@example.com")
```

## Describing attributes and events in the data index

`BatchUpdateAttributes` and `BatchUpdateEvents` add attributes and events to your workspace's data index, or update the ones it has, with a description of what each means (up to 255 characters). Descriptions help Customer.io's AI tools understand your data. Send up to 100 per call; each needs a `Name`:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))
ctx := context.Background()

err := client.BatchUpdateAttributes(ctx, []customerio.DataIndexAttribute{
  {Name: "last_active", Description: "The last time the person used the app after logging in."},
})
if err != nil {
  // handle error
}

err = client.BatchUpdateEvents(ctx, []customerio.DataIndexEvent{
  {Name: "purchase_completed", Description: "The person completed a purchase."},
})
```

On a Premium plan, `PrivacyLevel` marks an attribute as sensitive (`1`) or not (`0`). Leave it nil to send no level:

```go
sensitive := 1
err = client.BatchUpdateAttributes(ctx, []customerio.DataIndexAttribute{
  {Name: "date_of_birth", PrivacyLevel: &sensitive},
})
```

These calls only describe your data: set attributes and send events with the Track or Pipelines API. A new attribute or event shows in the data index once a person has it.

## Listing the workspaces in your account

`ListWorkspaces` returns every workspace in your account, not only the one your key belongs to, with its usage:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

workspaces, err := client.ListWorkspaces(context.Background())
if err != nil {
  // handle error
}
for _, w := range workspaces {
  fmt.Println(w.ID, w.Name, w.MessagesSent, w.People)
}
```

`MessagesSent` and `BillableMessagesSent` count the current billing period; `People`, `ObjectTypes` and `Objects` are current counts that update roughly every hour. Customer.io caches the counts, so they may be up to two hours old.

## Reading audit logs

`ListAuditLogs` returns the activity in the workspace your key belongs to, one page at a time and newest first. Filter it with `AuditLogsOptions`, and pass `Pagination.NextCursor` as `Cursor` to get the next page:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

// The changes to segments in November, 100 at a time.
opts := customerio.AuditLogsOptions{
  ObjectType: "Segment",
  StartTime:  time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
  EndTime:    time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
  Limit:      100,
}
for {
  page, err := client.ListAuditLogs(context.Background(), opts)
  if err != nil {
    // handle error
  }
  for _, entry := range page.Entries {
    fmt.Println(entry.ID, entry.Action, entry.ObjectType, entry.ObjectID, entry.UserID)
  }
  if page.Pagination.NextCursor == 0 {
    break
  }
  opts.Cursor = page.Pagination.NextCursor
}
```

`NextCursor` is `0` on the last page, which can still hold entries. `page.Users` holds the team members the entries name, with their email addresses. `GetAuditLog` reads one entry by ID; for an update, `ChangedFrom` and `ChangedTo` hold the fields that changed, as raw JSON. Results cover the audit log history your plan includes.

`ListAccountAuditLogs` and `GetAccountAuditLog` read account-wide activity (sign-ins, team members, roles, API keys and SSO settings) the same way. They need an audit log key, which an account admin creates; other keys get a `403`.

## Live notifications

Start, update and end iOS Live Activities and Android live notifications, and check their status. `StartLiveNotification` returns the instance ID the other calls take. Send the complete content state on every call: partial updates aren't supported.

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))
ctx := context.Background()

instance, err := client.StartLiveNotification(ctx, &customerio.StartLiveNotificationRequest{
  Identifiers:      customerio.LiveNotificationIdentifiers{ID: "5"},
  NotificationType: "io.customer.livenotifications.segments",
  Attributes:       map[string]any{"header": "Order 1001"},
  ContentState:     map[string]any{"status": "Packed", "segmentsTotal": 4, "segmentsComplete": 1},
  Platform:         "ios",
  PushPayload: &customerio.LiveNotificationPushPayload{
    Alert: &customerio.LiveNotificationAlert{Title: "Order 1001", Body: "Your order is packed"},
  },
})
if err != nil {
  // handle error
}

_, err = client.UpdateLiveNotification(ctx, &customerio.UpdateLiveNotificationRequest{
  InstanceID:   instance.InstanceID,
  ContentState: map[string]any{"status": "Out for delivery", "segmentsTotal": 4, "segmentsComplete": 3},
})

_, err = client.EndLiveNotification(ctx, &customerio.EndLiveNotificationRequest{
  InstanceID:   instance.InstanceID,
  ContentState: map[string]any{"status": "Delivered", "segmentsTotal": 4, "segmentsComplete": 4},
})

status, err := client.GetLiveNotification(ctx, instance.InstanceID)
if err != nil {
  // handle error
}
fmt.Println(status.State) // active, ended, expired or failed
```

Set exactly one of `ID`, `Email`, `Phone` or `CioID` in `Identifiers`; the person must already exist. `CioID` is the identifier Customer.io sets for the person, like `03000001`, without the `cio_` prefix other endpoints use: a prefixed value gets a `400`. `Internal` is the older name for `CioID` and still works. On iOS a start is a push-to-start (iOS 17.2 or later): the device needs a push-to-start token for the notification type, and the request needs a `PushPayload` alert with a title and body. On Android it's an FCM data message the SDK renders. Without a `PushPayload`, an update or end is silent. A recently started activity can answer `404` from `GetLiveNotification` until it's processed.

To make a start safe to retry, set `InstanceID` to your own [ULID](https://github.com/ulid/spec), generated in the last 24 hours and new for each person and activity. Repeating a start with the same `InstanceID` returns that ID and doesn't start a second activity; using it for another person or notification type gets a `409`. Leave it empty and Customer.io generates one. `Expiration` is when Customer.io marks the activity expired and stops sending updates or ends for it, at most 8 hours from now; without one, or with a time in the past, the activity expires 8 hours after it starts. It doesn't change anything on the person's phone.

To tell an iPhone when the content goes out of date, like when a delivery should have arrived, point `StaleDate` at a unix timestamp in seconds, no more than 8 hours from now. At about that time, iOS tells your app's widget, which chooses what to show. On a start it must be in the future, or the start gets a `400`; set it at least a few minutes ahead, because an iPhone doesn't show an activity that arrives already out of date. On an update a time in the past means the content is out of date as soon as it arrives, and an update without `StaleDate` clears the earlier one, so set it on every update. Android ignores it. A negative value, or one more than 8 hours ahead (such as a timestamp in milliseconds), gets a `400`.

```go
staleAt := time.Now().Add(30 * time.Minute).Unix()
_, err = client.UpdateLiveNotification(ctx, &customerio.UpdateLiveNotificationRequest{
  InstanceID:   instance.InstanceID,
  ContentState: map[string]any{"status": "Out for delivery", "segmentsTotal": 4, "segmentsComplete": 3},
  StaleDate:    &staleAt,
})
```

On iPhone, an ended activity's final content can stay on the Lock Screen for up to 4 hours. To choose when iOS removes it, point `DismissalDate` at a unix timestamp in seconds, up to 4 hours from now; `0` or a time in the past removes it right away. Leave it nil and iOS decides. Android ignores it. A negative value, or one more than 4 hours ahead (such as a timestamp in milliseconds), gets a `400`.

```go
dismissAt := time.Now().Add(15 * time.Minute).Unix()
_, err = client.EndLiveNotification(ctx, &customerio.EndLiveNotificationRequest{
  InstanceID:    instance.InstanceID,
  ContentState:  map[string]any{"status": "Delivered", "segmentsTotal": 4, "segmentsComplete": 4},
  DismissalDate: &dismissAt,
})
```

## Reading segments

The `APIClient` reads segments through the App API. List them with `ListSegments`, then page through the people in one:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

segments, err := client.ListSegments(context.Background())
if err != nil {
  // handle error
}

for _, segment := range segments {
  count, err := client.GetSegmentCustomerCount(context.Background(), segment.ID)
  if err != nil {
    // handle error
  }
  fmt.Println(segment.Name, segment.State, count)
}

// The people in segment 7, 1000 at a time.
opts := customerio.SegmentMembershipOptions{Limit: 1000}
for {
  page, err := client.GetSegmentMembership(context.Background(), 7, opts)
  if err != nil {
    // handle error
  }
  for _, person := range page.Identifiers {
    fmt.Println(person.CioID)
  }
  if page.Next == "" {
    break
  }
  opts.Start = page.Next
}
```

`GetSegment` reads one segment, and `GetSegmentUsedBy` lists the campaigns and newsletters that use it. A segment whose `State` is `"build"` is still being calculated, so its count and members may change.

### Creating and deleting manual segments

`CreateSegment` creates an empty manual segment and returns it; `Description` is optional. Add people to it with the Track client's `AddPeopleToSegment`. `DeleteSegment` deletes a manual segment by ID:

```go
segment, err := client.CreateSegment(context.Background(), &customerio.CreateSegmentRequest{
  Name:        "VIP",
  Description: "Hand-picked people",
})
if err != nil {
  // handle error
}

if err := client.DeleteSegment(context.Background(), segment.ID); err != nil {
  // handle error
}
```

Data-driven and snapshot segments can't be created or deleted this way. A manual segment used in another segment, an automation, an unsent one-time send or a SQL import can't be deleted either: the API answers with a 422, returned as a `*customerio.CustomerIOError`.

## Exporting data

The `APIClient` exports people and message deliveries through the App API. An export runs in the background: start it, follow it with `GetExport` until its `Status` is `"done"`, then ask `DownloadExport` for a link to the file:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

// Everyone in segment 4, with their plan as an extra column.
export, err := client.CreateCustomersExport(context.Background(), &customerio.CreateCustomersExportRequest{
  Filters:    map[string]any{"segment": map[string]any{"id": 4}},
  Attributes: []string{"plan"},
})
if err != nil {
  // handle error
}

for export.Status == "pending" {
  time.Sleep(10 * time.Second)
  export, err = client.GetExport(context.Background(), export.ID)
  if err != nil {
    // handle error
  }
}
if export.Status == "failed" {
  // the export won't be downloadable
}

download, err := client.DownloadExport(context.Background(), export.ID)
if err != nil {
  // handle error
}
fmt.Println(download.URL) // a signed link, valid for 15 minutes
```

`Filters` takes the same filter object as `SearchCustomers`. `ListExports` lists the workspace's recent exports.

`CreateDeliveriesExport` exports message deliveries. Every field is optional; with no ID it exports every delivery in the time range, and without `Start` and `End` the range is the last 6 months:

```go
export, err := client.CreateDeliveriesExport(context.Background(), &customerio.CreateDeliveriesExportRequest{
  CampaignID: 46,
  Metric:     "opened",
  Start:      1767225600,
  End:        1769904000,
})
```

Set at most one of `ActionID`, `CampaignID`, `TemplateID`, `NewsletterID` and `TransactionalMessageID`; when several are set, only the first in that order counts. `Drafts: true` exports drafts (messages not sent yet) instead of sent messages, not both. A range longer than 1 year is refused with a 400.

## Reading objects

The `APIClient` reads objects, such as companies or accounts, through the App API. List the object types with `ListObjectTypes`, find objects of one type with a filter, then read one:

```go
client := customerio.NewAPIClient("<extapikey>", customerio.WithRegion(customerio.RegionUS))

types, err := client.ListObjectTypes(context.Background())
if err != nil {
  // handle error
}
for _, t := range types {
  fmt.Println(t.ID, t.Name)
}

// Companies (object type 1) with a name, 100 at a time.
page, err := client.FindObjects(context.Background(), 1, map[string]any{
  "object_attribute": map[string]any{"field": "name", "operator": "exists", "type_id": "1"},
}, customerio.FindObjectsOptions{Limit: 100})
if err != nil {
  // handle error
}
fmt.Println(page.IDs, page.Next) // pass page.Next as Start for the next page

object, err := client.GetObjectAttributes(context.Background(), 1, "acme", customerio.ObjectIDTypeObjectID)
if err != nil {
  // handle error
}
fmt.Println(object.Attributes["name"])

// The people related to the object.
rels, err := client.GetObjectRelationships(context.Background(), 1, "acme", customerio.ObjectRelationshipsOptions{Limit: 100})
if err != nil {
  // handle error
}
for _, rel := range rels.Relationships {
  fmt.Println(rel.Identifiers.CioID)
}
```

`FindObjects` only reads. Each `object_attribute` condition in its filter needs a `type_id` that matches the object type. Pass `customerio.ObjectIDTypeCioObjectID` to `GetObjectAttributes`, or as `IDType` in `ObjectRelationshipsOptions`, to look an object up by its `cio_object_id` instead of its `object_id`. An object can appear on more than one page of results.

## Sending data to the Pipelines API

`PipelinesClient` sends identify, track, page, screen, group and alias calls to the [Pipelines API](https://docs.customer.io/integrations/api/cdp/) (`cdp.customer.io`), one request per call. Create it with a secret key (`sk_…`) from the Customer.io API integration, sent as a Bearer token; the region comes from the key. A secret key made without a source is refused until you attach a source to it. A legacy Data Pipelines source write key works too, with HTTP Basic auth, and defaults to `customerio.RegionUS` unless you pass `WithRegion`.

```go
cdp, err := customerio.NewPipelinesClient(os.Getenv("CUSTOMERIO_KEY"), customerio.WithPipelinesStrictMode())
if err != nil {
  log.Fatal(err)
}

ctx := context.Background()

if err := cdp.Identify(ctx, &customerio.IdentifyPayload{
  UserID: "1",
  Traits: map[string]any{"email": "customer@example.com", "plan": "pro"},
}); err != nil {
  // handle error
}

if err := cdp.Track(ctx, &customerio.TrackPayload{
  UserID:     "1",
  Event:      "Order Completed",
  Properties: map[string]any{"price": 23.45},
}); err != nil {
  // handle error
}

// Several calls in one request.
if err := cdp.Batch(ctx,
  &customerio.GroupPayload{UserID: "1", GroupID: "acme-co", Traits: map[string]any{"plan": "enterprise"}},
  &customerio.AliasPayload{UserID: "1", PreviousID: "anon-abc-123"},
); err != nil {
  // handle error
}
```

`Page` and `Screen` record page and screen views. `Identify`, `Page` and `Screen` need a `UserID` or an `AnonymousID`; `Track` needs an `Event` and a `UserID`, `AnonymousID` or `GroupID`; `Group` needs only a `GroupID`; `Alias` needs a `PreviousID` and a `UserID` or an `AnonymousID`. A missing one returns a `ParamError` without sending anything, and so does a batch item that misses what its own call needs, with the item's index in `Param` (like `items[2].GroupID`). Each call, and each item in a batch, gets a random `MessageID`, the current `Timestamp` and `Context.Library` when you leave them unset; set them in the embedded `PipelinesCommon` to override them, for example to backfill with a past `Timestamp`. `PipelinesCommon` also takes `SentAt` and `OriginalTimestamp`, which are never filled in. The API uses `OriginalTimestamp` when a call has no `Timestamp`, so setting `OriginalTimestamp` without `Timestamp` sends no timestamp at all; a `Timestamp` you set still wins. `SentAt` must be the real send time: the API shifts the stored time by any difference between `SentAt` and when the call arrives.

`NewPipelinesClient` takes `WithRegion`, `WithHTTPClient`, `WithUserAgent` and `WithURL` (the host, without `/v1`; it must start with `https://` with an API key), plus two options of its own: `WithPipelinesStrictMode` sends `X-Strict-Mode: 1`, so the API answers a bad call with an error status instead of accepting and dropping it, and `WithPipelinesDefaultContext` sets `Context` fields merged under every call's, the call's own fields winning. A non-2xx answer comes back as a `*customerio.CustomerIOError`.

## Context Support
There are additional API methods that support passing a context that satisfies the `context.Context` interface to allow better control over dispatched requests. `Identify`, `Track`, `TrackAnonymous`, `Delete`, `AddDevice`, `DeleteDevice`, `Suppress`, `Unsuppress` and `MergeCustomers` each have a `...Ctx` variant that takes a `context.Context` first: `IdentifyCtx`, `TrackCtx`, `TrackAnonymousCtx`, `DeleteCtx`, `AddDeviceCtx`, `DeleteDeviceCtx`, `SuppressCtx`, `UnsuppressCtx` and `MergeCustomersCtx`. The other Track methods and every `APIClient` method take a `context.Context` as their first argument. For example with sending an event:
```go
// Create an instance of the Customer.io Track API client
track := customerio.NewTrackClient(siteID, trackAPIKey, customerio.WithRegion(customerio.RegionUS))

// Create a context with a 5s deadline
ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(5*time.Second))
defer cancel()

if err := track.TrackCtx(ctx, "5", "purchase", map[string]any{
    "type": "socks",
    "price": "13.99",
}); err != nil {
  // handle error
}
```

## Support

For help or to report a bug, [contact Customer.io Support](https://fly.customer.io/?support=true). We don't track issues in this repository.

## Contributing

This repository is published from a private one, so we read pull requests as suggestions and make the change ourselves.
