package repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/auth"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/config"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/database"
	reportsrepo "github.com/diegoafg1009/PuntoVecinal/backend/internal/reports/repository"
)

// These tests run against a real, migrated database (`make db-reset`) and are
// skipped unless TEST_DATABASE_URL points at one:
//
//	TEST_DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres go test ./internal/auth/...
//
// Each test creates its own users and rows, and removes them when it ends.

type fixture struct {
	t     *testing.T
	pool  *pgxpool.Pool
	repo  *PgRepository
	users []uuid.UUID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := database.NewPool(context.Background(), config.Database{URL: url})
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{t: t, pool: pool, repo: NewPgRepository(pool)}
	t.Cleanup(func() {
		for _, sql := range []string{
			`delete from public.report_comments where author_id = any($1)`,
			`delete from public.report_contributions where author_id = any($1)`,
			`delete from public.report_supports where user_id = any($1)`,
			`delete from public.reports where author_id = any($1)`,
			`delete from auth.users where id = any($1)`,
		} {
			f.exec(sql, f.users)
		}
		pool.Close()
	})
	return f
}

func (f *fixture) exec(sql string, args ...any) {
	f.t.Helper()
	if _, err := f.pool.Exec(context.Background(), sql, args...); err != nil {
		f.t.Fatalf("%s: %v", sql, err)
	}
}

func (f *fixture) count(sql string, args ...any) int {
	f.t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		f.t.Fatalf("%s: %v", sql, err)
	}
	return n
}

func (f *fixture) user(anonymous bool) uuid.UUID {
	f.t.Helper()
	id := uuid.New()
	f.exec(`insert into auth.users (id, is_anonymous) values ($1, $2)`, id, anonymous)
	f.users = append(f.users, id)
	return id
}

func (f *fixture) report(author uuid.UUID, supporters ...uuid.UUID) uuid.UUID {
	f.t.Helper()
	id := uuid.New()
	f.exec(`insert into public.reports (id, author_id, category_slug, title, location)
		values ($1, $2, 'limpieza', 'Basura',
			extensions.st_setsrid(extensions.st_makepoint(-77.05, -11.93), 4326)::extensions.geography)`,
		id, author)
	for _, s := range supporters {
		f.exec(`insert into public.report_supports (report_id, user_id) values ($1, $2)`, id, s)
	}
	return id
}

func (f *fixture) contribution(report, author uuid.UUID) uuid.UUID {
	f.t.Helper()
	id := uuid.New()
	f.exec(`insert into public.report_contributions (id, report_id, author_id, text) values ($1, $2, $3, 'Sigue igual')`,
		id, report, author)
	return id
}

func (f *fixture) comment(report, author uuid.UUID, name string) uuid.UUID {
	f.t.Helper()
	id := uuid.New()
	f.exec(`insert into public.report_comments (id, report_id, author_id, author_name, text) values ($1, $2, $3, nullif($4, ''), 'Yo también lo vi')`,
		id, report, author, name)
	return id
}

// ticket issues a ticket for user and returns its hash.
func (f *fixture) ticket(user uuid.UUID) []byte {
	f.t.Helper()
	sum := sha256.Sum256([]byte(uuid.NewString()))
	if _, err := f.repo.CreateTransfer(context.Background(), sum[:], user); err != nil {
		f.t.Fatal(err)
	}
	return sum[:]
}

func (f *fixture) authorOf(table string, id uuid.UUID) uuid.UUID {
	f.t.Helper()
	var author uuid.UUID
	err := f.pool.QueryRow(context.Background(), `select author_id from public.`+table+` where id = $1`, id).Scan(&author)
	if err != nil {
		f.t.Fatal(err)
	}
	return author
}

func (f *fixture) supporters(report, user uuid.UUID) int {
	f.t.Helper()
	return f.count(`select count(*) from public.report_supports where report_id = $1 and user_id = $2`, report, user)
}

// expect checks how a report counts its affected neighbors and how it relates
// to caller.
func (f *fixture) expect(report, caller uuid.UUID, affected int, isAuthor, supported bool) {
	f.t.Helper()
	got, err := reportsrepo.NewPgRepository(f.pool).Get(context.Background(), report, caller)
	if err != nil {
		f.t.Fatal(err)
	}
	if got.AffectedCount != affected || got.IsAuthor != isAuthor || got.Supported != supported {
		f.t.Errorf("report %s: affected=%d author=%v supported=%v, want %d, %v, %v",
			report, got.AffectedCount, got.IsAuthor, got.Supported, affected, isAuthor, supported)
	}
}

