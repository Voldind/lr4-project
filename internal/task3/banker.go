package task3

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

// Banker реализует алгоритм банкира для предотвращения deadlock
type Banker struct {
	mu           sync.Mutex
	numProcesses int
	numResources int
	available    []int
	max          [][]int
	allocation   [][]int
	need         [][]int
}

func NewBanker(available []int, max, allocation [][]int) (*Banker, error) {
	numP := len(max)
	numR := len(available)
	if numP == 0 || numR == 0 || len(allocation) != numP {
		return nil, errors.New("некорректные размерности матриц")
	}

	b := &Banker{
		numProcesses: numP,
		numResources: numR,
		available:    slices.Clone(available),
		max:          make([][]int, numP),
		allocation:   make([][]int, numP),
		need:         make([][]int, numP),
	}

	for i := range numP {
		if len(max[i]) != numR || len(allocation[i]) != numR {
			return nil, fmt.Errorf("строка %d имеет неверную длину", i)
		}
		b.max[i] = slices.Clone(max[i])
		b.allocation[i] = slices.Clone(allocation[i])
		b.need[i] = make([]int, numR)

		for j := range numR {
			b.need[i][j] = max[i][j] - allocation[i][j]
			if b.need[i][j] < 0 {
				return nil, fmt.Errorf("allocation[%d][%d] превышает max", i, j)
			}
		}
	}
	return b, nil
}

// IsSafe проверяет, находится ли система в безопасном состоянии,
// и возвращает безопасную последовательность выполнения процессов.
func (b *Banker) IsSafe() (bool, []int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.isSafeLocked()
}

func (b *Banker) isSafeLocked() (bool, []int) {
	work := slices.Clone(b.available)
	finish := make([]bool, b.numProcesses)
	safeSeq := make([]int, 0, b.numProcesses)

	for len(safeSeq) < b.numProcesses {
		progress := false
		for p := range b.numProcesses {
			if finish[p] {
				continue
			}
			if lessOrEqual(b.need[p], work) {
				for r := range b.numResources {
					work[r] += b.allocation[p][r]
				}
				finish[p] = true
				safeSeq = append(safeSeq, p)
				progress = true
			}
		}
		if !progress {
			return false, nil
		}
	}
	return true, safeSeq
}

// RequestResources обрабатывает запрос ресурсов от процесса pid.
// Возвращает true и безопасную последовательность, если ресурсы выделены.
func (b *Banker) RequestResources(pid int, req []int) (bool, []int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if pid < 0 || pid >= b.numProcesses {
		return false, nil, fmt.Errorf("некорректный pid: %d", pid)
	}
	if len(req) != b.numResources {
		return false, nil, errors.New("некорректная длина вектора запроса")
	}

	if !lessOrEqual(req, b.need[pid]) {
		return false, nil, fmt.Errorf("процесс P%d запросил больше, чем заявлено в Max", pid)
	}

	if !lessOrEqual(req, b.available) {
		return false, nil, nil
	}

	for r := range b.numResources {
		b.available[r] -= req[r]
		b.allocation[pid][r] += req[r]
		b.need[pid][r] -= req[r]
	}

	safe, seq := b.isSafeLocked()
	if !safe {
		for r := range b.numResources {
			b.available[r] += req[r]
			b.allocation[pid][r] -= req[r]
			b.need[pid][r] += req[r]
		}
		return false, nil, nil
	}
	return true, seq, nil
}

func lessOrEqual(a, b []int) bool {
	for i := range a {
		if a[i] > b[i] {
			return false
		}
	}
	return true
}

func (b *Banker) PrintState() {
	b.mu.Lock()
	defer b.mu.Unlock()

	fmt.Printf("Available: %v\n", b.available)
	fmt.Printf("%-7s | %-13s | %-13s | %-13s\n", "Процесс", "Allocation", "Max", "Need")
	fmt.Println("--------+---------------+---------------+-------------")
	for i := range b.numProcesses {
		fmt.Printf("P%-6d | %-3v | %-3v | %-3v\n",
			i, b.allocation[i], b.max[i], b.need[i])
	}
}

func formatSeq(seq []int) string {
	res := ""
	for i, p := range seq {
		if i > 0 {
			res += " -> "
		}
		res += fmt.Sprintf("P%d", p)
	}
	return res
}

// RunDemo демонстрирует работу алгоритма
func RunDemo() {
	available := []int{3, 3, 2}
	max := [][]int{
		{7, 5, 3},
		{3, 2, 2},
		{9, 0, 2},
		{2, 2, 2},
		{4, 3, 3},
	}
	allocation := [][]int{
		{0, 1, 0},
		{2, 0, 0},
		{3, 0, 2},
		{2, 1, 1},
		{0, 0, 2},
	}

	b, err := NewBanker(available, max, allocation)
	if err != nil {
		fmt.Println("Ошибка инициализации:", err)
		return
	}

	fmt.Println("Задание 3 (Вариант 1): Алгоритм банкира")
	b.PrintState()

	if safe, seq := b.IsSafe(); safe {
		fmt.Printf("\nИсходное состояние БЕЗОПАСНО. Последовательность: %s\n", formatSeq(seq))
	} else {
		fmt.Println("\nИсходное состояние НЕБЕЗОПАСНО.")
	}

	// Пример 1: безопасный запрос от P1 -> [1, 0, 2]
	req1 := []int{1, 0, 2}
	fmt.Printf("\nЗапрос от P1: %v\n", req1)
	if ok, seq, err := b.RequestResources(1, req1); err != nil {
		fmt.Println("Ошибка:", err)
	} else if ok {
		fmt.Printf("Запрос ОДОБРЕН. Новая последовательность: %s\n", formatSeq(seq))
	} else {
		fmt.Println("Запрос ОТКЛОНЁН (ведёт к небезопасному состоянию).")
	}

	// Пример 2: небезопасный запрос от P0 -> [0, 2, 0]
	req2 := []int{0, 2, 0}
	fmt.Printf("\nЗапрос от P0: %v\n", req2)
	if ok, seq, err := b.RequestResources(0, req2); err != nil {
		fmt.Println("Ошибка:", err)
	} else if ok {
		fmt.Printf("Запрос ОДОБРЕН. Новая последовательность: %s\n", formatSeq(seq))
	} else {
		fmt.Println("Запрос ОТКЛОНЁН (ведёт к небезопасному состоянию, выполнен откат).")
	}
}