package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	var op, numsStr string
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Выберите операцию (AVG | SUM | MED): ")
	o, _ := reader.ReadString('\n')
	op = strings.TrimSpace(o)

	fmt.Print("Введите числа через запятую (например: 2, 10, 9): ")
	n, _ := reader.ReadString('\n')
	numsStr = strings.TrimSpace(n)

	op = strings.ToUpper(strings.TrimSpace(op))

	nums, err := parseNumbers(numsStr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка парсинга чисел:", err)
		os.Exit(1)
	}
	if len(nums) == 0 {
		fmt.Fprintln(os.Stderr, "Нет чисел для вычисления.")
		os.Exit(1)
	}

	switch op {
	case "SUM":
		fmt.Println(sum(nums))
	case "AVG":
		fmt.Println(average(nums))
	case "MED":
		fmt.Println(median(nums))
	default:
		fmt.Fprintln(os.Stderr, "Неизвестная операция. Используйте AVG, SUM или MED.")
		os.Exit(1)
	}
}

func parseNumbers(s string) ([]float64, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	var nums []float64
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		f, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return nil, fmt.Errorf("не могу распарсить %q: %w", p, err)
		}
		nums = append(nums, f)
	}
	return nums, nil
}

func sum(nums []float64) float64 {
	var s float64
	for _, v := range nums {
		s += v
	}
	return s
}

func average(nums []float64) float64 {
	return sum(nums) / float64(len(nums))
}

func median(nums []float64) float64 {
	n := make([]float64, len(nums))
	copy(n, nums)
	sort.Float64s(n)
	l := len(n)
	if l%2 == 1 {
		return n[l/2]
	}
	// для чётного числа — среднее двух центральных
	mid := l / 2
	return (n[mid-1] + n[mid]) / 2
}
