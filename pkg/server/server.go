package server

import (
	"log"
	"net/http"
	"task-scheduler/pkg/api"
)

func Start(port, webDir string) error {
	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	http.HandleFunc("/api/nextdate", api.NextdateHandler)
	http.HandleFunc("/api/task", api.TaskHandler)
	http.HandleFunc("/api/tasks", api.TasksHandler)
	http.HandleFunc("/api/task/done", api.DoneHandler)

	log.Printf("Сервер запущен на порту %s", port)
	log.Printf("Открыть в браузере: http://localhost:%s/", port)

	return http.ListenAndServe(":"+port, nil)
}
