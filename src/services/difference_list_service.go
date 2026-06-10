package service

import (
	"fmt"
	"time"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/repositories"
)

type DifferenceListService struct {
	repo        *repository.DifferenceListRepository
	historyRepo *repository.OperationHistoryRepository
}

func NewDifferenceListService(
	repo *repository.DifferenceListRepository,
	historyRepo *repository.OperationHistoryRepository,
) *DifferenceListService {
	return &DifferenceListService{
		repo:        repo,
		historyRepo: historyRepo,
	}
}

func (s *DifferenceListService) Create(req *dto.DifferenceListCreate) (*models.DifferenceList, error) {
	diff := &models.DifferenceList{
		Code:            req.Code,
		Name:            req.Name,
		Status:          models.DifferenceStatusOpen,
		Owner:           req.Owner,
		DifferenceType:  req.DifferenceType,
		DifferenceValue: req.DifferenceValue,
		AttachmentPack:  req.AttachmentPack,
		Remark:          req.Remark,
		PackageID:       req.PackageID,
		CloseType:       models.CloseTypeNormal,
	}
	err := s.repo.Create(diff)
	return diff, err
}

func (s *DifferenceListService) Update(id uint, req *dto.DifferenceListUpdate) (*models.DifferenceList, error) {
	diff, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		diff.Name = req.Name
	}
	if req.DifferenceType != "" {
		diff.DifferenceType = req.DifferenceType
	}
	if req.DifferenceValue != 0 {
		diff.DifferenceValue = req.DifferenceValue
	}
	if req.AttachmentPack != "" {
		diff.AttachmentPack = req.AttachmentPack
	}
	if req.Remark != "" {
		diff.Remark = req.Remark
	}

	err = s.repo.Update(diff)
	return diff, err
}

func (s *DifferenceListService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *DifferenceListService) GetByID(id uint) (*models.DifferenceList, error) {
	return s.repo.FindByID(id)
}

func (s *DifferenceListService) GetByCode(code string) (*models.DifferenceList, error) {
	return s.repo.FindByCode(code)
}

func (s *DifferenceListService) List(page, pageSize int) ([]models.DifferenceList, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.FindAll(page, pageSize)
}

func (s *DifferenceListService) ListByPackageID(packageID uint) ([]models.DifferenceList, error) {
	return s.repo.FindByPackageID(packageID)
}

func (s *DifferenceListService) ListByStatus(status models.DifferenceListStatus) ([]models.DifferenceList, error) {
	return s.repo.FindByStatus(status)
}

func (s *DifferenceListService) Resolve(id uint, closeType models.DifferenceCloseType, operator string) error {
	diff, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	fromStatus := diff.Status

	if diff.Status == models.DifferenceStatusClosed {
		return fmt.Errorf("difference already closed")
	}

	now := time.Now()
	diff.Status = models.DifferenceStatusResolved
	diff.CloseType = closeType
	diff.ResolvedAt = &now

	err = s.repo.Update(diff)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "difference_list",
		EntityID:   id,
		Action:     "resolve",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.DifferenceStatusResolved),
		Operator:   operator,
		Remark:     fmt.Sprintf("Close type: %s", closeType),
	}
	return s.historyRepo.Create(history)
}

func (s *DifferenceListService) Close(id uint, operator string) error {
	diff, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	fromStatus := diff.Status

	if diff.Status != models.DifferenceStatusResolved {
		return fmt.Errorf("difference must be resolved before closing")
	}

	diff.Status = models.DifferenceStatusClosed

	err = s.repo.Update(diff)
	if err != nil {
		return err
	}

	history := &models.OperationHistory{
		Entity:     "difference_list",
		EntityID:   id,
		Action:     "close",
		FromStatus: string(fromStatus),
		ToStatus:   string(models.DifferenceStatusClosed),
		Operator:   operator,
	}
	return s.historyRepo.Create(history)
}

func (s *DifferenceListService) Trace(req *dto.DifferenceTraceRequest) (*dto.DifferenceTraceResponse, error) {
	var diffs []models.DifferenceList
	var err error

	if req.BatchCode != "" {
		diff, err := s.repo.FindByCode(req.BatchCode)
		if err != nil {
			return nil, err
		}
		diffs = []models.DifferenceList{*diff}
	} else {
		diffs, err = s.repo.FindByTimeRange(req.StartTime, req.EndTime)
		if err != nil {
			return nil, err
		}
	}

	if req.Status != "" {
		var filtered []models.DifferenceList
		for _, d := range diffs {
			if string(d.Status) == req.Status {
				filtered = append(filtered, d)
			}
		}
		diffs = filtered
	}

	response := &dto.DifferenceTraceResponse{
		Items: make([]dto.DifferenceTraceItem, 0),
	}

	for _, diff := range diffs {
		operations, err := s.historyRepo.FindByEntity("difference_list", diff.ID)
		if err != nil {
			operations = []models.OperationHistory{}
		}

		ops := make([]dto.OperationHistoryItem, 0)
		for _, op := range operations {
			ops = append(ops, dto.OperationHistoryItem{
				ID:         op.ID,
				Entity:     op.Entity,
				EntityID:   op.EntityID,
				Action:     op.Action,
				FromStatus: op.FromStatus,
				ToStatus:   op.ToStatus,
				Operator:   op.Operator,
				CreatedAt:  op.CreatedAt,
				Remark:     op.Remark,
			})
		}

		item := dto.DifferenceTraceItem{
			ID:              diff.ID,
			Code:            diff.Code,
			Name:            diff.Name,
			Status:          string(diff.Status),
			Owner:           diff.Owner,
			DifferenceType:  diff.DifferenceType,
			DifferenceValue: diff.DifferenceValue,
			CloseType:       string(diff.CloseType),
			CreatedAt:       diff.CreatedAt,
			ResolvedAt:      diff.ResolvedAt,
			Operations:      ops,
		}
		response.Items = append(response.Items, item)
	}

	return response, nil
}

func (s *DifferenceListService) GetCloseRateBreakdown() (*dto.CloseRateBreakdown, error) {
	total, err := s.repo.Count()
	if err != nil {
		return nil, err
	}

	if total == 0 {
		return &dto.CloseRateBreakdown{}, nil
	}

	closed, err := s.repo.CountClosed()
	if err != nil {
		return nil, err
	}

	closeRate := float64(closed) / float64(total) * 100

	counts, err := s.repo.CountByCloseType()
	if err != nil {
		return nil, err
	}

	breakdown := &dto.CloseRateBreakdown{}

	if closed > 0 {
		normalCount := counts[string(models.CloseTypeNormal)]
		abnormalCount := counts[string(models.CloseTypeAbnormal)]
		timeoutCount := counts[string(models.CloseTypeTimeout)]
		manualCount := counts[string(models.CloseTypeManual)]

		breakdown.Normal = float64(normalCount) / float64(closed) * 100
		breakdown.Abnormal = float64(abnormalCount) / float64(closed) * 100
		breakdown.Timeout = float64(timeoutCount) / float64(closed) * 100
		breakdown.Manual = float64(manualCount) / float64(closed) * 100
	}

	return breakdown, nil
}