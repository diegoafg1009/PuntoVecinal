package webpush

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	wp "github.com/SherClockHolmes/webpush-go"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/config"
)

// testClient returns a client with fresh VAPID keys and a subscription whose
// browser keys are valid, pointing at endpoint.
func testClient(t *testing.T, endpoint string) (*Client, Subscription) {
	t.Helper()
	priv, pub, err := wp.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	browser, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	if _, err := rand.Read(auth); err != nil {
		t.Fatal(err)
	}
	c := New(config.WebPush{PublicKey: pub, PrivateKey: priv, Subject: "mailto:avisos@puntovecinal.pe"})
	return c, Subscription{
		Endpoint: endpoint,
		P256dh:   base64.RawURLEncoding.EncodeToString(browser.PublicKey().Bytes()),
		Auth:     base64.RawURLEncoding.EncodeToString(auth),
	}
}

func TestSendSucceedsOn201(t *testing.T) {
	var gotAuth, gotEncoding string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotEncoding = r.Header.Get("Content-Encoding")
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	c, sub := testClient(t, server.URL)
	if !c.Configured() || c.PublicKey() == "" {
		t.Fatal("client with keys should be configured")
	}
	if err := c.Send(context.Background(), sub, []byte(`{"title":"x"}`)); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if !strings.HasPrefix(gotAuth, "vapid ") {
		t.Errorf("Authorization = %q, want a vapid header", gotAuth)
	}
	if gotEncoding == "" {
		t.Error("the payload should be sent encrypted")
	}
}

func TestSendReturnsErrGoneOn404And410(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusGone} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		c, sub := testClient(t, server.URL)
		err := c.Send(context.Background(), sub, []byte("x"))
		server.Close()
		if !errors.Is(err, ErrGone) {
			t.Errorf("status %d: err = %v, want ErrGone", status, err)
		}
	}
}

func TestSendReportsOtherFailures(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	c, sub := testClient(t, server.URL)
	err := c.Send(context.Background(), sub, []byte("x"))
	if err == nil || errors.Is(err, ErrGone) {
		t.Fatalf("err = %v, want a plain failure", err)
	}
}

func TestNotConfigured(t *testing.T) {
	c := New(config.WebPush{})
	if c.Configured() || c.PublicKey() != "" {
		t.Fatal("empty keys should disable web push")
	}
	if err := c.Send(context.Background(), Subscription{}, nil); err == nil {
		t.Fatal("Send should fail when not configured")
	}
}
