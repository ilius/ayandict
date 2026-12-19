package activity

import (
	"sync"
	"testing"

	"github.com/ilius/ayandict/v3/pkg/config"
)

func TestActivityStorage_Frequency(t *testing.T) {
	dir := t.TempDir()
	conf := config.Default()
	storage := NewActivityStorage(conf, dir)

	storage.AddFrequency("apple", 2)
	storage.AddFrequency("banana", 5)

	if err := storage.SaveFrequency(); err != nil {
		t.Fatalf("SaveFrequency failed: %v", err)
	}

	storage2 := NewActivityStorage(conf, dir)
	items, err := storage2.LoadFrequency()
	if err != nil {
		t.Fatalf("LoadFrequency failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].Word != "banana" || items[0].Count != 5 {
		t.Fatalf("expected banana with 5, got %+v", items[0])
	}
}

func TestActivityStorage_History(t *testing.T) {
	dir := t.TempDir()
	conf := config.Default()
	conf.HistoryMaxSize = 3
	storage := NewActivityStorage(conf, dir)

	storage.AddHistory("w1")
	storage.AddHistory("w2")
	storage.AddHistory("w2") // consecutive duplicate ignored
	storage.AddHistory("w3")
	storage.AddHistory("w4") // exceeds max size 3, w1 dropped

	if err := storage.SaveHistory(); err != nil {
		t.Fatalf("SaveHistory failed: %v", err)
	}

	storage2 := NewActivityStorage(conf, dir)
	hist, err := storage2.LoadHistory()
	if err != nil {
		t.Fatalf("LoadHistory failed: %v", err)
	}
	if len(hist) != 3 {
		t.Fatalf("expected 3 history items, got %d", len(hist))
	}
	if hist[0] != "w2" || hist[1] != "w3" || hist[2] != "w4" {
		t.Fatalf("unexpected history items: %v", hist)
	}
}

func TestActivityStorage_Concurrent(t *testing.T) {
	dir := t.TempDir()
	conf := config.Default()
	storage := NewActivityStorage(conf, dir)

	var wg sync.WaitGroup
	// Writers for frequency
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				storage.AddFrequency("term", 1)
			}
		}()
	}
	// Writers for history
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				storage.AddHistory("query")
			}
		}(i)
	}
	// Concurrent savers
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 10; j++ {
			_ = storage.SaveFrequency()
			_ = storage.SaveHistory()
		}
	}()

	wg.Wait()
}
