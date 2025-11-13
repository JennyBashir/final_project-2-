package api

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"final_project-2-/pkg/db"
)

func getHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "ID not specified"}, http.StatusBadRequest)
		return
	}

	res, err := db.GetTask(id)
	if err != nil {
		log.Printf("GetTask error: %v", err)
		writeJson(w, map[string]string{"error": "task not found"}, http.StatusNotFound)
		return
	}

	writeJson(w, res, http.StatusOK)
}

func putHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	var buf bytes.Buffer

	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		log.Printf("ReadFrom error: %v", err)
		writeJson(w, map[string]string{"error": "couldn't read the request body"}, http.StatusBadRequest)
		return
	}

	err = json.Unmarshal(buf.Bytes(), &task)
	if err != nil {
		log.Printf("Unmarshal error: %v", err)
		writeJson(w, map[string]string{"error": "couldn't read the request"}, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "the title is not specified"}, http.StatusBadRequest)
		return
	}

	err = checkDate(&task)
	if err != nil {
		log.Printf("checkDate error: %v", err)
		writeJson(w, map[string]string{"error": "incorrect request format"}, http.StatusBadRequest)
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		log.Printf("UpdateTask error: %v", err)
		writeJson(w, map[string]string{"error": "couldn't change task"}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]interface{}{}, http.StatusOK)
}

func doneHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "ID not specified"}, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		log.Printf("AddTask error: %v", err)
		writeJson(w, map[string]string{"error": "task not found"}, http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			log.Printf("DeleteTask error: %v", err)
			writeJson(w, map[string]string{"error": "couldn't delete task"}, http.StatusInternalServerError)
			return
		}
		writeJson(w, map[string]interface{}{}, http.StatusOK)
	} else {
		now := time.Now()
		newDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			log.Printf("NextDate error: %v", err)
			writeJson(w, map[string]string{"error": "couldn't calculate the task date"}, http.StatusInternalServerError)
			return
		}

		err = db.UpdateDate(newDate, id)
		if err != nil {
			log.Printf("UpdateDate error: %v", err)
			writeJson(w, map[string]string{"error": "couldn't change the task date"}, http.StatusInternalServerError)
			return
		}
		writeJson(w, map[string]interface{}{}, http.StatusOK)
	}
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "ID not specified"}, http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		log.Printf("DeleteTask error: %v", err)
		writeJson(w, map[string]string{"error": "couldn't delete task"}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]interface{}{}, http.StatusOK)
}
