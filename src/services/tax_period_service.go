package service

import (
	"errors"
	"fmt"
	"time"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/repositories"
)

type TaxPeriodService struct {
	repo        *repository.TaxPeriodRepository
	historyRepo *repository.OperationHistoryRepository
}

func NewTaxPeriodService(
	repo *repository.TaxPeriodRepository,
	historyRepo *repository.OperationHistoryRepository,
) *TaxPeriodService {
	return &TaxPeriodService{
		repo:        repo,
		historyRepo: historyRepo,
	}
}

func (s *TaxPeriodService) Create(req *dto.TaxPeriodCreate) (*models.TaxPeriod, error) {
	period := &models.TaxPeriod{
		Code:        req.Code,
		Name:        req.Name,
		Status:      models.TaxPeriodStatusOpen,
		Owner:       req.Owner,
		PeriodStart: req.PeriodStart,
		PeriodEnd:   req.PeriodEnd,
		InputList:   req.InputList,
		Remark:      req.Remark,
		ResourceLock: false,
	}
	err := s.repo.Create(period)
	return period, err
}

func (s *TaxPeriodService) Update(id uint, req *dto.TaxPeriodUpdate) (*models.TaxPeriod, error) {
	period, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		period.Name = req.Name
	}
	if !req.PeriodStart.IsZero() {
		period.PeriodStart = req.PeriodStart
	}
	if !req.PeriodEnd.IsZero() {
		period.PeriodEnd = req.PeriodEnd
	}
	if req.InputList != "" {
		period.InputList = req.InputList
	}
	if req.Remark != "" {
		period.Remark = req.Remark
	}

	err = s.repo.Update(period)
	return period, err
}

func (s *TaxPeriodService) Delete(id uint) error {
	period, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if period.ResourceLock {
		return errors.New("cannot delete period with active resource lock")
	}

	return s.repo.Delete(id)
}

func (s *TaxPeriodService) GetByID(id uint) (*models.TaxPeriod, error) {
	return s.repo.FindByID(id)
}

func (s *TaxPeriodService) GetByCode(code string) (*models.TaxPeriod, error) {
	return s.repo.FindByCode(code)
}

func (s *TaxPeriodService) List(page, pageSize int) ([]models.TaxPeriod, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.FindAll(page, pageSize)
}

func (s *TaxPeriodService) ListByStatus(status models.TaxPeriodStatus) ([]models.TaxPeriod, error) {
	return s.repo.FindByStatus(status)
}

func (s *TaxPeriodService) OccupyResource(id uint, operator string) error {
	period, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if period.Status == models.TaxPeriodStatusClosed {
		return errors.New("cannot occupy closed period")
	}

	overlapping, err := s.repo.FindOverlappingPeriods(period.PeriodStart, period.PeriodEnd, id)
	if err != nil {
		return err
	}

	for _, op := range overlapping {
		if op.ResourceLock {
			return fmt.Errorf("resource conflict: period %s (%s) is already occupied", op.Code, op.Name)
		}
	}

	period.ResourceLock = true
	period.Status = models.TaxPeriodStatusOccupied

	err = s.repo.Update(period)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "tax_period",
		EntityID:   id,
		Action:     "occupy_resource",
		FromStatus: string(models.TaxPeriodStatusOpen),
		ToStatus:   string(models.TaxPeriodStatusOccupied),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *TaxPeriodService) ReleaseResource(id uint, operator string) error {
	period, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if !period.ResourceLock {
		return errors.New("period is not currently occupied")
	}

	period.ResourceLock = false
	period.Status = models.TaxPeriodStatusOpen

	err = s.repo.Update(period)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "tax_period",
		EntityID:   id,
		Action:     "release_resource",
		FromStatus: string(models.TaxPeriodStatusOccupied),
		ToStatus:   string(models.TaxPeriodStatusOpen),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *TaxPeriodService) Close(id uint, operator string) error {
	period, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if period.ResourceLock {
		return errors.New("cannot close period while resource is locked")
	}

	fromStatus := period.Status
	period.Status = models.TaxPeriodStatusClosed

	err = s.repo.Update(period)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "tax_period",
		EntityID:   id,
		Action:     "close",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.TaxPeriodStatusClosed),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *TaxPeriodService) CheckResourceConflict(start, end time.Time) (*dto.ResourceConflictCheckResult, error) {
	occupied, err := s.repo.FindOccupiedInTimeWindow(start, end)
	if err != nil {
		return nil, err
	}

	result := &dto.ResourceConflictCheckResult{
		HasConflict: len(occupied) > 0,
		Conflicts:   make([]dto.ResourceConflictItem, 0),
		Suggestions: make([]dto.ResourceSuggestion, 0),
	}

	for _, period := range occupied {
		result.Conflicts = append(result.Conflicts, dto.ResourceConflictItem{
			PeriodCode: period.Code,
			PeriodName: period.Name,
			StartTime:  period.PeriodStart,
			EndTime:    period.PeriodEnd,
		})
	}

	if result.HasConflict {
		openPeriods, err := s.repo.FindByStatus(models.TaxPeriodStatusOpen)
		if err == nil {
			for _, op := range openPeriods {
				if !op.ResourceLock {
					result.Suggestions = append(result.Suggestions, dto.ResourceSuggestion{
						PeriodCode: op.Code,
						PeriodName: op.Name,
						StartTime:  op.PeriodStart,
						EndTime:    op.PeriodEnd,
						Reason:     "可用替代期间",
					})
				}
			}
		}
	}

	return result, nil
}

type ResourceConflictCheckResult struct {
	HasConflict bool
	Conflicts   []ResourceConflictItem
	Suggestions []ResourceSuggestion
}

type ResourceConflictItem struct {
	PeriodCode string
	PeriodName string
	StartTime  time.Time
	EndTime    time.Time
}

type ResourceSuggestion struct {
	PeriodCode string
	PeriodName string
	StartTime  time.Time
	EndTime    time.Time
	Reason     string
}