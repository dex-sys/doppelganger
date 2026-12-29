package tests

import (
	"sync"
	"testing"
	"time"

	"doppelganger/internal/engine"
)

func TestGate(t *testing.T) {
	t.Run("BlocksUntilOpen", func(t *testing.T) {
		count := 5
		gate := engine.NewGate(count)
		var wg sync.WaitGroup
		wg.Add(count)

		started := make(chan bool, count)
		released := make(chan bool, count)

		for i := 0; i < count; i++ {
			go func() {
				defer wg.Done()
				started <- true
				gate.Ready() // Should block here
				released <- true
			}()
		}

		// Wait for all to start
		for i := 0; i < count; i++ {
			<-started
		}

		// Ensure nothing releases immediately
		select {
		case <-released:
			t.Fatal("Gate released too early")
		case <-time.After(50 * time.Millisecond):
			// OK, they are blocked
		}

		gate.Open()

		// Ensure all release
		done := make(chan struct{})
		go func() {
			wg.Wait()
			close(done)
		}()

		select {
		case <-done:
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Fatal("Gate did not release workers")
		}
	})

	t.Run("FreshGateOpensIndependently", func(t *testing.T) {
		// Each attack round builds a new Gate; verify a freshly created gate with
		// a single worker opens and releases without blocking.
		gate := engine.NewGate(1)
		done := make(chan struct{})
		go func() {
			gate.Ready()
			close(done)
		}()
		gate.Open()
		select {
		case <-done:
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Fatal("Fresh gate did not release its worker")
		}
	})
}
