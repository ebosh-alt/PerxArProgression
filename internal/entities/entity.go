package entities

import "time"

type Status string

const (
	StatusQueued     Status = "В очереди"
	StatusInProgress Status = "В процессе"
	StatusDone       Status = "Завершена"
)

// ProgressionTask представляет задачу по вычислению арифметической прогрессии
type ProgressionTask struct {
	ID               int64      `json:"id"`                    // Уникальный идентификатор
	QueuePosition    int        `json:"queue_position"`        // Позиция в очереди
	N                int        `json:"n"`                     // Кол-во элементов
	D                float64    `json:"d"`                     // Дельта между элементами
	N1               float64    `json:"n1"`                    // Стартовое значение
	IntervalSeconds  float64    `json:"interval_seconds"`      // Интервал между вычислениями
	TTLSeconds       float64    `json:"ttl_seconds"`           // Время хранения после завершения
	Status           Status     `json:"status"`                // Текущий статус задачи
	CurrentIteration int        `json:"current_iteration"`     // Сколько уже итераций выполнено
	LastValue        float64    `json:"-"`                     // Последнее вычисленное значение (не отражается в API)
	EnqueuedAt       time.Time  `json:"enqueued_at"`           // Когда поставлена в очередь
	StartedAt        *time.Time `json:"started_at,omitempty"`  // Когда началась (если началась)
	FinishedAt       *time.Time `json:"finished_at,omitempty"` // Когда завершилась (если завершилась)
}
