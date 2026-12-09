// Package webpush sends web push notifications to browsers with the VAPID
// protocol, through the push service each browser subscribed to.
package webpush

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	wp "github.com/SherClockHolmes/webpush-go"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/config"
)

// ErrGone means the push service no longer knows the subscription (404 or 410):
// the browser unsubscribed or the subscription expired, and it must be deleted.
var ErrGone = errors.New("push subscription is gone")

// pushTTL is how long a push service keeps a notification for a browser that
// is offline.
const pushTTL = 24 * 60 * 60

// Subscription is the push subscription of one browser.
type Subscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}

// Client sends notifications signed with the server's VAPID keys.
type Client struct {
	cfg  config.WebPush
	http *http.Client
}

func New(cfg config.WebPush) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}
}

// Configured tells whether the VAPID keys are set.
func (c *Client) Configured() bool { return c != nil && c.cfg.Configured() }

// PublicKey is the VAPID public key browsers subscribe with; empty when web
// push is not configured.
func (c *Client) PublicKey() string {
	if !c.Configured() {
		return ""
	}
	return c.cfg.PublicKey
}

// Send delivers payload to the browser. It returns ErrGone when the push
// service answers 404 or 410, and an error for any other failure.
func (c *Client) Send(ctx context.Context, sub Subscription, payload []byte) error {
	if !c.Configured() {
		return errors.New("web push is not configured")
	}
	resp, err := wp.SendNotificationWithContext(ctx, payload, &wp.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     wp.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &wp.Options{
		HTTPClient:      c.http,
		Subscriber:      c.cfg.Subject,
		TTL:             pushTTL,
		VAPIDPublicKey:  c.cfg.PublicKey,
		VAPIDPrivateKey: c.cfg.PrivateKey,
	})
	if err != nil {
		return fmt.Errorf("send push: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))

	switch {
	case resp.StatusCode == http.StatusNotFound, resp.StatusCode == http.StatusGone:
		return ErrGone
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		return fmt.Errorf("push service answered %d", resp.StatusCode)
	}
	return nil
}
