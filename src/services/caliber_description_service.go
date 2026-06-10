package service

import (
	"errors"
	"fmt"
	"strings"
	"tax-review-api/src/config"
	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/repositories"
	"time"
)

type CaliberDescriptionService struct {
	repo        *repository.CaliberDescriptionRepository
	periodRepo  *repository.TaxPeriodRepository
	packageRepo *repository.DeclarationPackageRepository
	historyRepo *repository.OperationHistoryRepository
	config      *config.BusinessConfig
}

func NewCaliberDescriptionService(
	repo *repository.CaliberDescriptionRepository,
	periodRepo *repository.TaxPeriodRepository,
	packageRepo *repository.DeclarationPackageRepository,
	historyRepo *repository.OperationHistoryRepository,
	config *config.BusinessConfig,
) *CaliberDescriptionService {
	return &CaliberDescriptionService{
		repo:        repo,
		periodRepo:  periodRepo,
		packageRepo: packageRepo,
		historyRepo: historyRepo,
		config:      config,
	}
}

func (s *CaliberDescriptionService) Create(req *dto.CaliberDescriptionCreate) (*models.CaliberDescription, error) {
	caliber := &models.CaliberDescription{
		Code:           req.Code,
		Name:           req.Name,
		Status:         models.CaliberStatusDraft,
		Owner:          req.Owner,
		CaliberContent: req.CaliberContent,
		MatchRule:      req.MatchRule,
		Remark:         req.Remark,
		PackageID:      req.PackageID,
		PeriodID:       req.PeriodID,
	}
	err := s.repo.Create(caliber)
	return caliber, err
}

func (s *CaliberDescriptionService) Update(id uint, req *dto.CaliberDescriptionUpdate) (*models.CaliberDescription, error) {
	caliber, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		caliber.Name = req.Name
	}
	if req.CaliberContent != "" {
		caliber.CaliberContent = req.CaliberContent
	}
	if req.MatchRule != "" {
		caliber.MatchRule = req.MatchRule
	}
	if req.Remark != "" {
		caliber.Remark = req.Remark
	}

	err = s.repo.Update(caliber)
	return caliber, err
}

func (s *CaliberDescriptionService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *CaliberDescriptionService) GetByID(id uint) (*models.CaliberDescription, error) {
	return s.repo.FindByID(id)
}

func (s *CaliberDescriptionService) GetByCode(code string) (*models.CaliberDescription, error) {
	return s.repo.FindByCode(code)
}

func (s *CaliberDescriptionService) List(page, pageSize int) ([]models.CaliberDescription, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.FindAll(page, pageSize)
}

func (s *CaliberDescriptionService) BatchImport(req *dto.CaliberImportRequest) (*dto.CaliberImportResponse, error) {
	response := &dto.CaliberImportResponse{
		TotalRows: len(req.Items),
		Results:   make([]dto.CaliberImportResultItem, 0),
	}

	var successRows int
	var failedRows int
	var errorsList []string

	for i, item := range req.Items {
		resultItem := dto.CaliberImportResultItem{
			Row:     i + 1,
			Code:    item.Code,
			Success: false,
		}

		if err := s.validateImportItem(&item); err != nil {
			resultItem.Error = err.Error()
			failedRows++
			errorsList = append(errorsList, fmt.Sprintf("Row %d: %s", i+1, err.Error()))
		} else {
			caliber := &models.CaliberDescription{
				Code:           item.Code,
				Name:           item.Name,
				Status:         models.CaliberStatusDraft,
				Owner:          item.Owner,
				CaliberContent: item.CaliberContent,
				MatchRule:      item.MatchRule,
			}

			if item.PackageCode != "" {
				pkg, err := s.packageRepo.FindByCode(item.PackageCode)
				if err == nil {
					caliber.PackageID = &pkg.ID
				}
			}

			if item.PeriodCode != "" {
				period, err := s.periodRepo.FindByCode(item.PeriodCode)
				if err == nil {
					caliber.PeriodID = &period.ID
				}
			}

			if err := s.repo.Create(caliber); err != nil {
				resultItem.Error = err.Error()
				failedRows++
				errorsList = append(errorsList, fmt.Sprintf("Row %d: %s", i+1, err.Error()))
			} else {
				resultItem.Success = true
				successRows++

				history := &models.OperationHistory{
					Entity:   "caliber_description",
					EntityID: caliber.ID,
					Action:   "import_create",
					Operator: item.Owner,
					Remark:   fmt.Sprintf("Imported from batch, row %d", i+1),
				}
				s.historyRepo.Create(history)
			}
		}

		response.Results = append(response.Results, resultItem)
	}

	response.SuccessRows = successRows
	response.FailedRows = failedRows

	if len(errorsList) > 0 {
		response.Results[len(response.Results)-1].Error = strings.Join(errorsList, "; ")
	}

	return response, nil
}

