package api

import (
	"encoding/json"
	"net/http"
	"time"

	"task-scheduler/pkg/constants"
	"task-scheduler/pkg/scheduler"
)

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	_ = json.NewEncoder(w).Encode(data) // ошибка игнорируется намеренно
}

func writeError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func validateAndFixDate(taskDate, repeat string, now time.Time) (string, error) {
	if taskDate == "" {
		taskDate = now.Format(constants.DateFormat)
	}
	parsed, err := time.Parse(constants.DateFormat, taskDate)
	if err != nil {
		return "", err
	}

	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if parsed.Before(nowDate) {
		if repeat == "" {
			return nowDate.Format(constants.DateFormat), nil
		}
		next, err := scheduler.NextDate(nowDate, taskDate, repeat)
		if err != nil {
			return "", err
		}
		return next, nil
	}
	return taskDate, nil
}
