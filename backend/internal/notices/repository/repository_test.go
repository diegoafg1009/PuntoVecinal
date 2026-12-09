package repository

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/notices"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/config"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/database"
)

// Database tests: skipped unless TEST_DATABASE_URL points at a migrated
// database. Each test creates its own users and reports and removes them.

type fixture struct {
	t     *testing.T
	pool  *pgxpool.Pool
	repo  *PgRepository
	users []uuid.UUID
	rep   []uuid.UUID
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
		ctx := context.Background()
		_, _ = pool.Exec(ctx, `delete from public.report_events where report_id = any($1)`, f.rep)
		_, _ = pool.Exec(ctx, `delete from public.reports where id = any($1)`, f.rep)
		_, _ = pool.Exec(ctx, `delete from auth.users where id = any($1)`, f.users)
		pool.Close()
	})
	// Events left by other tests must not leak into this one.
	f.exec(`update public.report_events set processed_at = now() where processed_at is null`)
	return f
}

func (f *fixture) exec(sql string, args ...any) {
	f.t.Helper()
	if _, err := f.pool.Exec(context.Background(), sql, args...); err != nil {
		f.t.Fatalf("%s: %v", sql, err)
	}
}

func (f *fixture) user(account bool) uuid.UUID {
	id := uuid.New()
	f.users = append(f.users, id)
	email := id.String() + "@example.com"
	f.exec(`insert into auth.users (id, instance_id, aud, role, is_anonymous, email, email_confirmed_at)
	        values ($1, '00000000-0000-0000-0000-000000000000', 'authenticated', 'authenticated', $2, $3, now())`,
		id, !account, email)
	return id
}

// report inserts a report at (lat, lon) and returns its id.
func (f *fixture) report(author uuid.UUID, lat, lon float64) uuid.UUID {
	id := uuid.New()
	f.rep = append(f.rep, id)
	f.exec(`insert into public.reports (id, author_id, category_slug, title, location)
	        select $1, $2, slug, 'Poste sin luz', st_setsrid(st_makepoint($4, $3), 4326)::geography from public.categories limit 1`,
		id, author, lat, lon)
	return id
}

func (f *fixture) aporte(report, author uuid.UUID) {
	f.exec(`insert into public.report_contributions (report_id, author_id, author_name, text) values ($1, $2, 'Rosa', 'más info')`, report, author)
}

func (f *fixture) comment(report, author uuid.UUID) {
	f.exec(`insert into public.report_comments (report_id, author_id, text) values ($1, $2, 'hola')`, report, author)
}

func (f *fixture) fanOut(email bool) []uuid.UUID {
	f.t.Helper()
	_, ids, err := f.repo.FanOut(context.Background(), 100, email)
	if err != nil {
		f.t.Fatal(err)
	}
	return ids
}

