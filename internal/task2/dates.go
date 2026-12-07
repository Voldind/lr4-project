package task2

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// Date хранит день, месяц и год.
type Date struct {
	Day   int
	Month int
	Year  int
}

func (d Date) String() string {
	return fmt.Sprintf("%02d.%02d.%04d", d.Day, d.Month, d.Year)
}

// toKey переводит дату в число YYYYMMDD для быстрого сравнения
func (d Date) toKey() int {
	return d.Year*10000 + d.Month*100 + d.Day
}

// InRange проверяет, входит ли дата в диапазон [from, to] включительно.
func (d Date) InRange(from, to Date) bool {
	k := d.toKey()
	return k >= from.toKey() && k <= to.toKey()
}

func isLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}

func daysInMonth(month, year int) int {
	switch month {
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isLeapYear(year) {
			return 29
		}
		return 28
	default:
		return 31
	}
}

// GenerateDates создаёт массив из n случайных корректных дат в диапазоне 1990..2026 гг.
func GenerateDates(n int) []Date {
	dates := make([]Date, n)
	for i := range n {
		year := rand.IntN(37) + 1990
		month := rand.IntN(12) + 1
		day := rand.IntN(daysInMonth(month, year)) + 1
		dates[i] = Date{Day: day, Month: month, Year: year}
	}
	return dates
}

// FilterSingleThread ищет даты в диапазоне [from, to] в одном потоке.
func FilterSingleThread(dates []Date, from, to Date) []Date {
	fromKey, toKey := from.toKey(), to.toKey()
	var res []Date
	for _, d := range dates {
		if k := d.toKey(); k >= fromKey && k <= toKey {
			res = append(res, d)
		}
	}
	return res
}

// FilterMultiThread разбивает массив на чанки и ищет даты параллельно в заданном числе горутин.
func FilterMultiThread(dates []Date, from, to Date, workers int) []Date {
	n := len(dates)
	if n == 0 {
		return nil
	}
	if workers <= 1 || n < workers {
		return FilterSingleThread(dates, from, to)
	}

	fromKey, toKey := from.toKey(), to.toKey()
	partial := make([][]Date, workers)
	chunkSize := (n + workers - 1) / workers

	var wg sync.WaitGroup
	for w := range workers {
		start := w * chunkSize
		if start >= n {
			break
		}
		end := min(start+chunkSize, n)

		wg.Add(1)
		go func(workerID, s, e int) {
			defer wg.Done()
			local := make([]Date, 0)
			for _, d := range dates[s:e] {
				if k := d.toKey(); k >= fromKey && k <= toKey {
					local = append(local, d)
				}
			}
			partial[workerID] = local
		}(w, start, end)
	}
	wg.Wait()

	// Подсчёт итогового размера
	total := 0
	for _, p := range partial {
		total += len(p)
	}
	res := make([]Date, 0, total)
	for _, p := range partial {
		res = append(res, p...)
	}
	return res
}

// RunDemo запускает сравнение однопоточной и многопоточной обработки и выводит результаты.
func RunDemo(size, workers int, from, to Date) {
	dates := GenerateDates(size)

	startSingle := time.Now()
	resSingle := FilterSingleThread(dates, from, to)
	timeSingle := time.Since(startSingle)

	startMulti := time.Now()
	resMulti := FilterMultiThread(dates, from, to, workers)
	timeMulti := time.Since(startMulti)

	fmt.Printf("Задание 2 (Вариант 1): размер массива = %d, горутин = %d\n", size, workers)
	fmt.Printf("Диапазон поиска: [%s .. %s]\n\n", from, to)
	fmt.Printf("Без многопоточности: %v (найдено: %d)\n", timeSingle, len(resSingle))
	fmt.Printf("С многопоточностью:  %v (найдено: %d)\n", timeMulti, len(resMulti))

	if timeMulti > 0 {
		speedup := float64(timeSingle) / float64(timeMulti)
		fmt.Printf("Ускорение:           %.2fx\n", speedup)
	}

	limit := min(10, len(resMulti))
	fmt.Printf("\nПервые %d найденных дат:\n", limit)
	for i := range limit {
		fmt.Printf("  %d) %s\n", i+1, resMulti[i])
	}
}