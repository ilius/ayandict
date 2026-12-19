package asyncsave

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSaver_Debounce(t *testing.T) {
	var count atomic.Int32
	saver := New(50*time.Millisecond, func() {
		count.Add(1)
	})
	defer saver.Stop()

	// Burst of triggers
	for i := 0; i < 5; i++ {
		saver.Trigger()
		time.Sleep(10 * time.Millisecond)
	}

	// Should not have saved yet
	if c := count.Load(); c != 0 {
		t.Fatalf("expected 0 saves during burst, got %d", c)
	}

	// Wait for debounce window to pass
	time.Sleep(100 * time.Millisecond)

	if c := count.Load(); c != 1 {
		t.Fatalf("expected 1 save after debounce, got %d", c)
	}
}

func TestSaver_Flush(t *testing.T) {
	var count atomic.Int32
	saver := New(500*time.Millisecond, func() {
		count.Add(1)
	})
	defer saver.Stop()

	// Flush without any triggers should not save
	saver.Flush()
	if c := count.Load(); c != 0 {
		t.Fatalf("expected 0 saves on flush without triggers, got %d", c)
	}

	// Trigger then flush immediately
	saver.Trigger()
	saver.Flush()
	if c := count.Load(); c != 1 {
		t.Fatalf("expected 1 save immediately on flush, got %d", c)
	}

	// Another flush shouldn't save again
	saver.Flush()
	if c := count.Load(); c != 1 {
		t.Fatalf("expected still 1 save on second flush, got %d", c)
	}
}

func TestSaver_Stop(t *testing.T) {
	var count atomic.Int32
	saver := New(500*time.Millisecond, func() {
		count.Add(1)
	})

	saver.Trigger()
	saver.Stop()

	if c := count.Load(); c != 1 {
		t.Fatalf("expected 1 save after stop, got %d", c)
	}

	// Triggers after stop should be ignored
	saver.Trigger()
	saver.Flush()
	if c := count.Load(); c != 1 {
		t.Fatalf("expected still 1 save after stop and trigger, got %d", c)
	}
}

func TestSaver_SaveChan(t *testing.T) {
	var count atomic.Int32
	saver := New(50*time.Millisecond, func() {
		count.Add(1)
	})
	defer saver.Stop()

	ch := saver.SaveChan()
	ch <- time.Now()
	time.Sleep(100 * time.Millisecond)

	if c := count.Load(); c != 1 {
		t.Fatalf("expected 1 save when using SaveChan, got %d", c)
	}
}

func TestSaver_Concurrent(t *testing.T) {
	var count atomic.Int32
	saver := New(20*time.Millisecond, func() {
		count.Add(1)
	})
	defer saver.Stop()

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				saver.Trigger()
				time.Sleep(1 * time.Millisecond)
			}
		}()
	}
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				time.Sleep(10 * time.Millisecond)
				saver.Flush()
			}
		}()
	}

	wg.Wait()
	saver.Flush()

	if c := count.Load(); c < 1 {
		t.Fatalf("expected at least 1 save, got %d", c)
	}
}
