package reports

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// MyReportRow is a stored report as the fake lists it for its author.
type MyReportRow struct {
	AuthorID uuid.UUID
	MyReport
}

// ListMyReports pages the stored reports of one author newest first, with the
// same keyset as the real query.
func (f *fakeRepo) ListMyReports(_ context.Context, p MyReportsParams) ([]MyReport, error) {
	f.mineParams = p
	if f.mineErr != nil {
		return nil, f.mineErr
	}
	var rows []MyReport
	for _, r := range f.mine {
		before := !p.HasAfter || r.CreatedAt.Before(p.After) || (r.CreatedAt.Equal(p.After) && r.ID.String() < p.AfterID.String())
		if r.AuthorID == p.AuthorID && before {
			rows = append(rows, r.MyReport)
		}
	}
	if len(rows) > p.Limit {
		rows = rows[:p.Limit]
	}
	return rows, nil
}

func (f *fakeRepo) CountMyReports(_ context.Context, authorID uuid.UUID) (int, error) {
	if f.mineCountErr != nil {
		return 0, f.mineCountErr
	}
	n := 0
	for _, r := range f.mine {
		if r.AuthorID == authorID {
			n++
		}
	}
	return n, nil
}

// seedMine adds n reports of the author, newest first (as the query orders
// them).
func seedMine(repo *fakeRepo, author uuid.UUID, n int) {
	for i := 0; i < n; i++ {
		repo.mine = append(repo.mine, MyReportRow{AuthorID: author, MyReport: MyReport{
			ID:        uuid.New(),
			Title:     "Reporte",
			Status:    "published",
			CreatedAt: time.Date(2026, 11, 12, 10, 0, 59-i, 0, time.UTC),
		}})
	}
}

func TestListMyReportsQueriesOnlyTheCallerAndCounts(t *testing.T) {
	svc, repo, _ := setup()
	me, other := uuid.New(), uuid.New()
	seedMine(repo, me, 3)
	seedMine(repo, other, 4)

	page, err := svc.ListMyReports(context.Background(), MyReportsInput{AuthorID: me})
	if err != nil {
		t.Fatalf("ListMyReports: %v", err)
	}
	if repo.mineParams.AuthorID != me {
		t.Errorf("queried author %v, want %v", repo.mineParams.AuthorID, me)
	}
	if len(page.Items) != 3 || page.Total != 3 || page.NextCursor != "" {
		t.Errorf("page = %+v, want 3 items, total 3 and no cursor", page)
	}
}

func TestListMyReportsPagesWithACursor(t *testing.T) {
	svc, repo, _ := setup()
	me := uuid.New()
	seedMine(repo, me, 25)

	first, err := svc.ListMyReports(context.Background(), MyReportsInput{AuthorID: me})
	if err != nil || len(first.Items) != 20 || first.NextCursor == "" || first.Total != 25 {
		t.Fatalf("first page: err = %v, %d items, cursor %q, total %d", err, len(first.Items), first.NextCursor, first.Total)
	}
	second, err := svc.ListMyReports(context.Background(), MyReportsInput{AuthorID: me, Cursor: first.NextCursor})
	if err != nil || len(second.Items) != 5 || second.NextCursor != "" {
		t.Fatalf("second page: err = %v, %d items, cursor %q", err, len(second.Items), second.NextCursor)
	}
	if first.Items[19].ID == second.Items[0].ID {
		t.Error("the second page repeats the last report of the first")
	}
}

func TestListMyReportsExactPageHasNoCursor(t *testing.T) {
	svc, repo, _ := setup()
	me := uuid.New()
	seedMine(repo, me, 20)
	page, err := svc.ListMyReports(context.Background(), MyReportsInput{AuthorID: me})
	if err != nil || len(page.Items) != 20 || page.NextCursor != "" {
		t.Errorf("page has %d items and cursor %q (err %v), want 20 and none", len(page.Items), page.NextCursor, err)
	}
}

func TestListMyReportsEmpty(t *testing.T) {
	svc, _, _ := setup()
	page, err := svc.ListMyReports(context.Background(), MyReportsInput{AuthorID: uuid.New()})
	if err != nil || page.Items == nil || len(page.Items) != 0 || page.Total != 0 || page.NextCursor != "" {
		t.Errorf("page = %+v, err = %v; want an empty list and total 0", page, err)
	}
}

