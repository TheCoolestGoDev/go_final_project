package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"task-scheduler/pkg/db"
)

func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, "invalid json", http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		writeError(w, "title is required", http.StatusBadRequest)
		return
	}
	now := time.Now()
	fixedDate, err := validateAndFixDate(task.Date, task.Repeat, now)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	task.Date = fixedDate
	id, err := db.AddTask(&task)
	if err != nil {
		writeError(w, "database error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"id": fmt.Sprintf("%d", id)})
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, "database error", http.StatusInternalServerError)
		return
	}
	if task == nil {
		writeError(w, "задача не найдена", http.StatusNotFound)
		return
	}
	writeJSON(w, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, "invalid json", http.StatusBadRequest)
		return
	}
	if task.ID == "" {
		writeError(w, "id required", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(task.ID)
	if err != nil {
		writeError(w, "invalid id", http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		writeError(w, "title is required", http.StatusBadRequest)
		return
	}
	now := time.Now()
	fixedDate, err := validateAndFixDate(task.Date, task.Repeat, now)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	task.Date = fixedDate

	err = db.UpdateTask(id, &task)
	if err != nil {
		if err.Error() == fmt.Sprintf("задача с id %d не найдена", id) {
			writeError(w, err.Error(), http.StatusNotFound)
		} else {
			writeError(w, "database error: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, map[string]interface{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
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
	err = db.DeleteTask(id)
	if err != nil {
		if err.Error() == fmt.Sprintf("задача с id %d не найдена", id) {
			writeError(w, err.Error(), http.StatusNotFound)
		} else {
			writeError(w, "database error: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}
	writeJSON(w, map[string]interface{}{})
}
