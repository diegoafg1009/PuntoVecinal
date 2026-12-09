package reports

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func (f *fakeRepo) CountRecentComments(_ context.Context, _ uuid.UUID, since time.Time) (RecentReports, error) {
	f.counted = since
	return f.commentRecent, f.commentCount
}

func (f *fakeRepo) CreateComment(_ context.Context, c Comment) (Comment, error) {
	if f.commentErr != nil {
		return Comment{}, f.commentErr
	}
	c.CreatedAt = time.Date(2026, 12, 1, 10, 0, len(f.comments), 0, time.UTC)
	f.comments = append(f.comments, c)
	c.AuthorID = uuid.Nil // read back without the author
	return c, nil
}

// ListThread merges the stored aportes and comments of the report, oldest
// first, with the same keyset as the real query.
func (f *fakeRepo) ListThread(_ context.Context, p ThreadParams) ([]ThreadItem, error) {
	f.threadParams = p
	if f.threadErr != nil {
		return nil, f.threadErr
	}
	var rows []ThreadItem
	add := func(item ThreadItem) {
		after := !p.HasAfter || item.CreatedAt.After(p.After) || (item.CreatedAt.Equal(p.After) && item.ID.String() > p.AfterID.String())
		if after {
			rows = append(rows, item)
		}
	}
	for _, c := range f.contribs {
		if c.ReportID == p.ReportID {
			add(ThreadItem{Kind: ThreadAporte, ID: c.ID, AuthorName: c.AuthorName, Text: c.Text, PhotoKey: c.PhotoKey, CreatedAt: c.CreatedAt})
		}
	}
	for _, c := range f.comments {
		if c.ReportID == p.ReportID {
			add(ThreadItem{Kind: ThreadComment, ID: c.ID, AuthorName: c.AuthorName, Text: c.Text, CreatedAt: c.CreatedAt})
		}
	}
	for i := 1; i < len(rows); i++ { // insertion sort by (created_at, id)
		for j := i; j > 0 && (rows[j].CreatedAt.Before(rows[j-1].CreatedAt) ||
			(rows[j].CreatedAt.Equal(rows[j-1].CreatedAt) && rows[j].ID.String() < rows[j-1].ID.String())); j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
	if len(rows) > p.Limit {
		rows = rows[:p.Limit]
	}
	return rows, nil
}

func seedComments(repo *fakeRepo, report uuid.UUID, n int, from time.Time) {
	for i := 0; i < n; i++ {
		repo.comments = append(repo.comments, Comment{
			ID:        uuid.New(),
			ReportID:  report,
			Text:      "comentario",
			CreatedAt: from.Add(time.Duration(i) * time.Second),
		})
	}
}

// --- AddComment ---

func TestAddCommentTrimsAndStores(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	author := uuid.New()

	got, err := svc.AddComment(context.Background(), CommentInput{
		ReportID: id.String(), AuthorID: author, Text: "  ¿Ya vino la municipalidad?  ", AuthorName: "  Rosa ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Text != "¿Ya vino la municipalidad?" || got.AuthorName != "Rosa" || got.ID == uuid.Nil || got.CreatedAt.IsZero() {
		t.Errorf("comment = %+v", got)
	}
	if len(repo.comments) != 1 || repo.comments[0].AuthorID != author || repo.comments[0].ReportID != id {
		t.Errorf("stored = %+v", repo.comments)
	}
}

func TestAddCommentBlankNameMeansAnonymous(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())

	got, err := svc.AddComment(context.Background(), CommentInput{ReportID: id.String(), AuthorID: uuid.New(), Text: "hola", AuthorName: "   "})
	if err != nil {
		t.Fatal(err)
	}
	if got.AuthorName != "" || repo.comments[0].AuthorName != "" {
		t.Errorf("author name = %q / %q, want none", got.AuthorName, repo.comments[0].AuthorName)
	}
}

func TestAddCommentInvalidData(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	cases := map[string]CommentInput{
		"empty text":      {Text: ""},
		"only spaces":     {Text: "   \n "},
		"text too long":   {Text: strings.Repeat("a", 501)},
		"name too long":   {Text: "hola", AuthorName: strings.Repeat("n", 41)},
		"name too long 2": {Text: "hola", AuthorName: " " + strings.Repeat("ñ", 41) + " "},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			in.ReportID, in.AuthorID = id.String(), uuid.New()
			if _, err := svc.AddComment(context.Background(), in); !errors.Is(err, ErrInvalidReport) {
				t.Errorf("err = %v, want ErrInvalidReport", err)
			}
		})
	}
	if len(repo.comments) != 0 {
		t.Error("a comment was stored")
	}
}

