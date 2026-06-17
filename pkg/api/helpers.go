package api

import (
	"encoding/json"
	"net/http"
	"task-scheduler/pkg/scheduler"
	"time"
)

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, `{"error":"failed to encode json"}`, http.StatusInternalServerError)
	}
}

func writeError(w http.ResponseWriter, msg string, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func validateAndFixDate(taskDate, repeat string, now time.Time) (string, error) {
	if taskDate == "" {
		taskDate = now.Format("20060102")
	}
	parsed, err := time.Parse("20060102", taskDate)
	if err != nil {
		return "", err
	}

	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if parsed.Before(nowDate) {
		if repeat == "" {
			return nowDate.Format("20060102"), nil
		}
		next, err := scheduler.NextDate(nowDate, taskDate, repeat)
		if err != nil {
			return "", err
		}
		return next, nil
	}
	return taskDate, nil
}
