package router

import (
	h "main/internal/handler"
	"net/http"

	"github.com/gorilla/mux"
)

func NewRouter(h *h.TaskHandler) *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/", index).Methods("GET")
	r.HandleFunc("/download", h.Download).Methods("GET")
	r.HandleFunc("/status", h.Status).Methods("GET")

	return r
}

func index(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/index.html")
}
