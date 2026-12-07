package task3

import (
	"slices"
	"testing"
)

func setupClassicBanker(t *testing.T) *Banker {
	t.Helper()
	b, err := NewBanker(
		[]int{3, 3, 2},
		[][]int{{7, 5, 3}, {3, 2, 2}, {9, 0, 2}, {2, 2, 2}, {4, 3, 3}},
		[][]int{{0, 1, 0}, {2, 0, 0}, {3, 0, 2}, {2, 1, 1}, {0, 0, 2}},
	)
	if err != nil {
		t.Fatalf("ошибка создания Banker: %v", err)
	}
	return b
}

func TestInitialSafeState(t *testing.T) {
	b := setupClassicBanker(t)
	safe, seq := b.IsSafe()
	if !safe {
		t.Fatal("ожидалось безопасное состояние")
	}
	if len(seq) != 5 {
		t.Fatalf("ожидалась последовательность из 5 процессов, получено %v", seq)
	}
}

func TestSafeAndUnsafeRequests(t *testing.T) {
	b := setupClassicBanker(t)

	// Безопасный запрос
	ok, _, err := b.RequestResources(1, []int{1, 0, 2})
	if err != nil || !ok {
		t.Fatalf("ожидалось одобрение запроса P1 [1 0 2], получено ok=%v, err=%v", ok, err)
	}
	if !slices.Equal(b.available, []int{2, 3, 0}) {
		t.Fatalf("неверный вектор Available после выдачи: %v", b.available)
	}

	// Небезопасный запрос — должен быть отклонён с откатом
	ok, _, err = b.RequestResources(0, []int{0, 2, 0})
	if err != nil || ok {
		t.Fatalf("ожидался отказ для P0 [0 2 0], получено ok=%v, err=%v", ok, err)
	}
	if !slices.Equal(b.available, []int{2, 3, 0}) {
		t.Fatalf("состояние не откатилось после отказа: %v", b.available)
	}

	// Запрос, превышающий Need
	_, _, err = b.RequestResources(1, []int{5, 0, 0})
	if err == nil {
		t.Fatal("ожидалась ошибка при превышении Need")
	}
}