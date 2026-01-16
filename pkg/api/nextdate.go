package api

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dateStr string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("правило повторения не может быть пустым")
	}

	date, err := time.Parse(dateFormat, dateStr)
	if err != nil {
		return "", fmt.Errorf("некорректный формат даты: %s", dateStr)
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("некорректный формат правила: %s", repeat)
	}

	ruleType := parts[0]

	switch ruleType {
	case "d":
		return handleDaysRule(now, date, parts)

	case "y":
		return handleYearlyRule(now, date), nil

	default:
		return "", fmt.Errorf("неподдерживаемый формат правила: %s", ruleType)
	}
}

func handleDaysRule(now, date time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", fmt.Errorf("некорректный формат для правила d: %s", strings.Join(parts, " "))
	}

	days, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("некорректное число дней: %s", parts[1])
	}

	if days <= 0 || days > 400 {
		return "", fmt.Errorf("число дней должно быть от 1 до 400")
	}

	return nextDateByDays(now, date, days), nil
}

func handleYearlyRule(now, date time.Time) string {
	return nextDateYearly(now, date)
}

func nextDateByDays(now, date time.Time, days int) string {
	date = date.AddDate(0, 0, days)

	for !isAfter(date, now) {
		date = date.AddDate(0, 0, days)
	}
	return date.Format(dateFormat)
}

func nextDateYearly(now, date time.Time) string {
	date = date.AddDate(1, 0, 0)

	for !isAfter(date, now) {
		date = date.AddDate(1, 0, 0)
	}
	return date.Format(dateFormat)
}

func IsAfter(date1, date2 time.Time) bool {
	y1, m1, d1 := date1.Date()
	y2, m2, d2 := date2.Date()

	if y1 > y2 {
		return true
	}
	if y1 < y2 {
		return false
	}

	if m1 > m2 {
		return true
	}
	if m1 < m2 {
		return false
	}

	return d1 > d2
}

func isAfter(date1, date2 time.Time) bool {
	return IsAfter(date1, date2)
}

func IsBefore(date1, date2 time.Time) bool {
	return !IsAfter(date1, date2) && !isEqual(date1, date2)
}

func isEqual(date1, date2 time.Time) bool {
	y1, m1, d1 := date1.Date()
	y2, m2, d2 := date2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}
