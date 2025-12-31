package engine

import (
	"sync"
)

// Gate synchronization primitive to align goroutines.
type Gate struct {
	wg    sync.WaitGroup
	start chan struct{}
}

// NewGate creates a new Gate for a specified number of workers.
func NewGate(size int) *Gate {
	g := &Gate{
		start: make(chan struct{}),
	}
	g.wg.Add(size)
	return g
}

// Ready signals that the caller is ready to proceed and waits for the gate to open.
func (g *Gate) Ready() {
	g.wg.Done() // Signal ready
	<-g.start   // Wait for start signal
}

// Open waits for all workers to be ready, then opens the gate.
func (g *Gate) Open() {
	g.wg.Wait()    // Wait for all to be ready
	close(g.start) // Broadcast start
}