func TestListMyReportsInvalidPaging(t *testing.T) {
	svc, _, _ := setup()
	for _, limit := range []int{-1, 51} {
		if _, err := svc.ListMyReports(context.Background(), MyReportsInput{AuthorID: uuid.New(), Limit: limit}); !errors.Is(err, ErrInvalidReport) {
			t.Errorf("limit %d: err = %v, want ErrInvalidReport", limit, err)
		}
	}
	if _, err := svc.ListMyReports(context.Background(), MyReportsInput{AuthorID: uuid.New(), Cursor: "garbage"}); !errors.Is(err, ErrInvalidCursor) {
		t.Errorf("err = %v, want ErrInvalidCursor", err)
	}
}

func TestListMyReportsDatabaseFailures(t *testing.T) {
	svc, repo, _ := setup()
	repo.mineErr = errors.New("db down")
	if _, err := svc.ListMyReports(context.Background(), MyReportsInput{AuthorID: uuid.New()}); err == nil {
		t.Error("list failure: err = nil")
	}
	repo.mineErr, repo.mineCountErr = nil, errors.New("db down")
	if _, err := svc.ListMyReports(context.Background(), MyReportsInput{AuthorID: uuid.New()}); err == nil {
		t.Error("count failure: err = nil")
	}
}

// --- GET /me/reports ---

type myReportsBody struct {
	Items      []map[string]any `json:"items"`
	Total      int              `json:"total"`
	NextCursor *string          `json:"nextCursor"`
}

func getMine(h http.Handler, authorization, query string) (int, string) {
	w := send(h, http.MethodGet, "/me/reports"+query, authorization, "", nil)
	return w.Code, w.Body.String()
}

func TestGetMyReportsReturnsOnlyTheCallers(t *testing.T) {
	h, repo, _ := newRouter(t)
	me := uuid.MustParse(testUserID)
	seedMine(repo, me, 2)
	seedMine(repo, uuid.New(), 1)

	code, body := getMine(h, "Bearer good", "")
	if code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", code, body)
	}
	var got myReportsBody
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 || got.Total != 2 || got.NextCursor != nil {
		t.Fatalf("got %+v, want 2 items, total 2 and no cursor", got)
	}
	for _, key := range []string{"id", "title", "status", "createdAt"} {
		if _, ok := got.Items[0][key]; !ok {
			t.Errorf("item has no %q: %v", key, got.Items[0])
		}
	}
	if strings.Contains(body, testUserID) || strings.Contains(strings.ToLower(body), "author") {
		t.Errorf("response reveals the author: %s", body)
	}
}

func TestGetMyReportsPagesWithACursor(t *testing.T) {
	h, repo, _ := newRouter(t)
	seedMine(repo, uuid.MustParse(testUserID), 25)

	var first, second myReportsBody
	_, body := getMine(h, "Bearer good", "")
	if err := json.Unmarshal([]byte(body), &first); err != nil || len(first.Items) != 20 || first.NextCursor == nil || first.Total != 25 {
		t.Fatalf("first page: err = %v, %+v", err, first)
	}
	_, body = getMine(h, "Bearer good", "?cursor="+*first.NextCursor)
	if err := json.Unmarshal([]byte(body), &second); err != nil || len(second.Items) != 5 || second.NextCursor != nil {
		t.Fatalf("second page: err = %v, %+v", err, second)
	}
}

func TestGetMyReportsEmpty(t *testing.T) {
	h, _, _ := newRouter(t)
	code, body := getMine(h, "Bearer good", "")
	var got map[string]any
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	items, _ := got["items"].([]any)
	if v, ok := got["nextCursor"]; code != http.StatusOK || got["items"] == nil || len(items) != 0 || got["total"] != float64(0) || !ok || v != nil {
		t.Errorf("status = %d, body = %s", code, body)
	}
}

func TestGetMyReportsBadRequests(t *testing.T) {
	h, _, _ := newRouter(t)
	for _, query := range []string{"?cursor=garbage", "?limit=0", "?limit=51"} {
		if code, _ := getMine(h, "Bearer good", query); code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", query, code)
		}
	}
}

func TestGetMyReportsRequiresAValidToken(t *testing.T) {
	h, _, _ := newRouter(t)
	for _, authorization := range []string{"", "Bearer bad"} {
		if code, _ := getMine(h, authorization, ""); code != http.StatusUnauthorized {
			t.Errorf("Authorization %q: status = %d, want 401", authorization, code)
		}
	}
}

func TestGetMyReportsServerError(t *testing.T) {
	h, repo, _ := newRouter(t)
	repo.mineErr = errors.New("db down")
	if code, _ := getMine(h, "Bearer good", ""); code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", code)
	}
}
