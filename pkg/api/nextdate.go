package api

import (
	"net/http"
	"time"

	"task-scheduler/pkg/constants"
	"task-scheduler/pkg/scheduler"
)

func NextdateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()
	dateStr := query.Get("date")
	repeat := query.Get("repeat")
	nowStr := query.Get("now")

	if dateStr == "" || repeat == "" {
		writeError(w, "необходимы параметры date и repeat", http.StatusBadRequest)
		return
	}

	var now time.Time
	if nowStr != "" {
		var err error
		now, err = time.Parse(constants.DateFormat, nowStr)
		if err != nil {
			writeError(w, "некорректный формат now (нужен YYYYMMDD)", http.StatusBadRequest)
			return
		}
	} else {
		now = time.Now()
	}

	nextDate, err := scheduler.NextDate(now, dateStr, repeat)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(nextDate))
}