func TestAddCommentAcceptsTheLimits(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	in := CommentInput{ReportID: id.String(), AuthorID: uuid.New(), Text: strings.Repeat("ñ", 500), AuthorName: strings.Repeat("n", 40)}
	if _, err := svc.AddComment(context.Background(), in); err != nil {
		t.Fatalf("err = %v", err)
	}
}

func TestAddCommentUnknownOrMalformedReport(t *testing.T) {
	svc, _, _ := setup()
	for _, id := range []string{uuid.NewString(), "no-es-un-uuid"} {
		if _, err := svc.AddComment(context.Background(), CommentInput{ReportID: id, AuthorID: uuid.New(), Text: "hola"}); !errors.Is(err, ErrNotFound) {
			t.Errorf("report %q: err = %v, want ErrNotFound", id, err)
		}
	}
}

func TestAddCommentRateLimit(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	in := CommentInput{ReportID: id.String(), AuthorID: uuid.New(), Text: "hola"}

	repo.commentRecent = RecentReports{Count: 19, Oldest: now.Add(-time.Minute)}
	if _, err := svc.AddComment(context.Background(), in); err != nil {
		t.Fatalf("19 in the window: %v", err)
	}
	if want := now.Add(-10 * time.Minute); !repo.counted.Equal(want) {
		t.Errorf("window starts %v, want %v", repo.counted, want)
	}

	repo.commentRecent = RecentReports{Count: 20, Oldest: now.Add(-4 * time.Minute)}
	_, err := svc.AddComment(context.Background(), in)
	var limit *TooManyCommentsError
	if !errors.As(err, &limit) || !errors.Is(err, ErrTooManyComments) {
		t.Fatalf("err = %v, want TooManyCommentsError", err)
	}
	if limit.RetryAfter != 6*time.Minute {
		t.Errorf("RetryAfter = %v, want 6m", limit.RetryAfter)
	}
	if len(repo.comments) != 1 {
		t.Errorf("comments = %d, want only the first", len(repo.comments))
	}
}

func TestAddCommentMarksNoSupport(t *testing.T) {
	svc, repo, _ := setup()
	author := uuid.New()
	id := authoredReport(repo, author)
	neighbor := uuid.New()
	before, _ := repo.CountAffected(context.Background(), id)

	if _, err := svc.AddComment(context.Background(), CommentInput{ReportID: id.String(), AuthorID: neighbor, Text: "hola"}); err != nil {
		t.Fatal(err)
	}
	if repo.supports[id][neighbor] {
		t.Error("a comment marked support")
	}
	if after, _ := repo.CountAffected(context.Background(), id); after != before {
		t.Errorf("affected = %d, want %d", after, before)
	}
}

func TestAddCommentRepositoryFailures(t *testing.T) {
	boom := errors.New("boom")
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	in := CommentInput{ReportID: id.String(), AuthorID: uuid.New(), Text: "hola"}

	repo.commentCount = boom
	if _, err := svc.AddComment(context.Background(), in); !errors.Is(err, boom) {
		t.Errorf("count failure: err = %v", err)
	}
	repo.commentCount, repo.commentErr = nil, boom
	if _, err := svc.AddComment(context.Background(), in); !errors.Is(err, boom) {
		t.Errorf("insert failure: err = %v", err)
	}
}

// --- ListThread ---

