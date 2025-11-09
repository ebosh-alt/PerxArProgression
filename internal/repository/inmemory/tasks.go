package inmemory

import (
	"ar-progression/internal/entities"
	"errors"
	"sort"
	"time"
)

func (r *RepoMemory) CreateTask(task *entities.ProgressionTask) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextID++
	task.ID = r.nextID
	r.tasks[task.ID] = task

	return task.ID, nil
}

func (r *RepoMemory) UpdateTask(task *entities.ProgressionTask) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.tasks[task.ID]; !ok {
		return errors.New("task not found")
	}

	r.tasks[task.ID] = task
	return nil
}

func (r *RepoMemory) GetTasks() ([]*entities.ProgressionTask, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tasks := make([]*entities.ProgressionTask, 0, len(r.tasks))
	for _, task := range r.tasks {
		clone := *task
		tasks = append(tasks, &clone)
	}

	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].EnqueuedAt.Equal(tasks[j].EnqueuedAt) {
			return tasks[i].ID < tasks[j].ID
		}
		return tasks[i].EnqueuedAt.Before(tasks[j].EnqueuedAt)
	})

	position := 0
	for _, task := range tasks {
		if task.Status == entities.StatusDone {
			task.QueuePosition = 0
			continue
		}
		position++
		task.QueuePosition = position
	}

	return tasks, nil
}

func (r *RepoMemory) DeleteExpired(before time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id, task := range r.tasks {
		if task.FinishedAt != nil &&
			task.FinishedAt.Add(durationFromSeconds(task.TTLSeconds)).Before(before) {
			delete(r.tasks, id)
		}
	}
	return nil
}

func durationFromSeconds(seconds float64) time.Duration {
	if seconds <= 0 {
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}
