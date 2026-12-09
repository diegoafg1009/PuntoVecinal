package notices

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

var testSecret = []byte("test-secret")

func newService(f *fakeRepo) *Service {
	return NewService(f, Options{WebPushKey: "vapid-public", UnsubscribeSecret: testSecret})
}

func TestFollowAndUnfollow(t *testing.T) {
	f := newFakeRepo()
	s := newService(f)
	// A guest follows too: follows are kept and move to the account later.
	ctx := as(userA, true)

	if err := s.Follow(ctx, reportX.String()); err != nil {
		t.Fatal(err)
	}
	if err := s.Follow(ctx, reportX.String()); err != nil {
		t.Fatalf("following twice: %v", err)
	}
	if !f.follows[[2]uuid.UUID{reportX, userA}] {
		t.Fatal("the caller should follow the report")
	}
	if err := s.Unfollow(ctx, reportX.String()); err != nil {
		t.Fatal(err)
	}
	if f.follows[[2]uuid.UUID{reportX, userA}] {
		t.Fatal("the caller should not follow the report")
	}
}

func TestFollowUnknownOrMalformedReportIsNotFound(t *testing.T) {
	s := newService(newFakeRepo())
	for _, id := range []string{uuid.NewString(), "not-a-uuid"} {
		if err := s.Follow(as(userA, false), id); !errors.Is(err, ErrNotFound) {
			t.Errorf("Follow(%q) = %v, want ErrNotFound", id, err)
		}
		if err := s.Unfollow(as(userA, false), id); !errors.Is(err, ErrNotFound) {
			t.Errorf("Unfollow(%q) = %v, want ErrNotFound", id, err)
		}
	}
}

func TestWithoutCallerEveryOperationFails(t *testing.T) {
	s := newService(newFakeRepo())
	ctx := context.Background()
	if err := s.Follow(ctx, reportX.String()); !errors.Is(err, ErrNoCaller) {
		t.Errorf("Follow = %v", err)
	}
	if _, err := s.ListNotices(ctx, ListNoticesInput{}); !errors.Is(err, ErrNoCaller) {
		t.Errorf("ListNotices = %v", err)
	}
	if _, err := s.GetSettings(ctx); !errors.Is(err, ErrNoCaller) {
		t.Errorf("GetSettings = %v", err)
	}
}

func TestGuestCannotUseAccountOperations(t *testing.T) {
	s := newService(newFakeRepo())
	ctx := as(userA, true)
	yes := true
	checks := map[string]error{
		"ListNotices":    second(s.ListNotices(ctx, ListNoticesInput{})),
		"MarkNoticeRead": s.MarkNoticeRead(ctx, uuid.NewString()),
		"GetSettings":    second(s.GetSettings(ctx)),
		"UpdateSettings": second(s.UpdateSettings(ctx, SettingsUpdateDTO{EmailEnabled: &yes})),
		"SetZone":        s.SetZone(ctx, LocationDTO{Latitude: -12, Longitude: -77}),
		"ClearZone":      s.ClearZone(ctx),
		"AddPush":        s.AddPushSubscription(ctx, PushSubscriptionDTO{Endpoint: "https://push.example/1", P256dh: "k", Auth: "a"}),
		"RemovePush":     s.RemovePushSubscription(ctx, "https://push.example/1"),
	}
	for name, err := range checks {
		if !errors.Is(err, ErrAccountRequired) {
			t.Errorf("%s as a guest = %v, want ErrAccountRequired", name, err)
		}
	}
}

func second[T any](_ T, err error) error { return err }

