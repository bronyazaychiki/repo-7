package service

import (
	"errors"
	"fmt"
	"tax-review-api/src/config"
	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/repositories"
	"time"
)

type AttachmentMaterialService struct {
	repo          *repository.AttachmentMaterialRepository
	packageRepo   *repository.DeclarationPackageRepository
	exceptionRepo *repository.ExceptionEventRepository
	historyRepo   *repository.OperationHistoryRepository
	config        *config.BusinessConfig
}

func NewAttachmentMaterialService(
	repo *repository.AttachmentMaterialRepository,
	packageRepo *repository.DeclarationPackageRepository,
	exceptionRepo *repository.ExceptionEventRepository,
	historyRepo *repository.OperationHistoryRepository,
	config *config.BusinessConfig,
) *AttachmentMaterialService {
	return &AttachmentMaterialService{
		repo:          repo,
		packageRepo:   packageRepo,
		exceptionRepo: exceptionRepo,
		historyRepo:   historyRepo,
		config:        config,
	}
}

func (s *AttachmentMaterialService) Create(req *dto.AttachmentMaterialCreate) (*models.AttachmentMaterial, error) {
	attachment := &models.AttachmentMaterial{
		Code:     req.Code,
		Name:     req.Name,
		Status:   models.AttachmentStatusPending,
		Owner:    req.Owner,
		Period:   req.Period,
		FilePath: req.FilePath,
		FileSize: req.FileSize,
		Remark:   req.Remark,
		PackageID: req.PackageID,
	}
	err := s.repo.Create(attachment)
	return attachment, err
}

func (s *AttachmentMaterialService) Update(id uint, req *dto.AttachmentMaterialUpdate) (*models.AttachmentMaterial, error) {
	attachment, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		attachment.Name = req.Name
	}
	if req.FilePath != "" {
		attachment.FilePath = req.FilePath
	}
	if req.FileSize > 0 {
		attachment.FileSize = req.FileSize
	}
	if req.Remark != "" {
		attachment.Remark = req.Remark
	}

	err = s.repo.Update(attachment)
	return attachment, err
}

func (s *AttachmentMaterialService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *AttachmentMaterialService) GetByID(id uint) (*models.AttachmentMaterial, error) {
	return s.repo.FindByID(id)
}

func (s *AttachmentMaterialService) GetByCode(code string) (*models.AttachmentMaterial, error) {
	return s.repo.FindByCode(code)
}

func (s *AttachmentMaterialService) List(page, pageSize int) ([]models.AttachmentMaterial, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.FindAll(page, pageSize)
}

func (s *AttachmentMaterialService) ListByPackageID(packageID uint) ([]models.AttachmentMaterial, error) {
	return s.repo.FindByPackageID(packageID)
}

func (s *AttachmentMaterialService) ListByStatus(status models.AttachmentMaterialStatus) ([]models.AttachmentMaterial, error) {
	return s.repo.FindByStatus(status)
}

func (s *AttachmentMaterialService) MarkAsUploaded(id uint, operator string) error {
	attachment, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	now := time.Now()
	attachment.Status = models.AttachmentStatusUploaded
	attachment.UploadedAt = &now

	err = s.repo.Update(attachment)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "attachment_material",
		EntityID:   id,
		Action:     "mark_uploaded",
		FromStatus: string(models.AttachmentStatusPending),
		ToStatus:   string(models.AttachmentStatusUploaded),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *AttachmentMaterialService) MarkAsVerified(id uint, operator string) error {
	attachment, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	now := time.Now()
	attachment.Status = models.AttachmentStatusVerified
	attachment.VerifiedAt = &now

	err = s.repo.Update(attachment)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "attachment_material",
		EntityID:   id,
		Action:     "mark_verified",
		FromStatus: string(attachment.Status),
		ToStatus:   string(models.AttachmentStatusVerified),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *AttachmentMaterialService) MarkAsMissing(id uint, operator string) error {
	attachment, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	attachment.Status = models.AttachmentStatusMissing
	attachment.MissingHours = 0

	err = s.repo.Update(attachment)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "attachment_material",
		EntityID:   id,
		Action:     "mark_missing",
		FromStatus: string(attachment.Status),
		ToStatus:   string(models.AttachmentStatusMissing),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *AttachmentMaterialService) CheckMissingExceptions(req *dto.AttachmentMissingCheckRequest) (*dto.AttachmentMissingCheckResponse, error) {
	thresholdHours := req.ThresholdHours
	if thresholdHours <= 0 {
		thresholdHours = s.config.AttachmentMissingThresholdHours
	}

	thresholdCount := req.ThresholdCount
	if thresholdCount <= 0 {
		thresholdCount = s.config.AttachmentMissingThresholdCount
	}

	missingAttachments, err := s.repo.FindByStatus(models.AttachmentStatusMissing)
	if err != nil {
		return nil, err
	}

	response := &dto.AttachmentMissingCheckResponse{
		TotalChecked: len(missingAttachments),
		Exceptions:   make([]dto.AttachmentMissingException, 0),
	}

	now := time.Now()
	for _, att := range missingAttachments {
		missingHours := int(now.Sub(att.CreatedAt).Hours())
		s.repo.UpdateMissingHours(att.ID, missingHours)

		exception := dto.AttachmentMissingException{
			AttachmentCode: att.Code,
			AttachmentName: att.Name,
			MissingHours:   missingHours,
		}

		if att.PackageID != nil {
			pkg, err := s.packageRepo.FindByID(*att.PackageID)
			if err == nil {
				exception.PackageCode = pkg.Code
			}
		}

		riskLevel, riskExplanation := s.calculateRiskLevel(missingHours, thresholdHours, thresholdCount)
		exception.RiskLevel = riskLevel
		exception.RiskExplanation = riskExplanation

		if riskLevel >= 3 {
			response.HighRiskCount++
			s.createHighPriorityException(&att, missingHours, riskExplanation)
		}

		response.Exceptions = append(response.Exceptions, exception)
	}

	response.MissingCount = len(missingAttachments)
	return response, nil
}

