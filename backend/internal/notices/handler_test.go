package notices

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	platformauth "github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/auth"
)

// fakeVerifier accepts only the token "good" (as a guest when anonymous is set)
// and the token "other" (always an account, user B).
type fakeVerifier struct{ anonymous bool }

func (f fakeVerifier) VerifyRequest(r *http.Request) (platformauth.Claims, error) {
	switch r.Header.Get("Authorization") {
	case "Bearer good":
		return platformauth.Claims{UserID: userA.String(), IsAnonymous: f.anonymous}, nil
	case "Bearer other":
		return platformauth.Claims{UserID: userB.String()}, nil
	}
	return platformauth.Claims{}, platformauth.ErrUnauthorized
}

func newRouter(t *testing.T, repo Repository, anonymous bool) http.Handler {
	t.Helper()
	r := chi.NewRouter()
	if err := Register(r, fakeVerifier{anonymous: anonymous}, repo, Options{WebPushKey: "vapid-public", UnsubscribeSecret: testSecret}); err != nil {
		t.Fatal(err)
	}
	return r
}

func do(h http.Handler, method, path, authorization, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if authorization != "" {
		r.Header.Set("Authorization", authorization)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

const (
	pushBody = `{"endpoint":"https://fcm.example/send/abc","keys":{"p256dh":"key","auth":"auth"}}`
)

// operations lists every protected operation with a body that would succeed.
var operations = []struct {
	name, method, path, body string
	ok                       int
	guestOK                  bool // guests may use it
}{
	{"followReport", "PUT", "/reports/" + reportX.String() + "/follow", "", 204, true},
	{"unfollowReport", "DELETE", "/reports/" + reportX.String() + "/follow", "", 204, true},
	{"listNotices", "GET", "/me/notices", "", 200, false},
	{"markNoticeRead", "POST", "/me/notices/" + uuid.NewString() + "/read", "", 404, false},
	{"getNotificationSettings", "GET", "/me/notification-settings", "", 200, false},
	{"updateNotificationSettings", "PATCH", "/me/notification-settings", `{"emailEnabled":false}`, 200, false},
	{"setZone", "PUT", "/me/zone", `{"latitude":-11.95,"longitude":-77.06}`, 204, false},
	{"clearZone", "DELETE", "/me/zone", "", 204, false},
	{"addPushSubscription", "PUT", "/me/push-subscriptions", pushBody, 204, false},
	{"removePushSubscription", "DELETE", "/me/push-subscriptions?endpoint=https%3A%2F%2Ffcm.example%2Fsend%2Fabc", "", 204, false},
}

func TestProtectedOperationsNeedAToken(t *testing.T) {
	h := newRouter(t, newFakeRepo(), false)
	for _, op := range operations {
		if w := do(h, op.method, op.path, "", op.body); w.Code != http.StatusUnauthorized {
			t.Errorf("%s without a token = %d, want 401", op.name, w.Code)
		}
		if w := do(h, op.method, op.path, "Bearer bad", op.body); w.Code != http.StatusUnauthorized {
			t.Errorf("%s with a bad token = %d, want 401", op.name, w.Code)
		}
	}
}

func TestOperationsSucceedForAnAccount(t *testing.T) {
	for _, op := range operations {
		h := newRouter(t, newFakeRepo(), false)
		if w := do(h, op.method, op.path, "Bearer good", op.body); w.Code != op.ok {
			t.Errorf("%s = %d (%s), want %d", op.name, w.Code, w.Body.String(), op.ok)
		}
	}
}

func TestGuestsGet403OnAccountOperationsAndFollowWorks(t *testing.T) {
	for _, op := range operations {
		h := newRouter(t, newFakeRepo(), true)
		w := do(h, op.method, op.path, "Bearer good", op.body)
		if op.guestOK {
			if w.Code != op.ok {
				t.Errorf("%s as a guest = %d, want %d", op.name, w.Code, op.ok)
			}
			continue
		}
		if w.Code != http.StatusForbidden {
			t.Errorf("%s as a guest = %d, want 403", op.name, w.Code)
		}
	}
}

func TestFollowUnknownReportIs404(t *testing.T) {
	h := newRouter(t, newFakeRepo(), false)
	for _, method := range []string{"PUT", "DELETE"} {
		for _, id := range []string{uuid.NewString(), "nope"} {
			if w := do(h, method, "/reports/"+id+"/follow", "Bearer good", ""); w.Code != http.StatusNotFound {
				t.Errorf("%s follow %s = %d, want 404", method, id, w.Code)
			}
		}
	}
}

func TestFollowChangesState(t *testing.T) {
	f := newFakeRepo()
	h := newRouter(t, f, false)
	path := "/reports/" + reportX.String() + "/follow"
	do(h, "PUT", path, "Bearer good", "")
	if !f.follows[[2]uuid.UUID{reportX, userA}] {
		t.Fatal("PUT should follow")
	}
	do(h, "DELETE", path, "Bearer good", "")
	if f.follows[[2]uuid.UUID{reportX, userA}] {
		t.Fatal("DELETE should unfollow")
	}
}

func TestListNoticesBody(t *testing.T) {
	f := newFakeRepo()
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	addNotice(f, userA, now, false)
	f.notices = append(f.notices, fakeNotice{owner: userA, Notice: Notice{
		ID: uuid.New(), Kind: KindStatus, ReportID: reportX, ReportTitle: "Poste", ReportCategory: "Alumbrado", ReportMine: true, DistanceM: ptr(200), Count: 1, Status: "derivado",
		CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Hour), Read: true,
	}})
	h := newRouter(t, f, false)

	w := do(h, "GET", "/me/notices?limit=1", "Bearer good", "")
	if w.Code != 200 {
		t.Fatalf("status = %d: %s", w.Code, w.Body)
	}
	var page struct {
		Items []struct {
			Kind   string  `json:"kind"`
			Status *string `json:"status"`
			Read   bool    `json:"read"`
			Report struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"report"`
		} `json:"items"`
		UnreadCount int     `json:"unreadCount"`
		NextCursor  *string `json:"nextCursor"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Kind != "aporte" || page.Items[0].Status != nil || page.Items[0].Report.Title != "Poste Sin Luz" && page.Items[0].Report.Title != "Poste sin luz" {
		t.Fatalf("page = %+v", page)
	}
	if page.UnreadCount != 1 || page.NextCursor == nil {
		t.Fatalf("unread = %d, next = %v", page.UnreadCount, page.NextCursor)
	}

	w = do(h, "GET", "/me/notices?cursor="+*page.NextCursor, "Bearer good", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"derivado"`) || !strings.Contains(w.Body.String(), `"nextCursor":null`) ||
		!strings.Contains(w.Body.String(), `"category":"Alumbrado"`) || !strings.Contains(w.Body.String(), `"mine":true`) || !strings.Contains(w.Body.String(), `"distanceMeters":200`) {
		t.Fatalf("second page = %d %s", w.Code, w.Body)
	}
}

func TestListNoticesBadParamsAre400(t *testing.T) {
	h := newRouter(t, newFakeRepo(), false)
	for _, q := range []string{"?cursor=garbage", "?limit=0", "?limit=51", "?limit=-3"} {
		if w := do(h, "GET", "/me/notices"+q, "Bearer good", ""); w.Code != http.StatusBadRequest {
			t.Errorf("GET /me/notices%s = %d, want 400", q, w.Code)
		}
	}
}

func TestMarkNoticeReadOwnAndForeign(t *testing.T) {
	f := newFakeRepo()
	mine := addNotice(f, userA, time.Now(), false)
	theirs := addNotice(f, userB, time.Now(), false)
	h := newRouter(t, f, false)

	if w := do(h, "POST", "/me/notices/"+mine.String()+"/read", "Bearer good", ""); w.Code != 204 {
		t.Fatalf("own notice = %d", w.Code)
	}
	if w := do(h, "POST", "/me/notices/"+theirs.String()+"/read", "Bearer good", ""); w.Code != 404 {
		t.Fatalf("foreign notice = %d, want 404", w.Code)
	}
	if w := do(h, "POST", "/me/notices/nope/read", "Bearer good", ""); w.Code != 404 {
		t.Fatalf("malformed id = %d, want 404", w.Code)
	}
}

func TestSettingsBodyAndUpdate(t *testing.T) {
	h := newRouter(t, newFakeRepo(), false)

	w := do(h, "GET", "/me/notification-settings", "Bearer good", "")
	if w.Code != 200 {
		t.Fatalf("status = %d", w.Code)
	}
	var st map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st["emailEnabled"] != true || st["webPushEnabled"] != false || st["zone"] != nil || st["webPushKey"] != "vapid-public" {
		t.Fatalf("settings = %v", st)
	}

	if w := do(h, "PUT", "/me/zone", "Bearer good", `{"latitude":-11.95,"longitude":-77.06}`); w.Code != 204 {
		t.Fatalf("set zone = %d", w.Code)
	}
	w = do(h, "PATCH", "/me/notification-settings", "Bearer good", `{"nearbyEnabled":false}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"nearbyEnabled":false`) || !strings.Contains(w.Body.String(), `"latitude":-11.95`) {
		t.Fatalf("patch = %d %s", w.Code, w.Body)
	}
}

func TestSettingsBadRequestsAre400(t *testing.T) {
	h := newRouter(t, newFakeRepo(), false)
	for name, c := range map[string]struct{ method, path, body string }{
		"empty patch":        {"PATCH", "/me/notification-settings", `{}`},
		"patch no body":      {"PATCH", "/me/notification-settings", ``},
		"patch malformed":    {"PATCH", "/me/notification-settings", `{"emailEnabled":`},
		"zone out of range":  {"PUT", "/me/zone", `{"latitude":91,"longitude":0}`},
		"zone malformed":     {"PUT", "/me/zone", `nope`},
		"zone no body":       {"PUT", "/me/zone", ``},
		"push http endpoint": {"PUT", "/me/push-subscriptions", `{"endpoint":"http://x.example/a","keys":{"p256dh":"k","auth":"a"}}`},
		"push malformed":     {"PUT", "/me/push-subscriptions", `{`},
		"remove no endpoint": {"DELETE", "/me/push-subscriptions", ``},
	} {
		if w := do(h, c.method, c.path, "Bearer good", c.body); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d (%s), want 400", name, w.Code, w.Body)
		}
	}
}

func TestUnsubscribeIsPublic(t *testing.T) {
	f := newFakeRepo()
	h := newRouter(t, f, false)

	token := UnsubscribeToken(testSecret, userA)
	w := do(h, "POST", "/email/unsubscribe?token="+token, "", "")
	if w.Code != 204 {
		t.Fatalf("valid token = %d (%s), want 204", w.Code, w.Body)
	}
	if !f.emailOff[userA] || f.emailOff[userB] {
		t.Fatalf("emailOff = %v", f.emailOff)
	}
	// RFC 8058 one-click: a form body is ignored.
	w = do(h, "POST", "/email/unsubscribe?token="+UnsubscribeToken(testSecret, userB), "", "List-Unsubscribe=One-Click")
	if w.Code != 204 {
		t.Fatalf("one-click = %d, want 204", w.Code)
	}
	if body := w.Body.String(); strings.Contains(body, userA.String()) || strings.Contains(body, userB.String()) || strings.Contains(body, "@") {
		t.Fatalf("response leaks an id or email: %q", body)
	}
}

func TestUnsubscribeBadTokenIs400WithoutLeaks(t *testing.T) {
	f := newFakeRepo()
	h := newRouter(t, f, false)
	good := UnsubscribeToken(testSecret, userA)
	for name, query := range map[string]string{
		"missing":      "",
		"empty":        "?token=",
		"garbage":      "?token=abc",
		"altered":      "?token=" + good[:len(good)-2] + "AA",
		"other secret": "?token=" + UnsubscribeToken([]byte("x"), userA),
	} {
		w := do(h, "POST", "/email/unsubscribe"+query, "", "")
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400", name, w.Code)
		}
		if body := w.Body.String(); strings.Contains(body, userA.String()) || strings.Contains(body, "@") {
			t.Errorf("%s: response leaks an id or email: %q", name, body)
		}
	}
	if len(f.emailOff) != 0 {
		t.Fatalf("emailOff = %v, want nothing changed", f.emailOff)
	}
}

func ptr[T any](v T) *T { return &v }