func TestListNoticesReturnsOnlyOwnNewestFirstWithUnreadCount(t *testing.T) {
	f := newFakeRepo()
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	old := addNotice(f, userA, now.Add(-time.Hour), true)
	recent := addNotice(f, userA, now, false)
	addNotice(f, userB, now.Add(time.Minute), false) // someone else's
	s := newService(f)

	page, err := s.ListNotices(as(userA, false), ListNoticesInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.Items[0].ID != recent || page.Items[1].ID != old {
		t.Fatalf("items = %+v, want the recent one then the old one, only A's", page.Items)
	}
	if page.UnreadCount != 1 || page.NextCursor != "" {
		t.Fatalf("unread = %d, next = %q", page.UnreadCount, page.NextCursor)
	}
}

func TestListNoticesPaginatesWithCursor(t *testing.T) {
	f := newFakeRepo()
	base := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		addNotice(f, userA, base.Add(time.Duration(i)*time.Minute), false)
	}
	s := newService(f)
	ctx := as(userA, false)

	first, err := s.ListNotices(ctx, ListNoticesInput{Limit: 2})
	if err != nil || len(first.Items) != 2 || first.NextCursor == "" {
		t.Fatalf("first page = %+v (%v)", first, err)
	}
	second, err := s.ListNotices(ctx, ListNoticesInput{Limit: 2, Cursor: first.NextCursor})
	if err != nil || len(second.Items) != 2 || second.NextCursor == "" {
		t.Fatalf("second page = %+v (%v)", second, err)
	}
	third, err := s.ListNotices(ctx, ListNoticesInput{Limit: 2, Cursor: second.NextCursor})
	if err != nil || len(third.Items) != 1 || third.NextCursor != "" {
		t.Fatalf("third page = %+v (%v)", third, err)
	}
	seen := map[uuid.UUID]bool{}
	for _, p := range []NoticePageDTO{first, second, third} {
		for _, n := range p.Items {
			if seen[n.ID] {
				t.Fatalf("notice %s appears twice", n.ID)
			}
			seen[n.ID] = true
		}
	}
	if len(seen) != 5 {
		t.Fatalf("saw %d notices, want 5", len(seen))
	}
}

func TestListNoticesRejectsBadInput(t *testing.T) {
	s := newService(newFakeRepo())
	ctx := as(userA, false)
	if _, err := s.ListNotices(ctx, ListNoticesInput{Cursor: "garbage"}); !errors.Is(err, ErrInvalidCursor) {
		t.Errorf("bad cursor = %v", err)
	}
	for _, limit := range []int{-1, 51} {
		if _, err := s.ListNotices(ctx, ListNoticesInput{Limit: limit}); !errors.Is(err, ErrInvalidLimit) {
			t.Errorf("limit %d = %v", limit, err)
		}
	}
}

