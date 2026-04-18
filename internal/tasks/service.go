package tasks

import (
	"errors"
	"strings"
	"time"

	"aizen/internal/models"

	"gorm.io/gorm"
)

const (
	statusPending = "pending"
	statusDone    = "done"
)

type CreateTaskInput struct {
	Title           string
	Priority        int
	Importance      int
	EstimateMinutes int
	Category        string
	DueDate         *time.Time
}

type Service struct {
	DB *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{DB: db}
}

func (s *Service) CreateTask(input CreateTaskInput) (*models.Task, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, errors.New("task title cannot be empty")
	}

	title = strings.Join(strings.Fields(title), " ")
	normalized := strings.ToLower(title)

	var existing models.Task
	err := s.DB.
		Where("LOWER(TRIM(title)) = ?", normalized).
		Where("status = ?", statusPending).
		First(&existing).Error
	if err == nil {
		return nil, errors.New("task already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	task := &models.Task{
		Title:           title,
		Status:          statusPending,
		Priority:        input.Priority,
		Importance:      input.Importance,
		EstimateMinutes: input.EstimateMinutes,
		Category:        strings.TrimSpace(input.Category),
		DueDate:         input.DueDate,
		CreatedAt:       time.Now(),
	}

	if err := s.DB.Create(task).Error; err != nil {
		return nil, err
	}

	return task, nil
}

func (s *Service) CompleteTask(id int) error {
	var task models.Task

	if err := s.DB.First(&task, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("task not found")
		}
		return err
	}

	now := time.Now()
	task.Status = statusDone
	task.CompletedAt = &now

	return s.DB.Save(&task).Error
}

func (s *Service) GetPendingTasks() ([]models.Task, error) {
	var tasks []models.Task

	err := s.DB.
		Where("status = ?", statusPending).
		Order("CASE WHEN due_date IS NULL THEN 1 ELSE 0 END").
		Order("due_date ASC").
		Order("priority DESC").
		Order("importance DESC").
		Order("created_at ASC").
		Find(&tasks).Error

	return tasks, err
}

func (s *Service) GetTodayTasks(limit int) ([]models.Task, error) {
	var tasks []models.Task

	query := s.DB.
		Where("status = ?", statusPending).
		Order("CASE WHEN due_date IS NULL THEN 1 ELSE 0 END").
		Order("due_date ASC").
		Order("priority DESC").
		Order("importance DESC").
		Order("created_at ASC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&tasks).Error

	return tasks, err
}

func (s *Service) DeleteTask(id int) error {
	return s.DB.Delete(&models.Task{}, id).Error
}