func TestClaimTransferMovesGuestActivity(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a, b := f.user(true), f.user(false)
	c, d, e := f.user(true), f.user(true), f.user(true)

	guestReport := f.report(a, b, d)       // affects 3
	accountReport := f.report(b, a)        // affects 2
	bothSupport := f.report(c, a, b, d, e) // affects 5
	aporte := f.contribution(accountReport, a)
	anonymous := f.comment(accountReport, a, "")
	named := f.comment(guestReport, a, "Rosa")
	others := f.comment(guestReport, c, "")

	if err := f.repo.ClaimTransfer(ctx, f.ticket(a), b); err != nil {
		t.Fatal(err)
	}

	if got := f.authorOf("reports", guestReport); got != b {
		t.Errorf("guest report author = %s, want the account", got)
	}
	if n := f.supporters(guestReport, b); n != 0 {
		t.Errorf("account still supports its own report")
	}
	f.expect(guestReport, b, 2, true, false)

	if n := f.supporters(accountReport, a) + f.supporters(accountReport, b); n != 0 {
		t.Errorf("support rows left on the account's report: %d", n)
	}
	f.expect(accountReport, b, 1, true, false)

	if f.supporters(bothSupport, a) != 0 || f.supporters(bothSupport, b) != 1 {
		t.Errorf("report both supported: want exactly the account's row")
	}
	f.expect(bothSupport, b, 4, false, true)

	if got := f.authorOf("report_contributions", aporte); got != b {
		t.Errorf("aporte author = %s, want the account", got)
	}
	for name, id := range map[string]uuid.UUID{"anonymous comment": anonymous, "named comment": named} {
		if got := f.authorOf("report_comments", id); got != b {
			t.Errorf("%s author = %s, want the account", name, got)
		}
	}
	if got := f.authorOf("report_comments", others); got != c {
		t.Errorf("another neighbor's comment author = %s, want it untouched", got)
	}
	// The public author name stays as it was.
	if n := f.count(`select count(*) from public.report_comments where id = $1 and author_name = 'Rosa'`, named); n != 1 {
		t.Error("the comment lost its author name")
	}
	if n := f.count(`select count(*) from public.report_comments where id = $1 and author_name is null`, anonymous); n != 1 {
		t.Error("the anonymous comment got a name")
	}
}

func TestClaimTransferMovesSupportAndKeepsAuthorName(t *testing.T) {
	f := newFixture(t)
	a, b, c := f.user(true), f.user(false), f.user(true)
	report := f.report(c, a)
	own := f.report(a)
	f.exec(`update public.reports set author_name = 'Rosa' where id = $1`, own)

	if err := f.repo.ClaimTransfer(context.Background(), f.ticket(a), b); err != nil {
		t.Fatal(err)
	}

	f.expect(report, b, 2, false, true)
	if n := f.count(`select count(*) from public.reports where id = $1 and author_name = 'Rosa'`, own); n != 1 {
		t.Error("public author name changed")
	}
}

func TestClaimTransferOfOwnTicketChangesNothing(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a, c := f.user(false), f.user(true)
	own := f.report(a)
	supported := f.report(c, a)
	hash := f.ticket(a)

	if err := f.repo.ClaimTransfer(ctx, hash, a); err != nil {
		t.Fatal(err)
	}

	f.expect(own, a, 1, true, false)
	f.expect(supported, a, 2, false, true)
	if err := f.repo.ClaimTransfer(ctx, hash, a); !errors.Is(err, auth.ErrTransferNotFound) {
		t.Errorf("second claim: err = %v, want ErrTransferNotFound", err)
	}
}

