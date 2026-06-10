package service

import (
	"errors"
	"fmt"
	"tax-review-api/src/config"
	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/repositories"

	"gorm.io/gorm"
)

type DeclarationPackageService struct {
	repo           *repository.DeclarationPackageRepository
	attachmentRepo *repository.AttachmentMaterialRepository
	exceptionRepo  *repository.ExceptionEventRepository
	historyRepo    *repository.OperationHistoryRepository
	config         *config.BusinessConfig
}

func NewDeclarationPackageService(
	repo *repository.DeclarationPackageRepository,
	attachmentRepo *repository.AttachmentMaterialRepository,
	exceptionRepo *repository.ExceptionEventRepository,
	historyRepo *repository.OperationHistoryRepository,
	config *config.BusinessConfig,
) *DeclarationPackageService {
	return &DeclarationPackageService{
		repo:           repo,
		attachmentRepo: attachmentRepo,
		exceptionRepo:  exceptionRepo,
		historyRepo:    historyRepo,
		config:         config,
	}
}

var validTransitions = map[models.DeclarationPackageStatus][]models.DeclarationPackageStatus{
	models.StatusDraft:       {models.StatusCollecting},
	models.StatusCollecting:  {models.StatusReviewing, models.StatusDraft},
	models.StatusReviewing:   {models.StatusCaliberCheck, models.StatusCollecting},
	models.StatusCaliberCheck: {models.StatusPending, models.StatusReviewing},
	models.StatusPending:     {models.StatusClosed, models.StatusCaliberCheck},
	models.StatusClosed:      {models.StatusArchived},
	models.StatusArchived:    {},
}

func (s *DeclarationPackageService) Create(req *dto.DeclarationPackageCreate) (*models.DeclarationPackage, error) {
	pkg := &models.DeclarationPackage{
		Code:   req.Code,
		Name:   req.Name,
		Status: models.StatusDraft,
		Owner:  req.Owner,
		Period: req.Period,
		Remark: req.Remark,
	}
	err := s.repo.Create(pkg)
	return pkg, err
}

func (s *DeclarationPackageService) Update(id uint, req *dto.DeclarationPackageUpdate) (*models.DeclarationPackage, error) {
	pkg, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		pkg.Name = req.Name
	}
	if req.Owner != "" {
		pkg.Owner = req.Owner
	}
	if req.Period != "" {
		pkg.Period = req.Period
	}
	if req.Remark != "" {
		pkg.Remark = req.Remark
	}

	err = s.repo.Update(pkg)
	return pkg, err
}

func (s *DeclarationPackageService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *DeclarationPackageService) GetByID(id uint) (*models.DeclarationPackage, error) {
	return s.repo.FindByID(id)
}

func (s *DeclarationPackageService) GetByCode(code string) (*models.DeclarationPackage, error) {
	return s.repo.FindByCode(code)
}

func (s *DeclarationPackageService) List(page, pageSize int) ([]models.DeclarationPackage, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.FindAll(page, pageSize)
}

func (s *DeclarationPackageService) ListByStatus(status models.DeclarationPackageStatus) ([]models.DeclarationPackage, error) {
	return s.repo.FindByStatus(status)
}

func (s *DeclarationPackageService) ListByOwner(owner string) ([]models.DeclarationPackage, error) {
	return s.repo.FindByOwner(owner)
}

func (s *DeclarationPackageService) ListByPeriod(period string) ([]models.DeclarationPackage, error) {
	return s.repo.FindByPeriod(period)
}

func (s *DeclarationPackageService) TransitionStatus(id uint, req *dto.StatusTransitionRequest) error {
	pkg, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	fromStatus := pkg.Status
	toStatus := models.DeclarationPackageStatus(req.ToStatus)

	if !s.isValidTransition(fromStatus, toStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", fromStatus, toStatus)
	}

	if toStatus == models.StatusArchived {
		if err := s.checkCanArchive(pkg); err != nil {
			return err
		}
	}

	pkg.Status = toStatus
	err = s.repo.Update(pkg)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "declaration_package",
		EntityID:   id,
		Action:     "status_transition",
		FromStatus: string(fromStatus),
		ToStatus:   string(toStatus),
		Operator:   req.Operator,
		Remark:     req.Remark,
	}
	return s.historyRepo.Create(history)
}

func (s *DeclarationPackageService) isValidTransition(from, to models.DeclarationPackageStatus) bool {
	allowedTargets, ok := validTransitions[from]
	if !ok {
		return false
	}
	for _, target := range allowedTargets {
		if target == to {
			return true
		}
	}
	return false
}

func (s *DeclarationPackageService) checkCanArchive(pkg *models.DeclarationPackage) error {
	highRiskExceptions, err := s.exceptionRepo.FindHighRiskEvents(3)
	if err != nil {
		return err
	}

	for _, ex := range highRiskExceptions {
		if ex.PackageID != nil && *ex.PackageID == pkg.ID {
			return errors.New("cannot archive: package has high priority unresolved exceptions")
		}
	}

	missingAttachments, err := s.attachmentRepo.FindByPackageID(pkg.ID)
	if err != nil {
		return err
	}

	for _, att := range missingAttachments {
		if att.Status == models.AttachmentStatusMissing && att.MissingHours > s.config.AttachmentMissingThresholdHours {
			return fmt.Errorf("cannot archive: attachment %s has been missing for %d hours exceeding threshold %d",
				att.Code, att.MissingHours, s.config.AttachmentMissingThresholdHours)
		}
	}

	return nil
}

func (s *DeclarationPackageService) GetStatusOptions(currentStatus models.DeclarationPackageStatus) []models.DeclarationPackageStatus {
	return validTransitions[currentStatus]
}

func (s *DeclarationPackageService) GetOperationHistory(id uint) ([]models.OperationHistory, error) {
	return s.historyRepo.FindByEntity("declaration_package", id)
}