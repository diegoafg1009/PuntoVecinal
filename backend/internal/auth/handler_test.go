package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	platformauth "github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/auth"
)

const testUserID = "7b0d8f5e-1c2a-4d3b-9e8f-0a1b2c3d4e5f"

// fakeVerifier accepts only the token "good", as an anonymous or a registered
// user depending on anonymous.
type fakeVerifier struct{ anonymous bool }

func (f fakeVerifier) VerifyRequest(r *http.Request) (platformauth.Claims, error) {
	if r.Header.Get("Authorization") != "Bearer good" {
		return platformauth.Claims{}, platformauth.ErrUnauthorized
	}
	return platformauth.Claims{UserID: testUserID, IsAnonymous: f.anonymous}, nil
}

func newRouter(t *testing.T, anonymous bool) http.Handler {
	t.Helper()
	return newRouterWith(t, anonymous, &fakeRepo{})
}

func newRouterWith(t *testing.T, anonymous bool, repo Repository) http.Handler {
	t.Helper()
	r := chi.NewRouter()
	if err := Register(r, fakeVerifier{anonymous: anonymous}, repo); err != nil {
		t.Fatal(err)
	}
	return r
}

func get(h http.Handler, path, authorization string) *httptest.ResponseRecorder {
	return do(h, http.MethodGet, path, authorization, "")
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

func TestGetMe(t *testing.T) {
	for _, anonymous := range []bool{true, false} {
		h := newRouter(t, anonymous)

		first := get(h, "/me", "Bearer good")
		second := get(h, "/me", "Bearer good")
		if first.Code != http.StatusOK || second.Code != http.StatusOK {
			t.Fatalf("status = %d, %d", first.Code, second.Code)
		}

		var body struct {
			ID          string `json:"id"`
			IsAnonymous bool   `json:"isAnonymous"`
		}
		if err := json.Unmarshal(first.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.ID != testUserID || body.IsAnonymous != anonymous {
			t.Fatalf("anonymous=%v: got %+v", anonymous, body)
		}
		if first.Body.String() != second.Body.String() {
			t.Fatalf("same token must yield the same user: %q vs %q", first.Body, second.Body)
		}
	}
}

func TestGetMeRejectsBadTokens(t *testing.T) {
	h := newRouter(t, true)
	for name, header := range map[string]string{
		"missing":      "",
		"bad token":    "Bearer bad",
		"wrong scheme": "Basic good",
	} {
		t.Run(name, func(t *testing.T) {
			if w := get(h, "/me", header); w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", w.Code)
			}
		})
	}
}

func TestCreateGuestTransfer(t *testing.T) {
	repo := &fakeRepo{expiresAt: time.Date(2026, 12, 4, 13, 0, 0, 0, time.UTC)}
	w := do(newRouterWith(t, true, repo), http.MethodPost, "/me/guest-transfers", "Bearer good", "")
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", w.Code, w.Body)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body) != 2 || body["ticket"] == "" || body["expiresAt"] != "2026-12-04T13:00:00Z" {
		t.Fatalf("body = %s", w.Body)
	}
	if strings.Contains(w.Body.String(), testUserID) {
		t.Fatal("the response carries the user id")
	}
}

func TestCreateGuestTransferWithAccount(t *testing.T) {
	repo := &fakeRepo{}
	w := do(newRouterWith(t, false, repo), http.MethodPost, "/me/guest-transfers", "Bearer good", "")
	if w.Code != http.StatusForbidden || repo.created != 0 {
		t.Fatalf("status = %d, created = %d", w.Code, repo.created)
	}
}

func TestClaimGuestTransfer(t *testing.T) {
	for name, tt := range map[string]struct {
		anonymous bool
		body      string
		repoErr   error
		want      int
		claims    int
	}{
		"claimed":          {body: `{"ticket":"abc"}`, want: http.StatusNoContent, claims: 1},
		"unusable ticket":  {body: `{"ticket":"abc"}`, repoErr: ErrTransferNotFound, want: http.StatusNotFound, claims: 1},
		"repository fails": {body: `{"ticket":"abc"}`, repoErr: errors.New("boom"), want: http.StatusInternalServerError, claims: 1},
		"anonymous caller": {anonymous: true, body: `{"ticket":"abc"}`, want: http.StatusForbidden},
		"malformed body":   {body: `{"ticket":`, want: http.StatusBadRequest},
		"wrong type":       {body: `{"ticket":5}`, want: http.StatusBadRequest},
		"no body":          {want: http.StatusBadRequest},
		"no ticket":        {body: `{}`, want: http.StatusBadRequest},
		"too long ticket":  {body: `{"ticket":"` + strings.Repeat("a", 129) + `"}`, want: http.StatusBadRequest},
		"too large body":   {body: `{"ticket":"` + strings.Repeat("a", 4096) + `"}`, want: http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepo{claimErr: tt.repoErr}
			w := do(newRouterWith(t, tt.anonymous, repo), http.MethodPost, "/me/guest-transfers/claim", "Bearer good", tt.body)
			if w.Code != tt.want || repo.claimed != tt.claims {
				t.Fatalf("status = %d, claims = %d: %s", w.Code, repo.claimed, w.Body)
			}
			if strings.Contains(w.Body.String(), testUserID) {
				t.Fatal("the response carries a user id")
			}
		})
	}
}

func TestGuestTransfersNeedAToken(t *testing.T) {
	repo := &fakeRepo{}
	h := newRouterWith(t, true, repo)
	for _, path := range []string{"/me/guest-transfers", "/me/guest-transfers/claim"} {
		if w := do(h, http.MethodPost, path, "", `{"ticket":"abc"}`); w.Code != http.StatusUnauthorized {
			t.Errorf("POST %s: status = %d, want 401", path, w.Code)
		}
	}
	if repo.created != 0 || repo.claimed != 0 {
		t.Error("the repository was used without a token")
	}
}