func TestCreateTransferExpiresInOneHourOfDatabaseTime(t *testing.T) {
	f := newFixture(t)
	a := f.user(true)
	sum := sha256.Sum256([]byte(uuid.NewString()))

	expiresAt, err := f.repo.CreateTransfer(context.Background(), sum[:], a)
	if err != nil {
		t.Fatal(err)
	}
	var now time.Time
	if err := f.pool.QueryRow(context.Background(), `select now()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	if diff := expiresAt.Sub(now.Add(time.Hour)).Abs(); diff > time.Second {
		t.Errorf("expiry is %v away from one hour after now()", diff)
	}
}

func TestCreateTransferRemovesLongExpiredTickets(t *testing.T) {
	f := newFixture(t)
	// Tickets of other guests: a guest's own earlier tickets are always replaced.
	a, x, y := f.user(true), f.user(true), f.user(true)
	old, recent := f.ticket(x), f.ticket(y)
	f.exec(`update public.guest_transfers set expires_at = now() - interval '25 hours' where token_hash = $1`, old)
	f.exec(`update public.guest_transfers set expires_at = now() - interval '23 hours' where token_hash = $1`, recent)

	f.ticket(a)

	if n := f.count(`select count(*) from public.guest_transfers where token_hash = $1`, old); n != 0 {
		t.Error("ticket expired over a day ago was kept")
	}
	if n := f.count(`select count(*) from public.guest_transfers where token_hash = $1`, recent); n != 1 {
		t.Error("ticket expired under a day ago was removed")
	}
}

func TestClaimTransferRejectsUnusableTickets(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a, b := f.user(true), f.user(false)
	report := f.report(a)

	unknown := sha256.Sum256([]byte(uuid.NewString()))
	if err := f.repo.ClaimTransfer(ctx, unknown[:], b); !errors.Is(err, auth.ErrTransferNotFound) {
		t.Errorf("unknown: err = %v", err)
	}

	expired := f.ticket(a)
	f.exec(`update public.guest_transfers set expires_at = now() - interval '1 second' where token_hash = $1`, expired)
	if err := f.repo.ClaimTransfer(ctx, expired, b); !errors.Is(err, auth.ErrTransferNotFound) {
		t.Errorf("expired: err = %v", err)
	}
	if got := f.authorOf("reports", report); got != a {
		t.Fatal("an expired ticket moved the report")
	}

	live := f.ticket(a)
	f.exec(`update public.guest_transfers set expires_at = now() + interval '1 minute' where token_hash = $1`, live)
	if err := f.repo.ClaimTransfer(ctx, live, b); err != nil {
		t.Fatalf("ticket with a minute left: %v", err)
	}

	// Used once: a second claim moves nothing, even of newer activity.
	later := f.report(a)
	if err := f.repo.ClaimTransfer(ctx, live, b); !errors.Is(err, auth.ErrTransferNotFound) {
		t.Errorf("used: err = %v", err)
	}
	if got := f.authorOf("reports", later); got != a {
		t.Error("a used ticket moved a report")
	}
}

func TestClaimTransferSimultaneously(t *testing.T) {
	f := newFixture(t)
	a, b := f.user(true), f.user(false)
	f.report(a)
	hash := f.ticket(a)

	errs := make([]error, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = f.repo.ClaimTransfer(context.Background(), hash, b)
		}()
	}
	close(start)
	wg.Wait()

	succeeded, notFound := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, auth.ErrTransferNotFound):
			notFound++
		}
	}
	if succeeded != 1 || notFound != 1 {
		t.Errorf("errors = %v, want exactly one success and one ErrTransferNotFound", errs)
	}
}

func TestClaimTransferRollsBackOnFailure(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a, b, c := f.user(true), f.user(false), f.user(true)
	own := f.report(a, b)
	both := f.report(c, a, b)
	aporte := f.contribution(both, a)
	hash := f.ticket(a)

	// Make the last statement of the move, the aportes, fail for this guest.
	f.exec(`create function public.test_fail_guest_move() returns trigger language plpgsql as
		$$ begin raise exception 'forced failure'; end $$`)
	t.Cleanup(func() { f.exec(`drop function public.test_fail_guest_move() cascade`) })
	f.exec(`create trigger test_fail_guest_move before update on public.report_contributions
		for each row when (old.author_id = '` + a.String() + `') execute function public.test_fail_guest_move()`)

	if err := f.repo.ClaimTransfer(ctx, hash, b); err == nil {
		t.Fatal("claim succeeded despite the forced failure")
	}

	f.expect(own, a, 2, true, false)
	f.expect(own, b, 2, false, true)
	f.expect(both, a, 3, false, true)
	f.expect(both, b, 3, false, true)
	if got := f.authorOf("report_contributions", aporte); got != a {
		t.Error("the aporte moved")
	}
	if n := f.count(`select count(*) from public.guest_transfers where token_hash = $1 and used_at is null`, hash); n != 1 {
		t.Error("the ticket was marked used")
	}

	f.exec(`drop trigger test_fail_guest_move on public.report_contributions`)
	if err := f.repo.ClaimTransfer(ctx, hash, b); err != nil {
		t.Fatalf("claiming again: %v", err)
	}
}

func TestClaimTransferRollsBackWhenMovingCommentsFails(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a, b := f.user(true), f.user(false)
	report := f.report(a)
	aporte := f.contribution(report, a)
	comment := f.comment(report, a, "")
	hash := f.ticket(a)

	// Comments are the last statement of the move: everything before it must
	// be undone.
	f.exec(`create function public.test_fail_guest_comments() returns trigger language plpgsql as
		$$ begin raise exception 'forced failure'; end $$`)
	t.Cleanup(func() { f.exec(`drop function public.test_fail_guest_comments() cascade`) })
	f.exec(`create trigger test_fail_guest_comments before update on public.report_comments
		for each row when (old.author_id = '` + a.String() + `') execute function public.test_fail_guest_comments()`)

	if err := f.repo.ClaimTransfer(ctx, hash, b); err == nil {
		t.Fatal("claim succeeded despite the forced failure")
	}

	if got := f.authorOf("reports", report); got != a {
		t.Error("the report moved")
	}
	if got := f.authorOf("report_contributions", aporte); got != a {
		t.Error("the aporte moved")
	}
	if got := f.authorOf("report_comments", comment); got != a {
		t.Error("the comment moved")
	}
	if n := f.count(`select count(*) from public.guest_transfers where token_hash = $1 and used_at is null`, hash); n != 1 {
		t.Error("the ticket was marked used")
	}

	f.exec(`drop trigger test_fail_guest_comments on public.report_comments`)
	if err := f.repo.ClaimTransfer(ctx, hash, b); err != nil {
		t.Fatalf("claiming again: %v", err)
	}
	if got := f.authorOf("report_comments", comment); got != b {
		t.Error("the comment did not move on the second claim")
	}
}

func TestCreateTransferReplacesEarlierUnusedTicket(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a, b := f.user(true), f.user(false)
	report := f.report(a)

	first := f.ticket(a)
	second := f.ticket(a)
	if n := f.count(`select count(*) from public.guest_transfers where user_id = $1`, a); n != 1 {
		t.Errorf("tickets of the guest = %d, want 1", n)
	}
	if err := f.repo.ClaimTransfer(ctx, first, b); !errors.Is(err, auth.ErrTransferNotFound) {
		t.Errorf("earlier ticket: err = %v", err)
	}
	if err := f.repo.ClaimTransfer(ctx, second, b); err != nil {
		t.Fatalf("latest ticket: %v", err)
	}
	if got := f.authorOf("reports", report); got != b {
		t.Error("the report did not move")
	}
}

func TestClaimTransferDropsSupportAddedDuringMove(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a, b := f.user(true), f.user(false)
	report := f.report(a)
	hash := f.ticket(a)

	// The account supports the guest's report while the move runs, as from
	// another tab: the row appears right before the report changes author.
	f.exec(`create function public.test_support_during_move() returns trigger language plpgsql as
		$$ begin
			insert into public.report_supports (report_id, user_id) values (old.id, '` + b.String() + `');
			return new;
		end $$`)
	t.Cleanup(func() { f.exec(`drop function public.test_support_during_move() cascade`) })
	f.exec(`create trigger test_support_during_move before update on public.reports
		for each row when (old.author_id = '` + a.String() + `') execute function public.test_support_during_move()`)

	if err := f.repo.ClaimTransfer(ctx, hash, b); err != nil {
		t.Fatal(err)
	}
	if n := f.supporters(report, b); n != 0 {
		t.Errorf("the author keeps %d support rows on its own report", n)
	}
	f.expect(report, b, 1, true, false)
}

func TestClaimTransferMovesFollowsWithoutDuplicates(t *testing.T) {
	f := newFixture(t)
	guest, account, other := f.user(true), f.user(false), f.user(true)
	onlyGuest := f.report(other, guest) // the guest follows it by supporting
	both := f.report(other, guest, account)

	if err := f.repo.ClaimTransfer(context.Background(), f.ticket(guest), account); err != nil {
		t.Fatal(err)
	}
	if n := f.count(`select count(*) from public.report_follows where user_id = $1`, guest); n != 0 {
		t.Errorf("guest still has %d follows", n)
	}
	if n := f.count(`select count(*) from public.report_follows where user_id = $1 and report_id = any($2)`, account, []uuid.UUID{onlyGuest, both}); n != 2 {
		t.Errorf("account follows %d of the two reports, want 2 without duplicates", n)
	}
}
