package api

import (
	"log"
	"net/http"

	"final_project-2-/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(50, search)
	if err != nil {
		log.Printf("Tasks error: %v", err)
		writeJson(w, map[string]string{"error": "couldn't get the next tasks"}, http.StatusInternalServerError)
		return
	}

	writeJson(w, TasksResp{
		Tasks: tasks}, http.StatusOK)
}