func (f *fixture) count(sql string, args ...any) int {
	f.t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func TestAporteNotifiesFollowingAccountsExceptActor(t *testing.T) {
	f := newFixture(t)
	author, joiner, guest, unfollower := f.user(true), f.user(true), f.user(false), f.user(true)
	r := f.report(author, -11.95, -77.06)
	f.aporte(r, joiner) // joiner follows
	f.aporte(r, guest)  // a guest follows
	f.aporte(r, unfollower)
	f.exec(`delete from public.report_follows where report_id=$1 and user_id=$2`, r, unfollower)
	f.fanOut(false) // drain published/aporte setup events
	f.exec(`delete from public.notices where report_id=$1`, r)

	f.aporte(r, joiner)
	f.fanOut(false)
	for who, want := range map[uuid.UUID]int{author: 1, joiner: 0, guest: 0, unfollower: 0} {
		if got := f.count(`select count(*) from public.notices where report_id=$1 and user_id=$2 and kind='aporte'`, r, who); got != want {
			t.Errorf("notices for %v = %d, want %d", who, got, want)
		}
	}
}

func TestStatusChangeNotifiesWithNewStatus(t *testing.T) {
	f := newFixture(t)
	author := f.user(true)
	r := f.report(author, -11.95, -77.06)
	f.fanOut(false)
	f.exec(`update public.reports set status='derivado' where id=$1`, r)
	f.fanOut(false)
	if got := f.count(`select count(*) from public.notices where user_id=$1 and kind='status' and status='derivado'`, author); got != 1 {
		t.Fatalf("status notices = %d, want 1", got)
	}
}

func TestCommentsGroupUntilRead(t *testing.T) {
	f := newFixture(t)
	author, c1, c2 := f.user(true), f.user(true), f.user(true)
	r := f.report(author, -11.95, -77.06)
	f.fanOut(false)
	f.comment(r, c1)
	f.comment(r, c2)
	f.comment(r, c1)
	f.fanOut(false)
	if got := f.count(`select count from public.notices where user_id=$1 and kind='comments' and read_at is null`, author); got != 3 {
		t.Fatalf("grouped count = %d, want 3", got)
	}
	f.exec(`update public.notices set read_at=now() where user_id=$1 and kind='comments'`, author)
	f.comment(r, c2)
	f.fanOut(false)
	if got := f.count(`select count(*) from public.notices where user_id=$1 and kind='comments'`, author); got != 2 {
		t.Fatalf("comment notices = %d, want 2 (read one + new one)", got)
	}
	if got := f.count(`select count from public.notices where user_id=$1 and kind='comments' and read_at is null`, author); got != 1 {
		t.Fatalf("new notice count = %d, want 1", got)
	}
}

func TestSupportNotifiesOnlyAuthorWithAffectedCount(t *testing.T) {
	f := newFixture(t)
	author, follower, s1, s2 := f.user(true), f.user(true), f.user(true), f.user(true)
	r := f.report(author, -11.95, -77.06)
	f.aporte(r, follower)
	f.fanOut(false)
	f.exec(`delete from public.notices where report_id=$1`, r)
	for _, s := range []uuid.UUID{s1, s2} {
		f.exec(`insert into public.report_supports (report_id, user_id) values ($1,$2)`, r, s)
	}
	f.fanOut(false)
	if got := f.count(`select count from public.notices where user_id=$1 and kind='support'`, author); got != 3 {
		t.Fatalf("affected count = %d, want 3", got)
	}
	if got := f.count(`select count(*) from public.notices where user_id=$1 and kind='support'`, follower); got != 0 {
		t.Fatalf("other followers got %d support notices, want 0", got)
	}
}

func TestNearbyRespectsRadiusAndSetting(t *testing.T) {
	f := newFixture(t)
	author, near, far := f.user(true), f.user(true), f.user(true)
	// ~200 m east of the report at -11.95,-77.06 is about 0.00184 degrees of longitude.
	f.exec(`update public.notification_settings set zone = st_setsrid(st_makepoint(-77.06184, -11.95),4326)::geography where user_id=$1`, near)
	f.exec(`update public.notification_settings set zone = st_setsrid(st_makepoint(-77.0554, -11.95),4326)::geography where user_id=$1`, far) // ~500 m
	f.report(author, -11.95, -77.06)
	f.fanOut(false)
	if got := f.count(`select count(*) from public.notices where user_id=$1 and kind='nearby'`, near); got != 1 {
		t.Errorf("200 m notices = %d, want 1", got)
	}
	if got := f.count(`select count(*) from public.notices where user_id=$1 and kind='nearby'`, far); got != 0 {
		t.Errorf("500 m notices = %d, want 0", got)
	}
}

func TestNearbyKeepsDistanceAndListCarriesCategoryAndMine(t *testing.T) {
	f := newFixture(t)
	author, near := f.user(true), f.user(true)
	f.exec(`update public.notification_settings set zone = st_setsrid(st_makepoint(-77.06184, -11.95),4326)::geography where user_id=$1`, near)
	r := f.report(author, -11.95, -77.06)
	f.fanOut(false)

	var d int
	if err := f.pool.QueryRow(context.Background(), `select distance_m from public.notices where user_id=$1 and kind='nearby'`, near).Scan(&d); err != nil {
		t.Fatal(err)
	}
	if d < 180 || d > 220 {
		t.Fatalf("distance_m = %d, want about 200", d)
	}
	// Moving the zone does not change a notice already created.
	f.exec(`update public.notification_settings set zone = st_setsrid(st_makepoint(-77.0601, -11.95),4326)::geography where user_id=$1`, near)
	var after int
	if err := f.pool.QueryRow(context.Background(), `select distance_m from public.notices where user_id=$1 and kind='nearby'`, near).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != d {
		t.Fatalf("distance_m changed from %d to %d", d, after)
	}

	got, err := f.repo.ListNotices(context.Background(), near, notices.ListParams{Limit: 10})
	if err != nil || len(got) != 1 {
		t.Fatalf("list = %v, %v", got, err)
	}
	if got[0].DistanceM == nil || *got[0].DistanceM != d || got[0].ReportCategory == "" || got[0].ReportMine || got[0].ReportID != r {
		t.Fatalf("notice = %+v", got[0])
	}
	// The author's own notices say the report is theirs.
	f.aporte(r, near)
	f.fanOut(false)
	mine, err := f.repo.ListNotices(context.Background(), author, notices.ListParams{Limit: 10})
	if err != nil || len(mine) != 1 || !mine[0].ReportMine || mine[0].DistanceM != nil {
		t.Fatalf("author notices = %+v, %v", mine, err)
	}
}

func TestTwoWorkersNeverProcessAnEventTwice(t *testing.T) {
	f := newFixture(t)
	author, joiner := f.user(true), f.user(true)
	r := f.report(author, -11.95, -77.06)
	f.aporte(r, joiner)
	f.fanOut(false)
	f.exec(`delete from public.notices where report_id=$1`, r)
	for i := 0; i < 20; i++ {
		f.aporte(r, joiner)
	}
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _ = f.repo.FanOut(context.Background(), 5, false)
		}()
	}
	wg.Wait()
	f.fanOut(false)
	if got := f.count(`select count(*) from public.notices where user_id=$1 and kind='aporte'`, author); got != 20 {
		t.Fatalf("aporte notices = %d, want exactly 20", got)
	}
}

