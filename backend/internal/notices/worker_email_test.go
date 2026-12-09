package notices

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/mailer"
)

type sweepStore struct {
	fakeStore
	items  []QueuedEmail
	sent   [][]int64
	failed [][]int64
	next   time.Time
}

func (s *sweepStore) ClaimEmails(context.Context, ClaimEmailsParams) ([]QueuedEmail, error) {
	return s.items, nil
}
func (s *sweepStore) MarkEmailsSent(_ context.Context, ids []int64, _ time.Time) error {
	s.sent = append(s.sent, ids)
	return nil
}
func (s *sweepStore) MarkEmailsFailed(_ context.Context, ids []int64, next time.Time, _ int, _ time.Time) error {
	s.failed = append(s.failed, ids)
	s.next = next
	return nil
}

type fakeMailer struct {
	msgs    []mailer.Message
	failFor string
	off     bool
}

func (m *fakeMailer) Configured() bool { return !m.off }
func (m *fakeMailer) Send(_ context.Context, msg mailer.Message) error {
	if msg.To == m.failFor {
		return errors.New("smtp down")
	}
	m.msgs = append(m.msgs, msg)
	return nil
}

func TestSweepSendsOneEmailPerGroupAndRetriesFailuresWithoutBlocking(t *testing.T) {
	u1, u2 := uuid.New(), uuid.New()
	item := func(id int64, u uuid.UUID, to, kind string, attempts int) QueuedEmail {
		return QueuedEmail{ID: id, UserID: u, ReportID: reportX, ReportTitle: "Poste", Kind: kind, Status: "derivado", AuthorName: "Rosa", Email: to, Attempts: attempts}
	}
	store := &sweepStore{items: []QueuedEmail{
		item(1, u1, "fail@x.pe", KindAporte, 1), item(2, u1, "fail@x.pe", KindStatus, 0),
		item(3, u2, "ok@x.pe", KindAporte, 0), item(4, u2, "ok@x.pe", KindAporte, 0), item(5, u2, "ok@x.pe", KindAporte, 0),
	}}
	m := &fakeMailer{failFor: "fail@x.pe"}
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	w := NewWorker(store, m, &fakePusher{}, slog.New(slog.NewTextHandler(io.Discard, nil)), WorkerOptions{
		AppURL: "http://app", APIURL: "http://api", UnsubscribeSecret: []byte("s"), Now: func() time.Time { return now },
	})

	w.SweepEmails(context.Background())

	if len(m.msgs) != 1 || len(store.sent) != 1 || len(store.sent[0]) != 3 {
		t.Fatalf("msgs = %d, sent = %v: the healthy group should go in one email of 3 items", len(m.msgs), store.sent)
	}
	msg := m.msgs[0]
	if strings.Count(msg.Text, "Nuevo aporte de Rosa") != 3 || !strings.Contains(msg.Text, "Dejar de recibir estos correos") || !strings.Contains(msg.HTML, "Ver el reporte") {
		t.Errorf("unexpected body: %q", msg.Text)
	}
	if !strings.HasPrefix(msg.Headers["List-Unsubscribe"], "<http://api/email/unsubscribe?token=") {
		t.Errorf("List-Unsubscribe = %q", msg.Headers["List-Unsubscribe"])
	}
	if len(store.failed) != 1 || len(store.failed[0]) != 2 {
		t.Fatalf("failed = %v, want the failing group of 2", store.failed)
	}
	if want := now.Add(5 * time.Minute); !store.next.Equal(want) { // 2nd failure of the group: 5 min
		t.Errorf("next attempt = %v, want %v", store.next, want)
	}
}

func TestSweepWithoutSMTPDoesNothing(t *testing.T) {
	store := &sweepStore{items: []QueuedEmail{{ID: 1, Email: "a@x.pe"}}}
	m := &fakeMailer{off: true}
	w := NewWorker(store, m, &fakePusher{}, slog.New(slog.NewTextHandler(io.Discard, nil)), WorkerOptions{})
	w.SweepEmails(context.Background())
	if len(m.msgs) != 0 || len(store.sent) != 0 || len(store.failed) != 0 {
		t.Fatal("nothing should be sent or marked without SMTP")
	}
}
