package handler

import (
	"encoding/json"
	e "main/internal/entity"
	s "main/internal/service"
	"net/http"
)

type TaskHandler struct {
	svc *s.TaskService
}

func NewTaskHandler(svc *s.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

func (t *TaskHandler) Download(w http.ResponseWriter, r *http.Request) {
	baseUrls := r.URL.Query().Get("url")
	if baseUrls == "" {
		http.Error(w, "missing url param", http.StatusBadRequest)
		return
	}

	files := e.BuildTask(baseUrls)

	t.svc.Downloads(r.Context(), files)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"File": files,
	})
}

func (t *TaskHandler) Status(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Query().Get("file")
	if filename == "" {
		http.Error(w, "missing file param", http.StatusBadRequest)
		return
	}

	fi, ok := t.svc.Status(filename)
	if !ok {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fi)
}
