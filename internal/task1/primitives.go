package task1

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// Semaphore — семафор на базе буферизированного канала.
type Semaphore struct {
	ch chan struct{}
}

func NewSemaphore(limit int) *Semaphore {
	return &Semaphore{ch: make(chan struct{}, limit)}
}

func (s *Semaphore) Acquire() {
	s.ch <- struct{}{}
}

func (s *Semaphore) Release() {
	<-s.ch
}

// Barrier — циклический барьер синхронизации на Mutex + Cond.
type Barrier struct {
	mu         sync.Mutex
	cond       *sync.Cond
	count      int
	total      int
	generation int
}

func NewBarrier(total int) *Barrier {
	b := &Barrier{total: total}
	b.cond = sync.NewCond(&b.mu)
	return b
}

func (b *Barrier) Wait() {
	b.mu.Lock()
	gen := b.generation
	b.count++
	if b.count == b.total {
		b.count = 0
		b.generation++
		b.cond.Broadcast()
	} else {
		for gen == b.generation {
			b.cond.Wait()
		}
	}
	b.mu.Unlock()
}

// SpinLock — активное ожидание на атомарных операциях.
type SpinLock struct {
	locked atomic.Bool
}

func (s *SpinLock) Lock() {
	for !s.locked.CompareAndSwap(false, true) {
	}
}

func (s *SpinLock) Unlock() {
	s.locked.Store(false)
}

// SpinWait — активное ожидание с уступкой планировщику (runtime.Gosched).
type SpinWait struct {
	locked atomic.Bool
}

func (s *SpinWait) Lock() {
	for i := 0; !s.locked.CompareAndSwap(false, true); i++ {
		if i >= 10 {
			runtime.Gosched()
			i = 0
		}
	}
}

func (s *SpinWait) Unlock() {
	s.locked.Store(false)
}

// Monitor — эмуляция монитора через Mutex + Cond (Wait/Signal).
type Monitor struct {
	mu   sync.Mutex
	cond *sync.Cond
	busy bool
}

func NewMonitor() *Monitor {
	m := &Monitor{}
	m.cond = sync.NewCond(&m.mu)
	return m
}

func (m *Monitor) Enter() {
	m.mu.Lock()
	for m.busy {
		m.cond.Wait()
	}
	m.busy = true
	m.mu.Unlock()
}

func (m *Monitor) Exit() {
	m.mu.Lock()
	m.busy = false
	m.cond.Signal()
	m.mu.Unlock()
}