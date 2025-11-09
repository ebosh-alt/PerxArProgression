package gin

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type enqueueRequest struct {
	N               int     `json:"n"`
	D               float64 `json:"d"`
	N1              float64 `json:"n1"`
	IntervalSeconds float64 `json:"interval_seconds"`
	TTLSeconds      float64 `json:"ttl_seconds"`
}

// EnqueueTask
// @Summary Добавить задачу прогрессии
// @Tags Tasks
// @Accept json
// @Produce json
// @Param task body enqueueRequest true "Задача"
// @Success 202 {object} map[string]string
// @Failure 400,500 {object} map[string]string
// @Router /tasks [post]
func (s *Server) EnqueueTask(c *gin.Context) {
	var req enqueueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := req.validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := s.usecase.Enqueue(c.Request.Context(), req.N, req.D, req.N1, req.IntervalSeconds, req.TTLSeconds)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"id": strconv.FormatInt(id, 10)})
}

// ListTasks
// @Summary Получить список задач
// @Tags Tasks
// @Produce json
// @Success 200 {array} entities.ProgressionTask
// @Failure 500 {object} map[string]string
// @Router /tasks [get]
func (s *Server) ListTasks(c *gin.Context) {
	tasks, err := s.usecase.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tasks)
}

func (r *enqueueRequest) validate() error {
	switch {
	case r.N <= 0:
		return errors.New("n must be a positive integer")
	case r.IntervalSeconds <= 0 || math.IsNaN(r.IntervalSeconds) || math.IsInf(r.IntervalSeconds, 0):
		return errors.New("interval_seconds must be a positive number")
	case r.TTLSeconds <= 0 || math.IsNaN(r.TTLSeconds) || math.IsInf(r.TTLSeconds, 0):
		return errors.New("ttl_seconds must be a positive number")
	default:
		return nil
	}
}