func (s *CaliberDescriptionService) validateImportItem(item *dto.CaliberImportItem) error {
	if item.Code == "" {
		return errors.New("code is required")
	}
	if item.Name == "" {
		return errors.New("name is required")
	}
	if item.Owner == "" {
		return errors.New("owner is required")
	}

	exists, err := s.repo.ExistsByCode(item.Code)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("code %s already exists", item.Code)
	}

	if item.PeriodCode != "" {
		period, err := s.periodRepo.FindByCode(item.PeriodCode)
		if err != nil {
			return fmt.Errorf("period code %s not found", item.PeriodCode)
		}
		if period.Status == models.TaxPeriodStatusClosed {
			return fmt.Errorf("period %s is already closed", item.PeriodCode)
		}
	}

	return nil
}

func (s *CaliberDescriptionService) TransitionStatus(id uint, toStatus models.CaliberDescriptionStatus, operator string) error {
	caliber, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	fromStatus := caliber.Status

	if !s.isValidCaliberTransition(fromStatus, toStatus) {
		return fmt.Errorf("invalid status transition from %s to %s", fromStatus, toStatus)
	}

	if toStatus == models.CaliberStatusCompleted {
		if caliber.PeriodID != nil {
			period, err := s.periodRepo.FindByID(*caliber.PeriodID)
			if err != nil {
				return err
			}
			if period.Status == models.TaxPeriodStatusOccupied {
				return errors.New("cannot complete caliber check while period is occupied")
			}
		}
	}

	caliber.Status = toStatus
	err = s.repo.Update(caliber)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "caliber_description",
		EntityID:   id,
		Action:     "status_transition",
		FromStatus: string(fromStatus),
		ToStatus:   string(toStatus),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

var validCaliberTransitions = map[models.CaliberDescriptionStatus][]models.CaliberDescriptionStatus{
	models.CaliberStatusDraft:     {models.CaliberStatusPending},
	models.CaliberStatusPending:   {models.CaliberStatusVerified, models.CaliberStatusDraft},
	models.CaliberStatusVerified:  {models.CaliberStatusCompleted, models.CaliberStatusPending},
	models.CaliberStatusCompleted: {},
}

func (s *CaliberDescriptionService) isValidCaliberTransition(from, to models.CaliberDescriptionStatus) bool {
	allowedTargets, ok := validCaliberTransitions[from]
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

func (s *CaliberDescriptionService) CheckPeriodMismatch(caliberID uint) (*dto.PeriodMismatchCheckResult, error) {
	caliber, err := s.repo.FindByID(caliberID)
	if err != nil {
		return nil, err
	}

	result := &dto.PeriodMismatchCheckResult{
		CaliberID:   caliberID,
		CaliberCode: caliber.Code,
		HasMismatch: false,
	}

	if caliber.PeriodID == nil {
		return result, nil
	}

	period, err := s.periodRepo.FindByID(*caliber.PeriodID)
	if err != nil {
		return nil, err
	}

	if caliber.PackageID != nil {
		pkg, err := s.packageRepo.FindByID(*caliber.PackageID)
		if err != nil {
			return nil, err
		}

		if pkg.Period != "" {
			periodStart := period.PeriodStart.Format("2006-01")
			periodEnd := period.PeriodEnd.Format("2006-01")
			if pkg.Period != periodStart && pkg.Period != periodEnd {
				result.HasMismatch = true
				result.MismatchType = "period_range"
				result.Details = fmt.Sprintf("Package period %s does not match caliber period range %s to %s",
					pkg.Period, periodStart, periodEnd)
			}
		}
	}

	return result, nil
}

type PeriodMismatchCheckResult struct {
	CaliberID    uint
	CaliberCode  string
	HasMismatch  bool
	MismatchType string
	Details      string
}

func (s *CaliberDescriptionService) CreateReviewTaskForMismatch(caliberID uint, operator string) (*models.ExceptionEvent, error) {
	checkResult, err := s.CheckPeriodMismatch(caliberID)
	if err != nil {
		return nil, err
	}

	if !checkResult.HasMismatch {
		return nil, errors.New("no period mismatch found")
	}

	exception := &models.ExceptionEvent{
		Code:            fmt.Sprintf("EXC-CALIBER-MISMATCH-%d-%d", caliberID, time.Now().Unix()),
		Name:            fmt.Sprintf("口径期间错配异常 - %s", checkResult.CaliberCode),
		Status:          models.ExceptionStatusOpen,
		Owner:           operator,
		EventType:       models.ExceptionTypePeriodMismatch,
		Priority:        models.PriorityHigh,
		CaliberNote:     checkResult.Details,
		RiskLevel:       3,
		RiskExplanation: "期间错配可能导致税务申报错误，需要复核",
	}

	return exception, nil
}