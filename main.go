package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type TaskStore struct {
	filename string
}

func NewTaskStore(filename string) *TaskStore {
	return &TaskStore{filename: filename}
}

func (s *TaskStore) LoadTasks() ([]Task, error) {
	var tasks []Task

	data, err := os.ReadFile(s.filename)
	if err != nil {
		return tasks, err
	}

	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

func (s *TaskStore) SaveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filename, data, 0644)
}

var (
	tasks   []Task
	store   *TaskStore
	nextID  int = 1
	tasksMu sync.RWMutex
)

// ================== MAIN ==================

func main() {
	store = NewTaskStore("tasks.json")

	// Загрузка задач
	var err error
	tasks, err = store.LoadTasks()
	if err != nil {
		fmt.Println("Warning: starting with empty task list:", err)
	}

	nextID = calcNextID(tasks)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1/tasks", func(r chi.Router) {
		r.Get("/", getAllTasks)
		r.Post("/", createTask)

		r.Get("/{id}", getTaskByID)
		r.Put("/{id}", updateTask)
		r.With(AdminOnly).Delete("/{id}", deleteTask)
	})

	r.Get("/health", healthHandler)
	r.Get("/info", infoHandler)

	fmt.Println("Server starting on :8080")

	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Printf("Error starting server: %s\n", err)
	}
}

func AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Admin-Key") != "secret123" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func getAllTasks(w http.ResponseWriter, r *http.Request) {
	tasksMu.RLock()
	defer tasksMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func getTaskByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	tasksMu.RLock()
	defer tasksMu.RUnlock()

	for _, t := range tasks {
		if t.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(t)
			return
		}
	}

	http.Error(w, "Task not found", http.StatusNotFound)
}

func createTask(w http.ResponseWriter, r *http.Request) {
	var task Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	tasksMu.Lock()
	defer tasksMu.Unlock()

	task.ID = nextID
	nextID++

	tasks = append(tasks, task)

	if err := store.SaveTasks(tasks); err != nil {
		http.Error(w, "Failed to save tasks", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func updateTask(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var incoming Task
	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tasksMu.Lock()
	defer tasksMu.Unlock()

	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Title = incoming.Title
			tasks[i].Done = incoming.Done

			store.SaveTasks(tasks)

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(tasks[i])
			return
		}
	}

	http.Error(w, "Task not found", http.StatusNotFound)
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	tasksMu.Lock()
	defer tasksMu.Unlock()

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)

			store.SaveTasks(tasks)

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Task not found", http.StatusNotFound)
}

// ================== ДОП ==================

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"author":"Batraz","version":"0.0.1"}`))
}

func calcNextID(ts []Task) int {
	maxID := 0
	for _, t := range ts {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}

// GET http://localhost:8080/api/v1/tasks
// Invoke-RestMethod -Uri "http://localhost:8080/api/v1/tasks" `
// -Method POST `
// -Body '{"title":"test task","done":false}' `
// -ContentType "application/json"
