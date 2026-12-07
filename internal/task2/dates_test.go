package task2

import (
	"slices"
	"testing"
)

func TestFilterConsistency(t *testing.T) {
	dates := GenerateDates(50_000)
	from := Date{Day: 1, Month: 1, Year: 2010}
	to := Date{Day: 31, Month: 12, Year: 2015}

	single := FilterSingleThread(dates, from, to)

	for _, workers := range []int{1, 2, 4, 8, 16} {
		multi := FilterMultiThread(dates, from, to, workers)
		if !slices.Equal(single, multi) {
			t.Fatalf("workers=%d: результаты не совпадают (single=%d, multi=%d)",
				workers, len(single), len(multi))
		}
	}
}

func TestBoundaryDates(t *testing.T) {
	dates := []Date{
		{Day: 31, Month: 12, Year: 2020},
		{Day: 1, Month: 1, Year: 2021},
		{Day: 15, Month: 6, Year: 2022},
		{Day: 31, Month: 12, Year: 2023},
		{Day: 1, Month: 1, Year: 2024},
	}
	from := Date{Day: 1, Month: 1, Year: 2021}
	to := Date{Day: 31, Month: 12, Year: 2023}

	got := FilterMultiThread(dates, from, to, 3)
	if len(got) != 3 {
		t.Fatalf("ожидалось 3 даты, получено %d: %v", len(got), got)
	}
}

func BenchmarkFilterSingleThread(b *testing.B) {
	dates := GenerateDates(1_000_000)
	from := Date{Day: 1, Month: 1, Year: 2015}
	to := Date{Day: 31, Month: 12, Year: 2020}

	
	for b.Loop() {
		FilterSingleThread(dates, from, to)
	}
}

func BenchmarkFilterMultiThread4(b *testing.B) {
	dates := GenerateDates(1_000_000)
	from := Date{Day: 1, Month: 1, Year: 2015}
	to := Date{Day: 31, Month: 12, Year: 2020}

	
	for b.Loop() {
		FilterMultiThread(dates, from, to, 4)
	}
}

func BenchmarkFilterMultiThread8(b *testing.B) {
	dates := GenerateDates(1_000_000)
	from := Date{Day: 1, Month: 1, Year: 2015}
	to := Date{Day: 31, Month: 12, Year: 2020}

	
	for b.Loop() {
		FilterMultiThread(dates, from, to, 8)
	}
}