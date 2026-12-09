package mailer

import (
	"bufio"
	"context"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"strings"
	"testing"
	"time"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/config"
)

// fakeSMTP accepts one delivery on a local port and returns what it received.
func fakeSMTP(t *testing.T) (host string, port int, received <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	out := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		r := bufio.NewReader(conn)
		say := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		say("220 fake ESMTP")
		var data strings.Builder
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			cmd := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				say("250 fake")
			case strings.HasPrefix(cmd, "MAIL"), strings.HasPrefix(cmd, "RCPT"):
				say("250 ok")
			case cmd == "DATA":
				say("354 go ahead")
				for {
					l, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if l == ".\r\n" {
						break
					}
					data.WriteString(l)
				}
				say("250 queued")
			case cmd == "QUIT":
				say("221 bye")
				out <- data.String()
				return
			default:
				say("250 ok")
			}
		}
	}()
	addr := ln.Addr().(*net.TCPAddr)
	return "127.0.0.1", addr.Port, out
}

func TestSendDeliversBothPartsAndHeaders(t *testing.T) {
	host, port, received := fakeSMTP(t)
	m := New(config.SMTP{Host: host, Port: port, From: "Punto Vecinal <avisos@puntovecinal.pe>"})
	if !m.Configured() {
		t.Fatal("Configured() = false with a host")
	}

	err := m.Send(context.Background(), Message{
		To:      "rosa@example.com",
		Subject: `Novedades de "Poste sin luz" — ñandú`,
		Text:    "Hay un nuevo aporte.\nVer el reporte: http://localhost/reports/1",
		HTML:    "<p>Hay un nuevo aporte.</p>",
		Headers: map[string]string{
			"List-Unsubscribe":      "<http://localhost:8080/email/unsubscribe?token=abc>",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		},
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	var raw string
	select {
	case raw = <-received:
	case <-time.After(5 * time.Second):
		t.Fatal("the fake server received nothing")
	}
	msg, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil {
		t.Fatal(err)
	}
	if subject != `Novedades de "Poste sin luz" — ñandú` {
		t.Errorf("subject = %q", subject)
	}
	if got := msg.Header.Get("List-Unsubscribe"); got != "<http://localhost:8080/email/unsubscribe?token=abc>" {
		t.Errorf("List-Unsubscribe = %q", got)
	}
	if got := msg.Header.Get("List-Unsubscribe-Post"); got != "List-Unsubscribe=One-Click" {
		t.Errorf("List-Unsubscribe-Post = %q", got)
	}
	if got := msg.Header.Get("To"); !strings.Contains(got, "rosa@example.com") {
		t.Errorf("To = %q", got)
	}

	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/alternative" {
		t.Fatalf("Content-Type = %q (%v)", msg.Header.Get("Content-Type"), err)
	}
	parts := map[string]string{}
	mr := multipart.NewReader(msg.Body, params["boundary"])
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(quotedprintable.NewReader(p))
		if err != nil {
			t.Fatal(err)
		}
		mt, _, _ := mime.ParseMediaType(p.Header.Get("Content-Type"))
		parts[mt] = string(body)
	}
	if !strings.Contains(parts["text/plain"], "Ver el reporte") {
		t.Errorf("text part = %q", parts["text/plain"])
	}
	if !strings.Contains(parts["text/html"], "<p>Hay un nuevo aporte.</p>") {
		t.Errorf("html part = %q", parts["text/html"])
	}
}

func TestSendWithoutHostFails(t *testing.T) {
	m := New(config.SMTP{})
	if m.Configured() {
		t.Fatal("Configured() = true without a host")
	}
	if err := m.Send(context.Background(), Message{To: "a@b.pe"}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestSendRefusedByServerFails(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		_, _ = conn.Write([]byte("554 no service\r\n"))
		_ = conn.Close()
	}()
	m := New(config.SMTP{Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, From: "avisos@puntovecinal.pe"})
	if err := m.Send(context.Background(), Message{To: "a@b.pe", Subject: "x", Text: "x", HTML: "x"}); err == nil {
		t.Fatal("expected an error when the server refuses")
	}
}
