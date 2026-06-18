package api

import (
	"net/http"
	"strconv"
	"time"

	"task-scheduler/pkg/db"
	"task-scheduler/pkg/scheduler"
)

func DoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeError(w, "id parameter required", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, "invalid id", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, "database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if task == nil {
		writeError(w, "задача не найдена", http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeError(w, "database error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]interface{}{})
		return
	}

	now := time.Now()
	nextDate, err := scheduler.NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeError(w, "ошибка вычисления следующей даты: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = db.UpdateTaskDate(id, nextDate)
	if err != nil {
		writeError(w, "database error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]interface{}{})
}
