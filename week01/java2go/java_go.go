package java2go

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func Classify(age int, country string) string {
	group := buildGroup(age)
	switch country {
	case "BY", "RU", "KZ":
		return group + ":cis"
	case "PL":
		return group + ":eu"
	default:
		return group + ":other"
	}
}

func buildGroup(age int) string {
	if age < 18 {
		return "minor"
	}
	if age < 65 {
		return "adult"
	}
	return "senior"
}

func Repeat(s string, n int, sep string) string {
	var sb strings.Builder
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

func RepeatTwice(s string) string {
	return Repeat(s, 2, "")
}

func SumAll(items []string) (int64, error) {
	var sum int64
	for i, item := range items {
		n, err := strconv.ParseInt(strings.TrimSpace(item), 10, 64)
		if err != nil {
			return 0, fmt.Errorf("bad item: %s, index: %d, error: %s", item, i+1, err.Error())
		}
		sum += n
	}
	return sum, nil
}

func Stats(xs []int64) (minimal, maximum int64, average float64, err error) {
	if len(xs) == 0 {
		return 0, 0, 0, errors.New("empty collection")
	}
	minimal, maximum = xs[0], xs[0]
	var sum float64
	for _, x := range xs {
		minimal = min(minimal, x)
		maximum = max(maximum, x)
		sum = sum + float64(x)
	}
	return minimal, maximum, sum / float64(len(xs)), nil
}

type Level int

const (
	Unsupported Level = iota
	Debug
	Info
	Warn
	Error
)

func ParseLevel(s string) (Level, error) {
	switch strings.ToLower(s) {
	case "debug":
		return Debug, nil
	case "info":
		return Info, nil
	case "warn":
		return Warn, nil
	case "error":
		return Error, nil
	default:
		return Unsupported, fmt.Errorf("unsupported level: %s", s)
	}
}