func TestEmailGroupingBackoffAndOptOut(t *testing.T) {
	f := newFixture(t)
	author, joiner, off := f.user(true), f.user(true), f.user(true)
	f.exec(`update public.notification_settings set email_enabled=false where user_id=$1`, off)
	r := f.report(author, -11.95, -77.06)
	f.aporte(r, off)
	f.fanOut(true)
	f.exec(`delete from public.email_queue`)
	for i := 0; i < 3; i++ {
		f.aporte(r, joiner)
	}
	f.fanOut(true)
	if got := f.count(`select count(*) from public.email_queue where user_id=$1`, off); got != 0 {
		t.Fatalf("emails queued for a neighbor with emails off = %d", got)
	}
	if got := f.count(`select count(*) from public.email_queue where user_id=$1`, author); got != 3 {
		t.Fatalf("queued = %d, want 3", got)
	}
	f.exec(`update public.email_queue set created_at = now() - interval '3 minutes'`)
	claim := func(at time.Time) int {
		items, err := f.repo.ClaimEmailsForTest(at)
		if err != nil {
			t.Fatal(err)
		}
		return len(items)
	}
	now := time.Now()
	if got := claim(now); got != 0 {
		t.Fatalf("claimed %d items before 5 quiet minutes", got)
	}
	if got := claim(now.Add(3 * time.Minute)); got != 3 {
		t.Fatalf("claimed %d after the quiet period, want one email of 3 items", got)
	}
	if got := claim(now.Add(3 * time.Minute)); got != 0 {
		t.Fatalf("claimed %d again while leased, want 0", got)
	}
}
