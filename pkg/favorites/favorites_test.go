package favorites

import (
	"path/filepath"
	"sync"
	"testing"
)

func TestFavorites_Basic(t *testing.T) {
	fav := &Favorites{
		Map: map[string]int{},
	}
	fav.Add("apple")
	fav.Add("banana")

	if !fav.Has("apple") {
		t.Fatal("expected apple to be present")
	}
	if fav.Has("orange") {
		t.Fatal("expected orange to not be present")
	}
	if fav.Len() != 2 {
		t.Fatalf("expected len 2, got %d", fav.Len())
	}

	idx := fav.Remove("apple")
	if idx != 0 {
		t.Fatalf("expected removed index 0, got %d", idx)
	}
	if fav.Has("apple") {
		t.Fatal("expected apple to be removed")
	}
	if fav.Len() != 1 {
		t.Fatalf("expected len 1, got %d", fav.Len())
	}
}

func TestFavorites_SaveLoad(t *testing.T) {
	dir := t.TempDir()
	fpath := filepath.Join(dir, "fav.json")

	fav := &Favorites{
		Map: map[string]int{},
	}
	fav.Add("first")
	fav.Add("second")

	if err := fav.Save(fpath); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	fav2 := &Favorites{
		Map: map[string]int{},
	}
	if err := fav2.Load(fpath); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if !fav2.Has("first") || !fav2.Has("second") {
		t.Fatal("loaded favorites missing items")
	}
}

func TestFavorites_Concurrent(t *testing.T) {
	dir := t.TempDir()
	fpath := filepath.Join(dir, "fav_concurrent.json")

	fav := &Favorites{
		Map: map[string]int{},
	}

	var wg sync.WaitGroup
	// Writers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				fav.Add("item")
				fav.Remove("item")
			}
		}(i)
	}
	// Readers / Random / Save
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = fav.Has("item")
				_ = fav.Random()
				_ = fav.Len()
				_ = fav.Items()
			}
		}()
	}
	// Savers
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 10; j++ {
			_ = fav.Save(fpath)
		}
	}()

	wg.Wait()
}