func (s *AttachmentMaterialService) calculateRiskLevel(missingHours, thresholdHours, thresholdCount int) (int, string) {
	if missingHours > thresholdHours*2 {
		return 4, fmt.Sprintf("附件缺失超过%d小时，严重超标（阈值%d小时），禁止归档", missingHours, thresholdHours)
	}
	if missingHours > thresholdHours {
		return 3, fmt.Sprintf("附件缺失%d小时，超过阈值%d小时，生成高优先级异常", missingHours, thresholdHours)
	}
	if missingHours > thresholdHours/2 {
		return 2, fmt.Sprintf("附件缺失%d小时，接近阈值%d小时，需要关注", missingHours, thresholdHours)
	}
	return 1, fmt.Sprintf("附件缺失%d小时，在正常范围内", missingHours)
}

func (s *AttachmentMaterialService) createHighPriorityException(attachment *models.AttachmentMaterial, missingHours int, explanation string) error {
	existingExceptions, err := s.exceptionRepo.FindByAttachmentID(attachment.ID)
	if err != nil {
		return err
	}

	for _, ex := range existingExceptions {
		if ex.EventType == models.ExceptionTypeAttachmentMissing && ex.Status != models.ExceptionStatusClosed {
			return nil
		}
	}

	exception := &models.ExceptionEvent{
		Code:            fmt.Sprintf("EXC-ATT-MISS-%d", attachment.ID),
		Name:            fmt.Sprintf("附件缺失异常 - %s", attachment.Name),
		Status:          models.ExceptionStatusOpen,
		Owner:           attachment.Owner,
		EventType:       models.ExceptionTypeAttachmentMissing,
		Priority:        models.PriorityHigh,
		RiskLevel:       3,
		RiskExplanation: explanation,
		AttachmentID:    &attachment.ID,
		PackageID:       attachment.PackageID,
	}

	return s.exceptionRepo.Create(exception)
}

func (s *AttachmentMaterialService) TransitionStatus(id uint, toStatus models.AttachmentMaterialStatus, operator string) error {
	attachment, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	fromStatus := attachment.Status

	if !s.isValidAttachmentTransition(fromStatus, toStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", fromStatus, toStatus)
	}

	if toStatus == models.AttachmentStatusException {
		return errors.New("cannot manually set status to exception, use check missing exceptions API")
	}

	attachment.Status = toStatus

	switch toStatus {
	case models.AttachmentStatusUploaded:
		now := time.Now()
		attachment.UploadedAt = &now
	case models.AttachmentStatusVerified:
		now := time.Now()
		attachment.VerifiedAt = &now
	}

	err = s.repo.Update(attachment)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "attachment_material",
		EntityID:   id,
		Action:     "status_transition",
		FromStatus: string(fromStatus),
		ToStatus:   string(toStatus),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

var validAttachmentTransitions = map[models.AttachmentMaterialStatus][]models.AttachmentMaterialStatus{
	models.AttachmentStatusPending:   {models.AttachmentStatusUploaded, models.AttachmentStatusMissing},
	models.AttachmentStatusUploaded:  {models.AttachmentStatusVerified, models.AttachmentStatusMissing, models.AttachmentStatusPending},
	models.AttachmentStatusVerified:  {models.AttachmentStatusMissing, models.AttachmentStatusPending},
	models.AttachmentStatusMissing:   {models.AttachmentStatusUploaded, models.AttachmentStatusException},
	models.AttachmentStatusException: {models.AttachmentStatusUploaded},
}

func (s *AttachmentMaterialService) isValidAttachmentTransition(from, to models.AttachmentMaterialStatus) bool {
	allowedTargets, ok := validAttachmentTransitions[from]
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