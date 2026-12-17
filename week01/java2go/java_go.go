package java2go

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func Classify(age int, country string) string {
	group := getGroup(age)
	switch country {
	case "BY", "RU", "KZ":
		return group + ":cis"
	case "PL":
		return group + ":eu"
	default:
		return group + ":other"
	}
}

func getGroup(age int) string {
	if age >= 18 {
		if age < 65 {
			return "adult"
		}
	} else {
		return "minor"
	}
	return "senior"
}

func Repeat(s string, n int, sep string) string {
	sb := strings.Builder{}
	for i := 0; i < n; i++ {
		if i > 0 {
			sb.WriteString(sep)
		}
		sb.WriteString(s)
	}
	return sb.String()
}

func RepeatWithoutSep(s string, n int) string {
	return Repeat(s, n, "")
}

func RepeatLengthTwo(s string) string {
	return Repeat(s, 2, "")
}

func SumAll(items []string) (int64, error) {
	var sum int64 = 0
	for i, item := range items {
		n, err := strconv.ParseInt(item, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("bad item: %d", i)
		}
		sum = n + sum
	}
	return sum, nil
}

func Stats(xs []int64) (int64, int64, float64, error) {
	if len(xs) == 0 {
		return 0, 0, 0, errors.New("empty collection")
	}
	var mn = xs[0]
	var mx = xs[0]
	var sum float64 = 0
	for _, x := range xs {
		mn = min(mn, x)
		mx = max(mx, x)
		sum = sum + float64(x)
	}
	return mn, mx, sum / float64(len(xs)), nil
}

type Level int64

const (
	_ Level = iota
	Debug
	Info
	Warn
	Error
)

func ParseLevel(s string) (Level, error) {
	if strings.EqualFold(s, "debug") {
		return Level(1), nil
	}
	if strings.EqualFold(s, "info") {
		return Level(2), nil
	}
	if strings.EqualFold(s, "warn") {
		return Level(3), nil
	}
	if strings.EqualFold(s, "error") {
		return Level(4), nil
	}
	return Level(0), fmt.Errorf("unsupported type: %s", s)
}
