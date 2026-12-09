package reports

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func postComment(h http.Handler, authorization, id, body string) *httptest.ResponseRecorder {
	return send(h, http.MethodPost, "/reports/"+id+"/comments", authorization, "application/json", []byte(body))
}

func getThread(h http.Handler, authorization, id, query string) *httptest.ResponseRecorder {
	return send(h, http.MethodGet, "/reports/"+id+"/thread"+query, authorization, "", nil)
}

// --- POST /reports/{id}/comments ---

func TestCreateCommentReturnsIt(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())

	w := postComment(h, "Bearer good", id.String(), `{"text":"¿Alguien sabe si ya vino la municipalidad?","authorName":"Rosa"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["text"] != "¿Alguien sabe si ya vino la municipalidad?" || got["authorName"] != "Rosa" {
		t.Errorf("comment = %v", got)
	}
	if _, err := uuid.Parse(got["id"].(string)); err != nil {
		t.Errorf("id = %v", got["id"])
	}
	if _, err := time.Parse(time.RFC3339, got["createdAt"].(string)); err != nil {
		t.Errorf("createdAt = %v", got["createdAt"])
	}
	if strings.Contains(w.Body.String(), testUserID) || strings.Contains(strings.ToLower(w.Body.String()), "authorid") {
		t.Errorf("response reveals the author id: %s", w.Body)
	}
	if len(repo.comments) != 1 || repo.comments[0].AuthorID.String() != testUserID {
		t.Errorf("stored = %+v", repo.comments)
	}
	if len(repo.supports) != 0 {
		t.Error("a comment marked support")
	}
}

func TestCreateCommentWithoutNameHasNullAuthor(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())

	for _, body := range []string{`{"text":"hola"}`, `{"text":"hola","authorName":"  "}`} {
		w := postComment(h, "Bearer good", id.String(), body)
		if w.Code != http.StatusCreated {
			t.Fatalf("%s: status = %d, body = %s", body, w.Code, w.Body)
		}
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if v, ok := got["authorName"]; !ok || v != nil {
			t.Errorf("%s: authorName = %v (present %v), want null", body, v, ok)
		}
	}
}

func TestCreateCommentBadRequests(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	tests := map[string]string{
		"empty text":    `{"text":""}`,
		"spaces":        `{"text":"   "}`,
		"missing text":  `{}`,
		"text too long": `{"text":"` + strings.Repeat("a", 501) + `"}`,
		"name too long": `{"text":"hola","authorName":"` + strings.Repeat("n", 41) + `"}`,
		"not json":      `esto no es json`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			if w := postComment(h, "Bearer good", id.String(), body); w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400, body = %s", w.Code, w.Body)
			}
		})
	}
	if len(repo.comments) != 0 {
		t.Error("a comment was stored")
	}
}

func TestCreateCommentUnknownReportIs404(t *testing.T) {
	h, repo, _ := newRouter(t)
	for _, id := range []string{uuid.NewString(), "not-a-uuid"} {
		if w := postComment(h, "Bearer good", id, `{"text":"hola"}`); w.Code != http.StatusNotFound {
			t.Errorf("id %q: status = %d, want 404", id, w.Code)
		}
	}
	if len(repo.comments) != 0 {
		t.Error("a comment was stored")
	}
}

func TestCreateCommentRateLimited(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	repo.commentRecent = RecentReports{Count: 20, Oldest: time.Now().Add(-9 * time.Minute)}

	w := postComment(h, "Bearer good", id.String(), `{"text":"hola"}`)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429, body = %s", w.Code, w.Body)
	}
	if ra := w.Header().Get("Retry-After"); ra != "60" && ra != "61" {
		t.Errorf("Retry-After = %q, want about 60", ra)
	}
	if len(repo.comments) != 0 {
		t.Error("a comment was stored over the limit")
	}
}

func TestCreateCommentRequiresAValidToken(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	for _, authorization := range []string{"", "Bearer bad"} {
		if w := postComment(h, authorization, id.String(), `{"text":"hola"}`); w.Code != http.StatusUnauthorized {
			t.Errorf("Authorization %q: status = %d, want 401", authorization, w.Code)
		}
	}
	if len(repo.comments) != 0 {
		t.Error("an unauthenticated request stored a comment")
	}
}

func TestCreateCommentServerError(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	repo.commentErr = errors.New("db down")
	if w := postComment(h, "Bearer good", id.String(), `{"text":"hola"}`); w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
}

func TestCreateCommentBodyIsLimited(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	body := `{"text":"hola","authorName":"` + strings.Repeat("n", maxJSONBytes) + `"}`
	if w := postComment(h, "Bearer good", id.String(), body); w.Code == http.StatusCreated {
		t.Errorf("status = %d, a huge body was accepted", w.Code)
	}
	if len(repo.comments) != 0 {
		t.Error("a comment was stored")
	}
}

// --- GET /reports/{id}/thread ---

func TestThreadMixesKindsOldestFirst(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	me := uuid.MustParse(testUserID)
	repo.contribs = []Contribution{
		{ID: uuid.New(), ReportID: id, AuthorID: me, Text: "aporte 1", PhotoKey: "contributions/a.jpg", CreatedAt: base},
		{ID: uuid.New(), ReportID: id, AuthorID: me, Text: "aporte 2", CreatedAt: base.Add(2 * time.Hour)},
	}
	repo.comments = []Comment{{ID: uuid.New(), ReportID: id, AuthorID: me, Text: "comentario", AuthorName: "Rosa", CreatedAt: base.Add(time.Hour)}}

	w := getThread(h, "Bearer good", id.String(), "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	var got listBody
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 3 || got.NextCursor != nil {
		t.Fatalf("items = %d, nextCursor = %v", len(got.Items), got.NextCursor)
	}
	for i, kind := range []string{"aporte", "comment", "aporte"} {
		if got.Items[i]["kind"] != kind {
			t.Errorf("item %d kind = %v, want %s", i, got.Items[i]["kind"], kind)
		}
	}
	if got.Items[0]["photoUrl"] != "https://storage.test/contributions/a.jpg?expires=3600" {
		t.Errorf("aporte photoUrl = %v", got.Items[0]["photoUrl"])
	}
	comment := got.Items[1]
	if comment["text"] != "comentario" || comment["authorName"] != "Rosa" {
		t.Errorf("comment = %v", comment)
	}
	if v, ok := comment["photoUrl"]; !ok || v != nil {
		t.Errorf("comment photoUrl = %v (present %v), want null", v, ok)
	}
	if v, ok := got.Items[2]["authorName"]; !ok || v != nil {
		t.Errorf("authorName = %v (present %v), want null", v, ok)
	}
	if strings.Contains(w.Body.String(), testUserID) || strings.Contains(strings.ToLower(w.Body.String()), "authorid") {
		t.Errorf("response reveals the author id: %s", w.Body)
	}
}

func TestThreadPagesWithoutRepeats(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	seedContributions(repo, id, 15)
	seedComments(repo, id, 10, time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))

	var first listBody
	w := getThread(h, "Bearer good", id.String(), "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 20 || first.NextCursor == nil {
		t.Fatalf("first page: %d items, cursor %v", len(first.Items), first.NextCursor)
	}

	var second listBody
	w = getThread(h, "Bearer good", id.String(), "?cursor="+*first.NextCursor)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 5 || second.NextCursor != nil {
		t.Fatalf("second page: %d items, cursor %v", len(second.Items), second.NextCursor)
	}
	seen := map[any]bool{}
	for _, it := range append(first.Items, second.Items...) {
		if seen[it["id"]] {
			t.Errorf("item %v repeated", it["id"])
		}
		seen[it["id"]] = true
	}
}

func TestThreadEmpty(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	w := getThread(h, "Bearer good", id.String(), "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"items":[]`) || !strings.Contains(w.Body.String(), `"nextCursor":null`) {
		t.Errorf("status = %d, body = %s", w.Code, w.Body)
	}
}

