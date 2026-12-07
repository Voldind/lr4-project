package main

import (
	"flag"
	"fmt"
	"os"

	"lr4/internal/task1"
	"lr4/internal/task2"
	"lr4/internal/task3"
)

func main() {
	taskNum := flag.Int("task", 1, "номер задания (1, 2 или 3)")
	workers := flag.Int("workers", 8, "количество горутин")
	iters := flag.Int("iters", 5000, "итераций на горутину (задание 1)")
	size := flag.Int("size", 2_000_000, "размер массива дат (задание 2)")
	flag.Parse()

	switch *taskNum {
	case 1:
		task1.RunComparison(*workers, *iters)
	case 2:
		from := task2.Date{Day: 1, Month: 1, Year: 2015}
		to := task2.Date{Day: 31, Month: 12, Year: 2020}
		task2.RunDemo(*size, *workers, from, to)
	case 3:
		task3.RunDemo()
	default:
		fmt.Fprintf(os.Stderr, "Неизвестное задание: %d (используйте 1, 2 или 3)\n", *taskNum)
		os.Exit(1)
	}
}