package scheduler

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", errors.New("некорректная дата dstart")
	}

	if repeat == "" {
		return "", errors.New("правило повторения не указано")
	}

	parts := strings.Split(repeat, " ")
	rule := parts[0]

	switch rule {
	case "y":
		return nextYear(now, date)
	case "d":
		if len(parts) != 2 {
			return "", errors.New("неверный формат d: требуется d <число>")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days <= 0 || days > 400 {
			return "", errors.New("количество дней должно быть от 1 до 400")
		}
		return nextDays(now, date, days)
	case "w":
		if len(parts) != 2 {
			return "", errors.New("неверный формат w: требуется w <дни через запятую>")
		}
		weekdays, err := parseWeekdays(parts[1])
		if err != nil {
			return "", err
		}
		return nextWeekday(now, date, weekdays)
	case "m":

		var dayParts, monthParts []string
		if len(parts) == 2 {
			dayParts = strings.Split(parts[1], ",")
			monthParts = []string{} // все месяцы
		} else if len(parts) == 3 {
			dayParts = strings.Split(parts[1], ",")
			monthParts = strings.Split(parts[2], ",")
		} else {
			return "", errors.New("неверный формат m")
		}
		days, err := parseMonthDays(dayParts)
		if err != nil {
			return "", err
		}
		months, err := parseMonths(monthParts)
		if err != nil {
			return "", err
		}
		return nextMonthDay(now, date, days, months)
	default:
		return "", errors.New("неподдерживаемый формат правила")
	}
}

func nextYear(now, date time.Time) (string, error) {
	next := date
	for {
		next = next.AddDate(1, 0, 0)

		if date.Month() == time.February && date.Day() == 29 {
			if next.Day() != 29 {
				next = time.Date(next.Year(), time.March, 1, 0, 0, 0, 0, next.Location())
			}
		}
		if next.After(now) {
			return next.Format("20060102"), nil
		}
	}
}

func nextDays(now, date time.Time, days int) (string, error) {
	next := date
	for {
		next = next.AddDate(0, 0, days)
		if next.After(now) {
			return next.Format("20060102"), nil
		}
	}
}

func parseWeekdays(s string) ([]time.Weekday, error) {
	parts := strings.Split(s, ",")
	weekdays := make([]time.Weekday, 0, len(parts))
	for _, p := range parts {
		num, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || num < 1 || num > 7 {
			return nil, errors.New("недопустимое значение дня недели (должно быть от 1 до 7)")
		}

		var wd time.Weekday
		if num == 7 {
			wd = time.Sunday
		} else {
			wd = time.Weekday(num)
		}
		weekdays = append(weekdays, wd)
	}
	return weekdays, nil
}

func nextWeekday(now, date time.Time, weekdays []time.Weekday) (string, error) {

	current := date

	wdMap := make(map[time.Weekday]bool)
	for _, wd := range weekdays {
		wdMap[wd] = true
	}

	for {
		if wdMap[current.Weekday()] && current.After(now) {
			return current.Format("20060102"), nil
		}
		current = current.AddDate(0, 0, 1)
	}
}

func parseMonthDays(parts []string) ([]int, error) {
	days := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		num, err := strconv.Atoi(p)
		if err != nil {
			return nil, errors.New("недопустимый день месяца")
		}
		if num < -2 || num == 0 || num > 31 {
			return nil, errors.New("день месяца должен быть от -2 до -1 или от 1 до 31")
		}

		if num > 31 {
			return nil, errors.New("день месяца не может быть больше 31")
		}
		days = append(days, num)
	}
	return days, nil
}

func parseMonths(parts []string) ([]int, error) {
	if len(parts) == 0 {

		months := make([]int, 12)
		for i := 1; i <= 12; i++ {
			months[i-1] = i
		}
		return months, nil
	}
	months := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		num, err := strconv.Atoi(p)
		if err != nil || num < 1 || num > 12 {
			return nil, errors.New("недопустимый месяц (должен быть от 1 до 12)")
		}
		months = append(months, num)
	}
	if len(months) == 0 {

		for i := 1; i <= 12; i++ {
			months = append(months, i)
		}
	}
	return months, nil
}

func nextMonthDay(now, date time.Time, days []int, months []int) (string, error) {

	monthMap := make(map[int]bool)
	for _, m := range months {
		monthMap[m] = true
	}

	current := date
	for {

		if !monthMap[int(current.Month())] {
			current = current.AddDate(0, 0, 1)
			continue
		}

		day := current.Day()

		lastDay := time.Date(current.Year(), current.Month()+1, 0, 0, 0, 0, 0, current.Location()).Day()

		match := false
		for _, d := range days {
			if d > 0 && d == day {
				match = true
				break
			}
			if d < 0 {

				if d == -1 && day == lastDay {
					match = true
					break
				}
				if d == -2 && day == lastDay-1 {
					match = true
					break
				}
			}
		}
		if match && current.After(now) {
			return current.Format("20060102"), nil
		}
		current = current.AddDate(0, 0, 1)
	}
}
