package asyncsave

import (
	"sync"
	"time"
)

type Saver struct {
	ch         chan time.Time
	flushCh    chan chan struct{}
	stopCh     chan struct{}
	done       chan struct{}
	interval   time.Duration
	saveFunc   func()
	flushMutex sync.Mutex
	stopOnce   sync.Once
}

// New creates and starts a new async Saver.
// If interval <= 0, a default of 500ms is used.
func New(interval time.Duration, saveFunc func()) *Saver {
	if interval <= 0 {
		interval = 500 * time.Millisecond
	}
	s := &Saver{
		ch:       make(chan time.Time, 100),
		flushCh:  make(chan chan struct{}),
		stopCh:   make(chan struct{}),
		done:     make(chan struct{}),
		interval: interval,
		saveFunc: saveFunc,
	}
	go s.loop()
	return s
}

// SaveChan returns the send-only channel for callers who want to pass timestamps directly.
func (s *Saver) SaveChan() chan<- time.Time {
	return s.ch
}

// Trigger signals that data has changed and a debounced save should occur.
// It is non-blocking.
func (s *Saver) Trigger() {
	select {
	case <-s.stopCh:
		return
	default:
	}
	select {
	case s.ch <- time.Now():
	default:
	}
}

// Flush immediately executes any pending save and waits for it to finish.
// If no save is pending, it returns immediately.
func (s *Saver) Flush() {
	s.flushMutex.Lock()
	defer s.flushMutex.Unlock()

	select {
	case <-s.done:
		return
	default:
	}

	done := make(chan struct{})
	select {
	case s.flushCh <- done:
		<-done
	case <-s.done:
		return
	}
}

// Stop flushes any pending save and stops the background worker.
func (s *Saver) Stop() {
	s.stopOnce.Do(func() {
		s.Flush()
		close(s.stopCh)
		<-s.done
	})
}

func (s *Saver) loop() {
	defer close(s.done)

	var (
		pending bool
		timer   *time.Timer
		timerCh <-chan time.Time
	)

	stopTimer := func() {
		if timer != nil {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timerCh = nil
		}
	}

	resetTimer := func() {
		stopTimer()
		if timer == nil {
			timer = time.NewTimer(s.interval)
		} else {
			timer.Reset(s.interval)
		}
		timerCh = timer.C
	}

	drainChannel := func() {
		for {
			select {
			case <-s.ch:
				pending = true
			default:
				return
			}
		}
	}

	for {
		select {
		case <-s.stopCh:
			stopTimer()
			drainChannel()
			if pending {
				s.saveFunc()
				pending = false
			}
			return

		case done := <-s.flushCh:
			stopTimer()
			drainChannel()
			if pending {
				s.saveFunc()
				pending = false
			}
			close(done)

		case <-s.ch:
			pending = true
			resetTimer()

		case <-timerCh:
			timerCh = nil
			drainChannel()
			if pending {
				s.saveFunc()
				pending = false
			}
		}
	}
}