func TestMarkNoticeReadOnlyOwn(t *testing.T) {
	f := newFakeRepo()
	mine := addNotice(f, userA, time.Now(), false)
	theirs := addNotice(f, userB, time.Now(), false)
	s := newService(f)
	ctx := as(userA, false)

	if err := s.MarkNoticeRead(ctx, mine.String()); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkNoticeRead(ctx, mine.String()); err != nil {
		t.Fatalf("marking a read notice again: %v", err)
	}
	if err := s.MarkNoticeRead(ctx, theirs.String()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another neighbor's notice = %v, want ErrNotFound", err)
	}
	for _, n := range f.notices {
		if n.ID == theirs && n.Read {
			t.Fatal("the other neighbor's notice must stay unread")
		}
	}
	if err := s.MarkNoticeRead(ctx, "not-a-uuid"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("malformed id = %v, want ErrNotFound", err)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	s := newService(newFakeRepo())
	ctx := as(userA, false)

	st, err := s.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !st.EmailEnabled || !st.NearbyEnabled || st.WebPushEnabled || st.WebPushAsked || st.Zone != nil {
		t.Fatalf("defaults = %+v", st)
	}
	if st.WebPushKey != "vapid-public" {
		t.Fatalf("WebPushKey = %q", st.WebPushKey)
	}

	off, on := false, true
	st, err = s.UpdateSettings(ctx, SettingsUpdateDTO{EmailEnabled: &off, WebPushAsked: &on})
	if err != nil {
		t.Fatal(err)
	}
	if st.EmailEnabled || !st.WebPushAsked || !st.NearbyEnabled {
		t.Fatalf("after update = %+v: only the given settings change", st)
	}
}

func TestUpdateSettingsNeedsAtLeastOneField(t *testing.T) {
	s := newService(newFakeRepo())
	if _, err := s.UpdateSettings(as(userA, false), SettingsUpdateDTO{}); !errors.Is(err, ErrNothingToUpdate) {
		t.Fatalf("err = %v, want ErrNothingToUpdate", err)
	}
}

func TestAccountWithoutSettingsRowCannotUseSettings(t *testing.T) {
	f := newFakeRepo()
	delete(f.accounts, userA)
	s := newService(f)
	if _, err := s.GetSettings(as(userA, false)); !errors.Is(err, ErrAccountRequired) {
		t.Fatalf("err = %v, want ErrAccountRequired", err)
	}
}

func TestZone(t *testing.T) {
	f := newFakeRepo()
	s := newService(f)
	ctx := as(userA, false)

	if err := s.SetZone(ctx, LocationDTO{Latitude: -11.95, Longitude: -77.06}); err != nil {
		t.Fatal(err)
	}
	st, _ := s.GetSettings(ctx)
	if st.Zone == nil || st.Zone.Latitude != -11.95 || st.Zone.Longitude != -77.06 {
		t.Fatalf("zone = %+v", st.Zone)
	}
	if err := s.ClearZone(ctx); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.GetSettings(ctx); st.Zone != nil {
		t.Fatalf("zone = %+v, want none", st.Zone)
	}
}

func TestZoneRangesAreValidated(t *testing.T) {
	s := newService(newFakeRepo())
	nan := func() float64 { var z float64; return z / z }()
	for _, loc := range []LocationDTO{
		{Latitude: 91, Longitude: 0},
		{Latitude: -91, Longitude: 0},
		{Latitude: 0, Longitude: 181},
		{Latitude: 0, Longitude: -181},
		{Latitude: nan, Longitude: 0},
	} {
		if err := s.SetZone(as(userA, false), loc); !errors.Is(err, ErrInvalidLocation) {
			t.Errorf("SetZone(%+v) = %v, want ErrInvalidLocation", loc, err)
		}
	}
	for _, loc := range []LocationDTO{{Latitude: 90, Longitude: 180}, {Latitude: -90, Longitude: -180}} {
		if err := s.SetZone(as(userA, false), loc); err != nil {
			t.Errorf("SetZone(%+v) = %v, want the edges to be valid", loc, err)
		}
	}
}

func TestPushSubscriptionValidation(t *testing.T) {
	f := newFakeRepo()
	s := newService(f)
	ctx := as(userA, false)
	valid := PushSubscriptionDTO{Endpoint: "https://fcm.example/send/abc", P256dh: "key", Auth: "auth"}

	if err := s.AddPushSubscription(ctx, valid); err != nil {
		t.Fatal(err)
	}
	if f.subs[valid.Endpoint] != userA {
		t.Fatal("the subscription should be stored for the caller")
	}

	bad := map[string]PushSubscriptionDTO{
		"http endpoint":  {Endpoint: "http://fcm.example/x", P256dh: "k", Auth: "a"},
		"no host":        {Endpoint: "https://", P256dh: "k", Auth: "a"},
		"empty endpoint": {Endpoint: "", P256dh: "k", Auth: "a"},
		"too long":       {Endpoint: "https://fcm.example/" + strings.Repeat("a", 2048), P256dh: "k", Auth: "a"},
		"no p256dh":      {Endpoint: valid.Endpoint, Auth: "a"},
		"no auth":        {Endpoint: valid.Endpoint, P256dh: "k"},
		"huge key":       {Endpoint: valid.Endpoint, P256dh: strings.Repeat("k", 300), Auth: "a"},
	}
	for name, sub := range bad {
		if err := s.AddPushSubscription(ctx, sub); !errors.Is(err, ErrInvalidSubscription) {
			t.Errorf("%s = %v, want ErrInvalidSubscription", name, err)
		}
	}
}

func TestPushSubscriptionMovesToLatestNeighborAndRemovesOnlyOwn(t *testing.T) {
	f := newFakeRepo()
	s := newService(f)
	sub := PushSubscriptionDTO{Endpoint: "https://fcm.example/send/abc", P256dh: "key", Auth: "auth"}

	if err := s.AddPushSubscription(as(userA, false), sub); err != nil {
		t.Fatal(err)
	}
	if err := s.AddPushSubscription(as(userB, false), sub); err != nil {
		t.Fatal(err)
	}
	if f.subs[sub.Endpoint] != userB {
		t.Fatal("a shared browser now belongs to whoever subscribed last")
	}
	if err := s.RemovePushSubscription(as(userA, false), sub.Endpoint); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.subs[sub.Endpoint]; !ok {
		t.Fatal("A must not remove B's subscription")
	}
	if err := s.RemovePushSubscription(as(userB, false), sub.Endpoint); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.subs[sub.Endpoint]; ok {
		t.Fatal("B's subscription should be gone")
	}
	if err := s.RemovePushSubscription(as(userB, false), ""); !errors.Is(err, ErrInvalidSubscription) {
		t.Fatalf("empty endpoint = %v", err)
	}
}

func TestUnsubscribeTokenTurnsEmailOffForThatUserOnly(t *testing.T) {
	f := newFakeRepo()
	s := newService(f)

	// No session: the token is the credential.
	if err := s.UnsubscribeEmail(context.Background(), UnsubscribeToken(testSecret, userA)); err != nil {
		t.Fatal(err)
	}
	if !f.emailOff[userA] || f.emailOff[userB] {
		t.Fatalf("emailOff = %v, want only A", f.emailOff)
	}
	if f.accounts[userB].EmailEnabled == false {
		t.Fatal("B's emails must stay on")
	}
}

func TestUnsubscribeRejectsAlteredOrMalformedTokens(t *testing.T) {
	f := newFakeRepo()
	s := newService(f)
	good := UnsubscribeToken(testSecret, userA)

	altered := []byte(good)
	if altered[5] == 'A' {
		altered[5] = 'B'
	} else {
		altered[5] = 'A'
	}
	tokens := map[string]string{
		"altered":      string(altered),
		"other secret": UnsubscribeToken([]byte("another"), userA),
		"truncated":    good[:len(good)-4],
		"empty":        "",
		"not base64":   "!!!***",
		"user id only": strings.Split(good, "")[0],
	}
	// The token of B with the signature of A: same length, wrong MAC.
	bOnA := UnsubscribeToken(testSecret, userB)[:22] + good[22:]
	tokens["swapped id"] = bOnA

	for name, token := range tokens {
		if err := s.UnsubscribeEmail(context.Background(), token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s = %v, want ErrInvalidToken", name, err)
		}
	}
	if len(f.emailOff) != 0 {
		t.Fatalf("no invalid token may change anything, emailOff = %v", f.emailOff)
	}
}

func TestUnsubscribeWithoutSecretRefusesEverything(t *testing.T) {
	s := NewService(newFakeRepo(), Options{})
	if err := s.UnsubscribeEmail(context.Background(), UnsubscribeToken(nil, userA)); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}

func TestUnsubscribeTokenCarriesNeitherEmailNorReadableUserID(t *testing.T) {
	token := UnsubscribeToken(testSecret, userA)
	if strings.Contains(token, userA.String()) || strings.Contains(token, "@") {
		t.Fatalf("token %q leaks the user id or an email in clear", token)
	}
	if id, err := VerifyUnsubscribeToken(testSecret, token); err != nil || id != userA {
		t.Fatalf("Verify = %v, %v", id, err)
	}
}
