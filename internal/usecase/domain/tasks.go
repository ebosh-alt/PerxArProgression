package domain

import (
	"ar-progression/internal/entities"
	"context"
	"errors"
	"go.uber.org/zap"
	"time"
)

// Enqueue — ставит задачу в очередь
func (u *Usecase) Enqueue(ctx context.Context, n int, d, n1, intervalSec, ttlSec float64) (int64, error) {
	if err := validateTaskParams(n, intervalSec, ttlSec); err != nil {
		return 0, err
	}

	task := &entities.ProgressionTask{
		N:                n,
		D:                d,
		N1:               n1,
		IntervalSeconds:  intervalSec,
		TTLSeconds:       ttlSec,
		Status:           entities.StatusQueued,
		CurrentIteration: 0,
		LastValue:        n1,
		EnqueuedAt:       time.Now(),
	}

	id, err := u.repo.CreateTask(task)
	if err != nil {
		return 0, err
	}
	task.ID = id

	select {
	case u.enqueueCh <- task:
		return id, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

// List — получить список задач
func (u *Usecase) List(ctx context.Context) ([]*entities.ProgressionTask, error) {
	progTasks, err := u.repo.GetTasks()
	if err != nil {
		u.log.Error("failed to list tasks", zap.Error(err))
		return nil, err
	}
	return progTasks, nil
}

// startProgressionDispatcher — диспетчер, запускающий задачи с ограничением по concurrency
func (u *Usecase) startProgressionDispatcher(ctx context.Context, maxConcurrency int) {
	sem := make(chan struct{}, maxConcurrency)

	u.log.Info("dispatcher started", zap.Int("max_concurrency", maxConcurrency))

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			u.log.Info("dispatcher stopped")
			return
		case now := <-ticker.C:
			_ = u.repo.DeleteExpired(now)
		case task, ok := <-u.progressionQueue:
			if !ok {
				u.log.Info("progression queue closed")
				return
			}
			if task == nil {
				continue
			}
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			go u.executeTask(ctx, task, sem)
		}
	}
}

// executeTask — обработка одной задачи
func (u *Usecase) executeTask(ctx context.Context, task *entities.ProgressionTask, sem chan struct{}) {
	defer func() { <-sem }()

	started := time.Now()
	task.Status = entities.StatusInProgress
	task.StartedAt = &started
	_ = u.repo.UpdateTask(task)

	val := task.N1
	interval := durationFromSeconds(task.IntervalSeconds)
	for i := 1; i <= task.N; i++ {
		if interval > 0 {
			select {
			case <-ctx.Done():
				u.log.Info("task execution interrupted", zap.Int64("id", task.ID))
				return
			case <-time.After(interval):
			}
		}
		val += task.D
		task.LastValue = val
		task.CurrentIteration = i
		_ = u.repo.UpdateTask(task)
	}

	done := time.Now()
	task.Status = entities.StatusDone
	task.FinishedAt = &done
	_ = u.repo.UpdateTask(task)

	u.log.Info("task completed", zap.Int64("id", task.ID))
}

func durationFromSeconds(seconds float64) time.Duration {
	if seconds <= 0 {
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}

func (u *Usecase) bufferTasks(ctx context.Context) {
	defer close(u.progressionQueue)

	var queue []*entities.ProgressionTask
	for {
		var (
			next *entities.ProgressionTask
			out  chan<- *entities.ProgressionTask
		)
		if len(queue) > 0 {
			next = queue[0]
			out = u.progressionQueue
		}

		select {
		case task := <-u.enqueueCh:
			if task != nil {
				queue = append(queue, task)
			}
		case out <- next:
			queue = queue[1:]
		case <-ctx.Done():
			return
		}
	}
}

func validateTaskParams(n int, intervalSec, ttlSec float64) error {
	switch {
	case n <= 0:
		return errors.New("n must be a positive integer")
	case intervalSec <= 0:
		return errors.New("interval_seconds must be a positive number")
	case ttlSec <= 0:
		return errors.New("ttl_seconds must be a positive number")
	default:
		return nil
	}
}
