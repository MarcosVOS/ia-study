package s3

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestStoreList is what the periodic cleanup reads to find an object no PDF owns (item
// 0015): every key under the prefix, each with the instant the storage holds for it,
// and every page of the listing.
func TestStoreList(t *testing.T) {
	endpoint := startSeaweedFS(t)
	cfg := storage(endpoint, bucket)
	store := NewStore(NewClient(cfg), cfg.Bucket)
	ctx := context.Background()

	keys := []string{
		"documents/0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c21.pdf",
		"documents/0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c22.pdf",
		"documents/0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c23.pdf",
	}
	before := time.Now().Add(-time.Minute)
	for _, key := range keys {
		const body = "%PDF-1.7 a page of text"
		if err := store.Put(ctx, key, strings.NewReader(body), int64(len(body))); err != nil {
			t.Fatal(err)
		}
	}
	// Written outside the prefix the sweep reads, so the listing has something to leave out.
	if err := store.Put(ctx, "backups/2026-11-24.tar", strings.NewReader("x"), 1); err != nil {
		t.Fatal(err)
	}

	t.Run("keys_and_times", func(t *testing.T) {
		objects, err := store.List(ctx, "documents/")
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, object := range objects {
			got = append(got, object.Key)
			// The instant is the storage's own, and it is what decides the 24 h of
			// ADR-0007: a zero time would make every object look ancient.
			if object.ModifiedAt.Before(before) || object.ModifiedAt.After(time.Now().Add(time.Minute)) {
				t.Errorf("%s was stored at %v, want about now", object.Key, object.ModifiedAt)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, keys) {
			t.Errorf("List answered %v, want exactly the three keys under the prefix", got)
		}
	})

	t.Run("walks_every_page", func(t *testing.T) {
		// One key per page: three objects then take three pages, and a loop that read
		// the first page only would answer one of them.
		defer SetListPageSize(1)()

		objects, err := store.List(ctx, "documents/")
		if err != nil {
			t.Fatal(err)
		}
		if len(objects) != len(keys) {
			t.Fatalf("List answered %d objects with one key per page, want all %d", len(objects), len(keys))
		}
	})

	t.Run("prefix_nobody_wrote", func(t *testing.T) {
		objects, err := store.List(ctx, "quizzes/")
		if err != nil {
			t.Fatal(err)
		}
		if len(objects) != 0 {
			t.Errorf("List under an empty prefix answered %v, want none", objects)
		}
	})
}
