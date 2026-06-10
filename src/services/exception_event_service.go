package service

import (
	"fmt"
	"time"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/repositories"
)

type ExceptionEventService struct {
	repo        *repository.ExceptionEventRepository
	historyRepo *repository.OperationHistoryRepository
}

func NewExceptionEventService(
	repo *repository.ExceptionEventRepository,
	historyRepo *repository.OperationHistoryRepository,
) *ExceptionEventService {
	return &ExceptionEventService{
		repo:        repo,
		historyRepo: historyRepo,
	}
}

func (s *ExceptionEventService) Create(req *dto.ExceptionEventCreate) (*models.ExceptionEvent, error) {
	priority := models.PriorityMedium
	if req.Priority != "" {
		priority = models.ExceptionPriority(req.Priority)
	}

	event := &models.ExceptionEvent{
		Code:            req.Code,
		Name:            req.Name,
		Status:          models.ExceptionStatusOpen,
		Owner:           req.Owner,
		EventType:       models.ExceptionEventType(req.EventType),
		Priority:        priority,
		CaliberNote:     req.CaliberNote,
		RiskLevel:       req.RiskLevel,
		RiskExplanation: req.RiskExplanation,
		Remark:          req.Remark,
		PackageID:       req.PackageID,
		AttachmentID:    req.AttachmentID,
	}
	err := s.repo.Create(event)
	return event, err
}

func (s *ExceptionEventService) Update(id uint, req *dto.ExceptionEventUpdate) (*models.ExceptionEvent, error) {
	event, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		event.Name = req.Name
	}
	if req.Priority != "" {
		event.Priority = models.ExceptionPriority(req.Priority)
	}
	if req.CaliberNote != "" {
		event.CaliberNote = req.CaliberNote
	}
	if req.RiskLevel > 0 {
		event.RiskLevel = req.RiskLevel
	}
	if req.RiskExplanation != "" {
		event.RiskExplanation = req.RiskExplanation
	}
	if req.Remark != "" {
		event.Remark = req.Remark
	}

	err = s.repo.Update(event)
	return event, err
}

func (s *ExceptionEventService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *ExceptionEventService) GetByID(id uint) (*models.ExceptionEvent, error) {
	return s.repo.FindByID(id)
}

func (s *ExceptionEventService) GetByCode(code string) (*models.ExceptionEvent, error) {
	return s.repo.FindByCode(code)
}

func (s *ExceptionEventService) List(page, pageSize int) ([]models.ExceptionEvent, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.FindAll(page, pageSize)
}

func (s *ExceptionEventService) ListByPackageID(packageID uint) ([]models.ExceptionEvent, error) {
	return s.repo.FindByPackageID(packageID)
}

func (s *ExceptionEventService) ListByStatus(status models.ExceptionEventStatus) ([]models.ExceptionEvent, error) {
	return s.repo.FindByStatus(status)
}

func (s *ExceptionEventService) ListByEventType(eventType models.ExceptionEventType) ([]models.ExceptionEvent, error) {
	return s.repo.FindByEventType(eventType)
}

func (s *ExceptionEventService) ListByPriority(priority models.ExceptionPriority) ([]models.ExceptionEvent, error) {
	return s.repo.FindByPriority(priority)
}

func (s *ExceptionEventService) ListHighRisk(minRiskLevel int) ([]models.ExceptionEvent, error) {
	return s.repo.FindHighRiskEvents(minRiskLevel)
}

func (s *ExceptionEventService) StartHandling(id uint, operator string) error {
	event, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if event.Status != models.ExceptionStatusOpen {
		return fmt.Errorf("exception must be in open status to start handling")
	}

	fromStatus := event.Status
	event.Status = models.ExceptionStatusHandling

	err = s.repo.Update(event)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "exception_event",
		EntityID:   id,
		Action:     "start_handling",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.ExceptionStatusHandling),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *ExceptionEventService) Resolve(id uint, operator string) error {
	event, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if event.Status != models.ExceptionStatusHandling {
		return fmt.Errorf("exception must be in handling status to resolve")
	}

	fromStatus := event.Status
	now := time.Now()
	event.Status = models.ExceptionStatusResolved
	event.ResolvedAt = &now

	err = s.repo.Update(event)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "exception_event",
		EntityID:   id,
		Action:     "resolve",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.ExceptionStatusResolved),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *ExceptionEventService) Close(id uint, req *dto.ExceptionCloseRequest) error {
	event, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if event.Status != models.ExceptionStatusResolved {
		return fmt.Errorf("exception must be resolved before closing")
	}

	fromStatus := event.Status
	event.Status = models.ExceptionStatusClosed

	err = s.repo.Update(event)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "exception_event",
		EntityID:   id,
		Action:     "close",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.ExceptionStatusClosed),
		Operator:   req.Operator,
		Remark:     req.Remark,
	}
	return s.historyRepo.Create(history)
}

func (s *ExceptionEventService) ForceClose(id uint, req *dto.ExceptionCloseRequest) error {
	event, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	fromStatus := event.Status
	now := time.Now()
	event.Status = models.ExceptionStatusClosed
	event.ResolvedAt = &now

	err = s.repo.Update(event)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "exception_event",
		EntityID:   id,
		Action:     "force_close",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.ExceptionStatusClosed),
		Operator:   req.Operator,
		Remark:     fmt.Sprintf("Force closed: %s", req.Remark),
	}
	return s.historyRepo.Create(history)
}

func (s *ExceptionEventService) GetOperationHistory(id uint) ([]models.OperationHistory, error) {
	return s.historyRepo.FindByEntity("exception_event", id)
}