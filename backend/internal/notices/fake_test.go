package notices

import (
	"context"
	"sort"
	"time"

	"github.com/google/uuid"

	platformauth "github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/auth"
)

var (
	userA   = uuid.MustParse("7b0d8f5e-1c2a-4d3b-9e8f-0a1b2c3d4e5f")
	userB   = uuid.MustParse("11111111-2222-4333-8444-555555555555")
	reportX = uuid.MustParse("3f2a1c9e-8b7d-4e6f-a5c4-1b2d3e4f5a6b")
)

// fakeRepo is an in-memory Repository. Settings exist only for ids in accounts.
type fakeRepo struct {
	reports  map[uuid.UUID]bool
	follows  map[[2]uuid.UUID]bool
	notices  []fakeNotice
	accounts map[uuid.UUID]*Settings
	subs     map[string]uuid.UUID
	emailOff map[uuid.UUID]bool
}

type fakeNotice struct {
	owner uuid.UUID
	Notice
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		reports:  map[uuid.UUID]bool{reportX: true},
		follows:  map[[2]uuid.UUID]bool{},
		accounts: map[uuid.UUID]*Settings{userA: {EmailEnabled: true, NearbyEnabled: true}, userB: {EmailEnabled: true, NearbyEnabled: true}},
		subs:     map[string]uuid.UUID{},
		emailOff: map[uuid.UUID]bool{},
	}
}

func (f *fakeRepo) ReportExists(_ context.Context, id uuid.UUID) (bool, error) {
	return f.reports[id], nil
}

func (f *fakeRepo) Follow(_ context.Context, reportID, userID uuid.UUID) error {
	f.follows[[2]uuid.UUID{reportID, userID}] = true
	return nil
}

func (f *fakeRepo) Unfollow(_ context.Context, reportID, userID uuid.UUID) error {
	delete(f.follows, [2]uuid.UUID{reportID, userID})
	return nil
}

func (f *fakeRepo) ListNotices(_ context.Context, userID uuid.UUID, p ListParams) ([]Notice, error) {
	var mine []Notice
	for _, n := range f.notices {
		if n.owner == userID {
			mine = append(mine, n.Notice)
		}
	}
	sort.Slice(mine, func(i, j int) bool {
		if !mine[i].UpdatedAt.Equal(mine[j].UpdatedAt) {
			return mine[i].UpdatedAt.After(mine[j].UpdatedAt)
		}
		return mine[i].ID.String() > mine[j].ID.String()
	})
	var out []Notice
	for _, n := range mine {
		if p.HasAfter {
			before := n.UpdatedAt.Before(p.AfterUpdated) ||
				(n.UpdatedAt.Equal(p.AfterUpdated) && n.ID.String() < p.AfterID.String())
			if !before {
				continue
			}
		}
		out = append(out, n)
		if len(out) == p.Limit {
			break
		}
	}
	return out, nil
}

func (f *fakeRepo) CountUnread(_ context.Context, userID uuid.UUID) (int, error) {
	n := 0
	for _, x := range f.notices {
		if x.owner == userID && !x.Read {
			n++
		}
	}
	return n, nil
}

func (f *fakeRepo) MarkRead(_ context.Context, id, userID uuid.UUID) error {
	for i := range f.notices {
		if f.notices[i].ID == id && f.notices[i].owner == userID {
			f.notices[i].Read = true
			return nil
		}
	}
	return ErrNotFound
}

func (f *fakeRepo) GetSettings(_ context.Context, userID uuid.UUID) (Settings, error) {
	st, ok := f.accounts[userID]
	if !ok {
		return Settings{}, ErrNotFound
	}
	return *st, nil
}

func (f *fakeRepo) UpdateSettings(_ context.Context, userID uuid.UUID, u SettingsUpdate) error {
	st, ok := f.accounts[userID]
	if !ok {
		return ErrNotFound
	}
	if u.EmailEnabled != nil {
		st.EmailEnabled = *u.EmailEnabled
	}
	if u.WebPushEnabled != nil {
		st.WebPushEnabled = *u.WebPushEnabled
	}
	if u.WebPushAsked != nil {
		st.WebPushAsked = *u.WebPushAsked
	}
	if u.NearbyEnabled != nil {
		st.NearbyEnabled = *u.NearbyEnabled
	}
	return nil
}

func (f *fakeRepo) DisableEmail(_ context.Context, userID uuid.UUID) error {
	f.emailOff[userID] = true
	if st, ok := f.accounts[userID]; ok {
		st.EmailEnabled = false
	}
	return nil
}

func (f *fakeRepo) SetZone(_ context.Context, userID uuid.UUID, zone Location) error {
	st, ok := f.accounts[userID]
	if !ok {
		return ErrNotFound
	}
	st.Zone = &zone
	return nil
}

func (f *fakeRepo) ClearZone(_ context.Context, userID uuid.UUID) error {
	if st, ok := f.accounts[userID]; ok {
		st.Zone = nil
	}
	return nil
}

func (f *fakeRepo) AddPushSubscription(_ context.Context, userID uuid.UUID, sub PushSubscription) error {
	f.subs[sub.Endpoint] = userID
	return nil
}

func (f *fakeRepo) RemovePushSubscription(_ context.Context, userID uuid.UUID, endpoint string) error {
	if f.subs[endpoint] == userID {
		delete(f.subs, endpoint)
	}
	return nil
}

var _ Repository = (*fakeRepo)(nil)

// as returns a context for a verified caller.
func as(id uuid.UUID, anonymous bool) context.Context {
	return platformauth.WithClaims(context.Background(), platformauth.Claims{UserID: id.String(), IsAnonymous: anonymous})
}

func addNotice(f *fakeRepo, owner uuid.UUID, updated time.Time, read bool) uuid.UUID {
	id := uuid.New()
	f.notices = append(f.notices, fakeNotice{owner: owner, Notice: Notice{
		ID: id, Kind: KindAporte, ReportID: reportX, ReportTitle: "Poste sin luz", Count: 1,
		CreatedAt: updated, UpdatedAt: updated, Read: read,
	}})
	return id
}
