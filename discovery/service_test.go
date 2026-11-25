package discovery

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/BeReal-Candidates/backend-go-test/util"
)

const (
	testPageSize = 3
	testRandom   = "random"
	testWorkers  = 8
	testRounds   = 200
)

func newTestService(pageSize uint) Service {
	s := MustNewService(pageSize)
	s.SetRandomFunc(func() string { return testRandom })
	return s
}

func testID(seq uint64) string {
	return util.NewSeqID(seq, testRandom)
}

func testIDs(seqs ...uint64) []string {
	ids := make([]string, 0, len(seqs))
	for _, seq := range seqs {
		ids = append(ids, testID(seq))
	}
	return ids
}

func TestGetPosts(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		givenPosts []string
		deleted    []string
		cursor     string
		want       []string
		wantCursor string
		wantErr    error
	}{
		"empty timeline": {
			givenPosts: nil,
			cursor:     "",
			want:       nil,
			wantCursor: "",
		},
		"README example, call 1: no cursor": {
			givenPosts: testIDs(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11),
			deleted:    testIDs(0, 1, 2, 3, 4),
			cursor:     "",
			want:       testIDs(11, 10, 9), wantCursor: testID(9),
		},
		"README example, call 2: cursor from call 1": {
			givenPosts: testIDs(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11),
			deleted:    testIDs(0, 1, 2, 3, 4),
			cursor:     testID(9),
			want:       testIDs(8, 7, 6), wantCursor: testID(6),
		},
		"README example, call 3: cursor from call 2": {
			givenPosts: testIDs(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11),
			deleted:    testIDs(0, 1, 2, 3, 4),
			cursor:     testID(6),
			want:       testIDs(5), wantCursor: testID(5),
		},
		"README example, call 4: cursor from call 3": {
			givenPosts: testIDs(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11),
			deleted:    testIDs(0, 1, 2, 3, 4),
			cursor:     testID(5),
			want:       nil, wantCursor: "",
		},
		"cursor is not the last post of a page": {
			givenPosts: testIDs(0, 1, 2, 3, 4, 5, 6),
			cursor:     testID(5),
			want:       testIDs(4, 3, 2), wantCursor: testID(2),
		},
		"fewer posts than the page size": {
			givenPosts: testIDs(0, 1),
			cursor:     "",
			want:       testIDs(1, 0), wantCursor: testID(0),
		},
		"deleted posts between live posts": {
			givenPosts: testIDs(0, 1, 2, 3, 4, 5, 6),
			deleted:    testIDs(5, 4),
			cursor:     "",
			want:       testIDs(6, 3, 2), wantCursor: testID(2),
		},
		"cursor to a deleted post": {
			givenPosts: testIDs(0, 1, 2, 3, 4, 5, 6),
			deleted:    testIDs(4, 3),
			cursor:     testID(4),
			want:       testIDs(2, 1, 0), wantCursor: testID(0),
		},
		"all posts deleted": {
			givenPosts: testIDs(0, 1, 2),
			deleted:    testIDs(0, 1, 2),
			cursor:     "",
			want:       nil, wantCursor: "",
		},
		"cursor with a number that is not used": {
			givenPosts: testIDs(0, 1, 2),
			cursor:     testID(9),
			want:       testIDs(2, 1, 0), wantCursor: testID(0),
		},
		"cursor is too short": {
			givenPosts: testIDs(0, 1, 2),
			cursor:     "abc",
			wantErr:    ErrInvalidArgument,
		},
		"cursor has no sequence number": {
			givenPosts: testIDs(0, 1, 2),
			cursor:     "rH5Jxgzpi5CwHIvwATMTd",
			wantErr:    ErrInvalidArgument,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			s := newTestService(testPageSize)
			for _, wantID := range tc.givenPosts {
				post, err := s.AddPost(ctx, &AddPost{OwnerID: "owner", FrontPicUrl: "front", BackPicUrl: "back"})
				if err != nil {
					t.Fatalf("AddPost error: %v", err)
				}
				if post.ID != wantID {
					t.Fatalf("AddPost made the ID %q, want: %q", post.ID, wantID)
				}
			}
			for _, id := range tc.deleted {
				if ok, err := s.DeletePost(ctx, id); err != nil || !ok {
					t.Fatalf("DeletePost(%q) = %v, %v", id, ok, err)
				}
			}
			page, err := s.GetPosts(ctx, tc.cursor)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error: %v, want: %v", err, tc.wantErr)
			}
			got := make([]string, 0)
			for _, post := range page.Data {
				got = append(got, post.ID)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got given: %v, want: %v", got, tc.want)
			}
			if page.Cursor != tc.wantCursor {
				t.Errorf("got cursor: %q, want: %q", page.Cursor, tc.wantCursor)
			}
		})
	}
}

func TestServiceParallel(t *testing.T) {
	ctx := t.Context()
	s := newTestService(testPageSize)
	var wg sync.WaitGroup
	for range testWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range testRounds {
				post, err := s.AddPost(ctx, &AddPost{OwnerID: "owner", FrontPicUrl: "front", BackPicUrl: "back"})
				if err != nil {
					t.Errorf("AddPost error: %v", err)
					return
				}
				if _, err := s.GetPosts(ctx, ""); err != nil {
					t.Errorf("GetPosts error: %v", err)
				}
				if ok, err := s.DeletePost(ctx, post.ID); err != nil || !ok {
					t.Errorf("DeletePost(%q) = %v, %v", post.ID, ok, err)
				}
			}
		}()
	}
	wg.Wait()
	// feed should be empty
	page, err := s.GetPosts(ctx, "")
	if err != nil {
		t.Fatalf("GetPosts error: %v", err)
	}
	if len(page.Data) != 0 || page.Cursor != "" {
		t.Errorf("got: %d posts and cursor %q, want: no posts and no cursor", len(page.Data), page.Cursor)
	}
}
