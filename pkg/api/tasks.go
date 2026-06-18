package api

import (
	"net/http"

	"task-scheduler/pkg/constants"
	"task-scheduler/pkg/db"
)

type tasksResponse struct {
	Tasks []*db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tasks, err := db.Tasks(constants.TasksLimit)
	if err != nil {
		writeError(w, "failed to fetch tasks: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if tasks == nil {
		tasks = []*db.Task{}
	}
	writeJSON(w, tasksResponse{Tasks: tasks})
}
