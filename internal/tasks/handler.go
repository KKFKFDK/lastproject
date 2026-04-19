package tasks

import (
	"net/http"
	"strconv"
	"task-manager/internal/taskstore"
)

type Handler struct {
	store *taskstore.TaskStore
}

func NewHandler(store *taskstore.TaskStore) *Handler {
	return &Handler{store: store}
}

// ..

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)

	if h.store.Delete(id) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Task deleted"))
	} else {
		http.Error(w, "Task not found", http.StatusNotFound)
	}
}