func TestThreadBadRequestsAndNotFound(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	for _, q := range []string{"?cursor=basura", "?limit=0", "?limit=51", "?limit=abc"} {
		if w := getThread(h, "Bearer good", id.String(), q); w.Code != http.StatusBadRequest {
			t.Errorf("query %q: status = %d, want 400", q, w.Code)
		}
	}
	for _, other := range []string{uuid.NewString(), "not-a-uuid"} {
		if w := getThread(h, "Bearer good", other, ""); w.Code != http.StatusNotFound {
			t.Errorf("id %q: status = %d, want 404", other, w.Code)
		}
	}
}

func TestThreadRequiresAValidToken(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	for _, authorization := range []string{"", "Bearer bad"} {
		if w := getThread(h, authorization, id.String(), ""); w.Code != http.StatusUnauthorized {
			t.Errorf("Authorization %q: status = %d, want 401", authorization, w.Code)
		}
	}
}

func TestThreadServerError(t *testing.T) {
	h, repo, _ := newRouter(t)
	id := authoredReport(repo, uuid.New())
	repo.threadErr = errors.New("db down")
	if w := getThread(h, "Bearer good", id.String(), ""); w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
}

// --- GET /reports/{id} ---

func TestGetReportCarriesTheCommentCount(t *testing.T) {
	h, repo, _ := newRouter(t)
	stored := storedReport()
	stored.AffectedCount, stored.ContributionCount, stored.CommentCount = 1, 2, 3
	repo.stored = map[uuid.UUID]Report{stored.ID: stored}

	w := getReport(h, "Bearer good", stored.ID.String())
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["contributionCount"] != float64(2) || got["commentCount"] != float64(3) {
		t.Errorf("aportes %v, comments %v, want 2 and 3", got["contributionCount"], got["commentCount"])
	}
}
