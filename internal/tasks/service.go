// Слой бизнес-логики
package tasks

import (
	"context"
	"sync"
)

type Service struct {
	store *TaskStore

	mu     sync.RWMutex
	tasks  []Task
	nextID int
}

func NewService(ctx context.Context, store *TaskStore) (*Service, error) {
	loaded, err := store.LoadTasks(ctx)
	if err != nil {
		return nil, err
	}

	return &Service{
		store:  store,
		tasks:  loaded,
		nextID: calcNextID(loaded),
	}, nil
}

//...

func calcNextID(ts []Task) int {
	maxID := 0
	for _, t := range ts {
		for t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}
