package customerio

import "context"

// Unsubscribe sets the unsubscribed attribute of the person a delivery went
// to, and attributes the change to that delivery, by sending a POST to
// /unsubscribe/{delivery_id} on the Track API host. Use it to send
// unsubscribes from your own unsubscribe page. deliveryID is the
// CIO-Delivery-ID of the message the person unsubscribed from; unsubscribe
// true unsubscribes them, false resubscribes them.
//
// It changes only the unsubscribed attribute: custom subscription
// attributes need a separate Identify call. The endpoint doesn't need
// credentials; the client sends its usual Authorization header anyway. A
// refused request, such as a malformed delivery ID (400), is a
// *CustomerIOError. It returns a ParamError, without sending anything, when
// deliveryID is empty.
func (c *CustomerIO) Unsubscribe(ctx context.Context, deliveryID string, unsubscribe bool) error {
	if deliveryID == "" {
		return ParamError{Param: "deliveryID"}
	}
	_, _, err := c.send(ctx, "POST", c.URL+formatPath("/unsubscribe/%s", deliveryID), map[string]bool{"unsubscribe": unsubscribe})
	return err
}