func TestListThreadMixesKindsOldestFirst(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	repo.contribs = []Contribution{
		{ID: uuid.New(), ReportID: id, Text: "aporte 1", PhotoKey: "contributions/a.jpg", CreatedAt: base},
		{ID: uuid.New(), ReportID: id, Text: "aporte 2", CreatedAt: base.Add(2 * time.Hour)},
	}
	repo.comments = []Comment{{ID: uuid.New(), ReportID: id, Text: "comentario", AuthorName: "Rosa", CreatedAt: base.Add(time.Hour)}}

	page, err := svc.ListThread(context.Background(), ListThreadInput{ReportID: id.String()})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 3 || page.NextCursor != "" {
		t.Fatalf("items = %d, cursor %q", len(page.Items), page.NextCursor)
	}
	kinds := []string{page.Items[0].Kind, page.Items[1].Kind, page.Items[2].Kind}
	if kinds[0] != ThreadAporte || kinds[1] != ThreadComment || kinds[2] != ThreadAporte {
		t.Errorf("kinds = %v", kinds)
	}
	if page.Items[0].PhotoURL != "https://storage.test/contributions/a.jpg?expires=3600" {
		t.Errorf("aporte photo = %q, want a signed link", page.Items[0].PhotoURL)
	}
	if page.Items[1].PhotoURL != "" || page.Items[1].AuthorName != "Rosa" {
		t.Errorf("comment = %+v, want no photo link", page.Items[1])
	}
	if page.Items[2].PhotoURL != "" {
		t.Errorf("aporte without photo got link %q", page.Items[2].PhotoURL)
	}
}

func TestListThreadPagesWithoutRepeats(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	seedContributions(repo, id, 15)
	seedComments(repo, id, 10, base) // later than the aportes (2026-11)
	seedComments(repo, uuid.New(), 3, base)

	first, err := svc.ListThread(context.Background(), ListThreadInput{ReportID: id.String()})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 20 || first.NextCursor == "" {
		t.Fatalf("first page: %d items, cursor %q", len(first.Items), first.NextCursor)
	}
	if repo.threadParams.Limit != 21 {
		t.Errorf("asked for %d rows, want limit+1 = 21", repo.threadParams.Limit)
	}
	second, err := svc.ListThread(context.Background(), ListThreadInput{ReportID: id.String(), Cursor: first.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 5 || second.NextCursor != "" {
		t.Fatalf("second page: %d items, cursor %q", len(second.Items), second.NextCursor)
	}
	seen := map[uuid.UUID]bool{}
	for _, it := range append(first.Items, second.Items...) {
		if seen[it.ID] {
			t.Errorf("item %s repeated", it.ID)
		}
		seen[it.ID] = true
	}
	if len(seen) != 25 {
		t.Errorf("seen %d distinct items, want 25", len(seen))
	}
}

func TestListThreadExactPageHasNoCursor(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	seedComments(repo, id, 5, time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))

	page, err := svc.ListThread(context.Background(), ListThreadInput{ReportID: id.String(), Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 5 || page.NextCursor != "" {
		t.Errorf("%d items, cursor %q, want 5 and none", len(page.Items), page.NextCursor)
	}
}

func TestListThreadEmpty(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	page, err := svc.ListThread(context.Background(), ListThreadInput{ReportID: id.String()})
	if err != nil || page.Items == nil || len(page.Items) != 0 || page.NextCursor != "" {
		t.Errorf("page = %+v, err = %v", page, err)
	}
}

func TestListThreadInvalidPagingAndUnknownReport(t *testing.T) {
	svc, repo, _ := setup()
	id := authoredReport(repo, uuid.New())
	if _, err := svc.ListThread(context.Background(), ListThreadInput{ReportID: id.String(), Cursor: "basura"}); !errors.Is(err, ErrInvalidCursor) {
		t.Errorf("bad cursor: err = %v", err)
	}
	for _, limit := range []int{-1, 51} {
		if _, err := svc.ListThread(context.Background(), ListThreadInput{ReportID: id.String(), Limit: limit}); !errors.Is(err, ErrInvalidReport) {
			t.Errorf("limit %d: err = %v", limit, err)
		}
	}
	for _, rid := range []string{uuid.NewString(), "x"} {
		if _, err := svc.ListThread(context.Background(), ListThreadInput{ReportID: rid}); !errors.Is(err, ErrNotFound) {
			t.Errorf("report %q: err = %v", rid, err)
		}
	}
}
