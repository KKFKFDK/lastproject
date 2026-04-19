package main

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
)

// TaskStore отвечает за хранение задач
type TaskStore struct {
	mu       sync.RWMutex
	filename string
}

// NewTaskStore создает новое хранилище
func NewTaskStore(filename string) *TaskStore {
	return &TaskStore{filename: filename}
}

// SaveTasks сохраняет задачи из слайса в файл
func (ts *TaskStore) SaveTasks(tasks []Task) error {
	ts.mu.Lock()         // Блокируем на запись
	defer ts.mu.Unlock() // Обязательно разблокируем при выходе

	data, err := json.MarshalIndent(tasks, "", "   ")
	if err != nil {
		return err
	}
	return os.WriteFile(ts.filename, data, 0644)
}

// Загружает задачи из файла
func (ts *TaskStore) LoadTasks() ([]Task, error) {
	ts.mu.RLock() // Блокируем ТОЛЬКО для чтения
	defer ts.mu.RUnlock()

	data, err := os.ReadFile(ts.filename)
	if os.IsNotExist(err) {
		return []Task{}, nil // Если файла нет - возвращаем пустой список
	}
	if err != nil {
		return nil, err
	}

	// Пустой файл - это не ошибка, просто нет задач
	if len(strings.TrimSpace(string(data))) == 0 {
		return []Task{}, nil
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}
