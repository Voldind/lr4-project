package task1

import "testing"

const (
	benchGoroutines = 8
	benchIterations = 1000
)

func TestPrimitivesCorrectness(t *testing.T) {
	const g, it = 4, 250
	expected := g * it

	tests := []struct {
		name string
		fn   func(int, int) []byte
	}{
		{"Mutex", RunMutex},
		{"Semaphore", RunSemaphore},
		{"Barrier", RunBarrier},
		{"SpinLock", RunSpinLock},
		{"SpinWait", RunSpinWait},
		{"Monitor", RunMonitor},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := tc.fn(g, it)
			if len(res) != expected {
				t.Fatalf("%s: получено %d символов, ожидалось %d", tc.name, len(res), expected)
			}
		})
	}
}

func BenchmarkMutex(b *testing.B) {
	for b.Loop() {
		RunMutex(benchGoroutines, benchIterations)
	}
}

func BenchmarkSemaphore(b *testing.B) {
	for b.Loop() {
		RunSemaphore(benchGoroutines, benchIterations)
	}
}

func BenchmarkBarrier(b *testing.B) {
	for b.Loop() {
		RunBarrier(benchGoroutines, benchIterations)
	}
}

func BenchmarkSpinLock(b *testing.B) {
	for b.Loop() {
		RunSpinLock(benchGoroutines, benchIterations)
	}
}

func BenchmarkSpinWait(b *testing.B) {
	for b.Loop() {
		RunSpinWait(benchGoroutines, benchIterations)
	}
}

func BenchmarkMonitor(b *testing.B) {
	for b.Loop() {
		RunMonitor(benchGoroutines, benchIterations)
	}
}