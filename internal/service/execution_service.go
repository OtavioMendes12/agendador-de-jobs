package service

import (
	"cron-service/internal/domain"
)

type ExecutionService struct {
	execRepo domain.ExecutionRepository
}

func NewExecutionService(execRepo domain.ExecutionRepository) *ExecutionService {
	return &ExecutionService{
		execRepo: execRepo,
	}
}

func (s *ExecutionService) GetByJobID(jobID int64, limit, offset int) ([]*domain.Execution, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	return s.execRepo.GetByJobID(jobID, limit, offset)
}

func (s *ExecutionService) GetRecent(limit int) ([]*domain.Execution, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	return s.execRepo.GetRecent(limit)
}

func (s *ExecutionService) GetByID(id int64) (*domain.Execution, error) {
	return s.execRepo.GetByID(id)
}
