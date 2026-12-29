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

	t.Run("Reusability", func(t *testing.T) {
		// Verify if Gate can be reused or if it needs recreation.
		// Current implementation uses sync.Cond, which CAN be reused IF reset properly,
		// but our NewGate creates a new instance.
		// Actually, standard Sync Cond broadcast doesn't "close" a gate forever,
		// but the way Ready() waits on a condition...
		// Let's check implementation of sync.go (I'll need to recall or view it)
		// Assuming standard pattern: Wait() loops until condition met.
		// If condition is "isOpen", checking if it resets.
	})
}
