package task1

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// randomASCII возвращает случайный печатный символ ASCII (коды 33..126).
func randomASCII() byte {
	return byte(rand.IntN(94) + 33)
}

func RunMutex(goroutines, iterations int) []byte {
	var mu sync.Mutex
	var wg sync.WaitGroup
	buf := make([]byte, 0, goroutines*iterations)

	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range iterations {
				ch := randomASCII()
				mu.Lock()
				buf = append(buf, ch)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return buf
}

func RunSemaphore(goroutines, iterations int) []byte {
	sem := NewSemaphore(1) // бинарный семафор для защиты общего буфера
	var wg sync.WaitGroup
	buf := make([]byte, 0, goroutines*iterations)

	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range iterations {
				ch := randomASCII()
				sem.Acquire()
				buf = append(buf, ch)
				sem.Release()
			}
		}()
	}
	wg.Wait()
	return buf
}

func RunBarrier(goroutines, iterations int) []byte {
	barrier := NewBarrier(goroutines)
	var wg sync.WaitGroup
	buf := make([]byte, goroutines*iterations)

	wg.Add(goroutines)
	for id := range goroutines {
		go func(workerID int) {
			defer wg.Done()
			offset := workerID * iterations
			for i := range iterations {
				buf[offset+i] = randomASCII()
				barrier.Wait()
			}
		}(id)
	}
	wg.Wait()
	return buf
}

func RunSpinLock(goroutines, iterations int) []byte {
	var sl SpinLock
	var wg sync.WaitGroup
	buf := make([]byte, 0, goroutines*iterations)

	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range iterations {
				ch := randomASCII()
				sl.Lock()
				buf = append(buf, ch)
				sl.Unlock()
			}
		}()
	}
	wg.Wait()
	return buf
}

func RunSpinWait(goroutines, iterations int) []byte {
	var sw SpinWait
	var wg sync.WaitGroup
	buf := make([]byte, 0, goroutines*iterations)

	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range iterations {
				ch := randomASCII()
				sw.Lock()
				buf = append(buf, ch)
				sw.Unlock()
			}
		}()
	}
	wg.Wait()
	return buf
}

func RunMonitor(goroutines, iterations int) []byte {
	mon := NewMonitor()
	var wg sync.WaitGroup
	buf := make([]byte, 0, goroutines*iterations)

	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range iterations {
				ch := randomASCII()
				mon.Enter()
				buf = append(buf, ch)
				mon.Exit()
			}
		}()
	}
	wg.Wait()
	return buf
}

// RunComparison запускает все примитивы и выводит сводную таблицу замеров (аналог StopWatch).
func RunComparison(goroutines, iterations int) {
	cases := []struct {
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

	fmt.Printf("Задание 1: горутин = %d, итераций на горутину = %d (всего символов = %d)\n\n",
		goroutines, iterations, goroutines*iterations)
	fmt.Printf("%-12s | %-15s | %-10s | %s\n", "Примитив", "Время", "Символов", "Пример (первые 20)")
	fmt.Println("-------------+-----------------+------------+---------------------")

	for _, c := range cases {
		start := time.Now()
		res := c.fn(goroutines, iterations)
		elapsed := time.Since(start)

		preview := string(res)
		if len(preview) > 20 {
			preview = preview[:20]
		}
		fmt.Printf("%-12s | %-15v | %-10d | %s\n", c.name, elapsed, len(res), preview)
	}
}