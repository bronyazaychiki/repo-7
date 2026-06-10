package service

import (
	"fmt"
	"time"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/repositories"
)

type SubmissionRecordService struct {
	repo        *repository.SubmissionRecordRepository
	historyRepo *repository.OperationHistoryRepository
}

func NewSubmissionRecordService(
	repo *repository.SubmissionRecordRepository,
	historyRepo *repository.OperationHistoryRepository,
) *SubmissionRecordService {
	return &SubmissionRecordService{
		repo:        repo,
		historyRepo: historyRepo,
	}
}

func (s *SubmissionRecordService) Create(req *dto.SubmissionRecordCreate) (*models.SubmissionRecord, error) {
	record := &models.SubmissionRecord{
		Code:          req.Code,
		Name:          req.Name,
		Status:        models.SubmissionStatusDraft,
		Owner:         req.Owner,
		OutputSummary: req.OutputSummary,
		Remark:        req.Remark,
		PackageID:     req.PackageID,
	}
	err := s.repo.Create(record)
	return record, err
}

func (s *SubmissionRecordService) Update(id uint, req *dto.SubmissionRecordUpdate) (*models.SubmissionRecord, error) {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		record.Name = req.Name
	}
	if req.OutputSummary != "" {
		record.OutputSummary = req.OutputSummary
	}
	if req.Remark != "" {
		record.Remark = req.Remark
	}

	err = s.repo.Update(record)
	return record, err
}

func (s *SubmissionRecordService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *SubmissionRecordService) GetByID(id uint) (*models.SubmissionRecord, error) {
	return s.repo.FindByID(id)
}

func (s *SubmissionRecordService) GetByCode(code string) (*models.SubmissionRecord, error) {
	return s.repo.FindByCode(code)
}

func (s *SubmissionRecordService) List(page, pageSize int) ([]models.SubmissionRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.FindAll(page, pageSize)
}

func (s *SubmissionRecordService) ListByPackageID(packageID uint) ([]models.SubmissionRecord, error) {
	return s.repo.FindByPackageID(packageID)
}

func (s *SubmissionRecordService) Submit(id uint, operator string) error {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if record.Status != models.SubmissionStatusDraft {
		return fmt.Errorf("record must be in draft status to submit")
	}

	fromStatus := record.Status
	now := time.Now()
	record.Status = models.SubmissionStatusSubmitted
	record.SubmittedAt = &now

	err = s.repo.Update(record)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "submission_record",
		EntityID:   id,
		Action:     "submit",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.SubmissionStatusSubmitted),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *SubmissionRecordService) Accept(id uint, operator string) error {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if record.Status != models.SubmissionStatusSubmitted {
		return fmt.Errorf("record must be submitted before accepting")
	}

	fromStatus := record.Status
	record.Status = models.SubmissionStatusAccepted

	err = s.repo.Update(record)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "submission_record",
		EntityID:   id,
		Action:     "accept",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.SubmissionStatusAccepted),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *SubmissionRecordService) Reject(id uint, operator string, remark string) error {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if record.Status != models.SubmissionStatusSubmitted {
		return fmt.Errorf("record must be submitted before rejecting")
	}

	fromStatus := record.Status
	record.Status = models.SubmissionStatusRejected

	err = s.repo.Update(record)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "submission_record",
		EntityID:   id,
		Action:     "reject",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.SubmissionStatusRejected),
		Operator:   operator,
		Remark:     remark,
	}
	return s.historyRepo.Create(history)
}

type ProcessRecordService struct {
	repo        *repository.ProcessRecordRepository
	historyRepo *repository.OperationHistoryRepository
}

func NewProcessRecordService(
	repo *repository.ProcessRecordRepository,
	historyRepo *repository.OperationHistoryRepository,
) *ProcessRecordService {
	return &ProcessRecordService{
		repo:        repo,
		historyRepo: historyRepo,
	}
}

func (s *ProcessRecordService) Create(req *dto.ProcessRecordCreate) (*models.ProcessRecord, error) {
	record := &models.ProcessRecord{
		Code:       req.Code,
		Name:       req.Name,
		Status:     models.ProcessStatusPending,
		Owner:      req.Owner,
		InputList:  req.InputList,
		Remark:     req.Remark,
		PackageID:  req.PackageID,
	}
	err := s.repo.Create(record)
	return record, err
}

func (s *ProcessRecordService) Update(id uint, req *dto.ProcessRecordUpdate) (*models.ProcessRecord, error) {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		record.Name = req.Name
	}
	if req.InputList != "" {
		record.InputList = req.InputList
	}
	if req.ProcessResult != "" {
		record.ProcessResult = req.ProcessResult
	}
	if req.Remark != "" {
		record.Remark = req.Remark
	}

	err = s.repo.Update(record)
	return record, err
}

func (s *ProcessRecordService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *ProcessRecordService) GetByID(id uint) (*models.ProcessRecord, error) {
	return s.repo.FindByID(id)
}

func (s *ProcessRecordService) GetByCode(code string) (*models.ProcessRecord, error) {
	return s.repo.FindByCode(code)
}

func (s *ProcessRecordService) List(page, pageSize int) ([]models.ProcessRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.FindAll(page, pageSize)
}

func (s *ProcessRecordService) ListByPackageID(packageID uint) ([]models.ProcessRecord, error) {
	return s.repo.FindByPackageID(packageID)
}

func (s *ProcessRecordService) StartProcessing(id uint, operator string) error {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if record.Status != models.ProcessStatusPending {
		return fmt.Errorf("record must be in pending status to start processing")
	}

	fromStatus := record.Status
	record.Status = models.ProcessStatusProcessing

	err = s.repo.Update(record)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "process_record",
		EntityID:   id,
		Action:     "start_processing",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.ProcessStatusProcessing),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *ProcessRecordService) Complete(id uint, result string, operator string) error {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if record.Status != models.ProcessStatusProcessing {
		return fmt.Errorf("record must be in processing status to complete")
	}

	fromStatus := record.Status
	now := time.Now()
	record.Status = models.ProcessStatusCompleted
	record.ProcessResult = result
	record.CompletedAt = &now

	err = s.repo.Update(record)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "process_record",
		EntityID:   id,
		Action:     "complete",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.ProcessStatusCompleted),
		Operator:   operator,
		Remark:     result,
	}
	return s.historyRepo.Create(history)
}

func (s *ProcessRecordService) Fail(id uint, reason string, operator string) error {
	record, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if record.Status != models.ProcessStatusProcessing {
		return fmt.Errorf("record must be in processing status to fail")
	}

	fromStatus := record.Status
	record.Status = models.ProcessStatusFailed

	err = s.repo.Update(record)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "process_record",
		EntityID:   id,
		Action:     "fail",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.ProcessStatusFailed),
		Operator:   operator,
		Remark:     reason,
	}
	return s.historyRepo.Create(history)
}