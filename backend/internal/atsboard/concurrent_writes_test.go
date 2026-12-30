package atsboard_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/gio-del/sumisura/backend/internal/atsboard"
)

func TestTrackedBoards_ConcurrentWrites_LoseNothing(t *testing.T) {
	dataDir := t.TempDir()
	const n = 20
	for i := range n {
		if _, err := atsboard.AddTrackedBoard(dataDir, atsboard.ProviderLever, fmt.Sprintf("old%d", i), ""); err != nil {
			t.Fatal(err)
		}
		if err := atsboard.RecordSeen(dataDir, fmt.Sprintf("lever:old%d", i), []string{"a"}); err != nil {
			t.Fatal(err)
		}
	}

	var wg sync.WaitGroup
	run := func(f func() error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := f(); err != nil {
				t.Error(err)
			}
		}()
	}
	for i := range n {
		slug := fmt.Sprintf("new%d", i)
		run(func() error {
			_, err := atsboard.AddTrackedBoard(dataDir, atsboard.ProviderLever, slug, "")
			return err
		})
		run(func() error { return atsboard.RemoveTrackedBoard(dataDir, fmt.Sprintf("lever:old%d", i)) })
		run(func() error { return atsboard.RemoveSeenState(dataDir, fmt.Sprintf("lever:old%d", i)) })
		run(func() error { return atsboard.RecordSeen(dataDir, "lever:"+slug, []string{"seen"}) })
		run(func() error { return atsboard.RecordSeen(dataDir, "lever:shared", []string{slug}) })
		run(func() error {
			return atsboard.RecordCheck(dataDir, "lever:"+slug, time.Unix(1, 0), []string{"seen"}, nil)
		})
	}
	wg.Wait()

	boards, err := atsboard.ListTrackedBoards(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(boards) != n {
		t.Errorf("tracked boards = %d, want %d", len(boards), n)
	}
	checks, err := atsboard.LastChecks(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) != n {
		t.Errorf("stored checks = %d, want %d", len(checks), n)
	}
	for i := range n {
		urls, existed, err := atsboard.SeenURLs(dataDir, fmt.Sprintf("lever:new%d", i))
		if err != nil || !existed || len(urls) != 1 {
			t.Errorf("seen state of new%d = %v, %v, %v", i, urls, existed, err)
		}
		if _, existed, _ := atsboard.SeenURLs(dataDir, fmt.Sprintf("lever:old%d", i)); existed {
			t.Errorf("seen state of removed old%d is back", i)
		}
	}
	if urls, _, _ := atsboard.SeenURLs(dataDir, "lever:shared"); len(urls) != n {
		t.Errorf("shared seen URLs = %d, want %d", len(urls), n)
	}
}
