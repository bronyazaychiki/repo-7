package service

import (
	"fmt"
	"tax-review-api/src/config"
	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/repositories"
)

type CompletenessService struct {
	packageRepo     *repository.DeclarationPackageRepository
	invoiceRepo     *repository.InvoiceSummaryRepository
	attachmentRepo  *repository.AttachmentMaterialRepository
	exceptionRepo   *repository.ExceptionEventRepository
	config          *config.BusinessConfig
}

func NewCompletenessService(
	packageRepo *repository.DeclarationPackageRepository,
	invoiceRepo *repository.InvoiceSummaryRepository,
	attachmentRepo *repository.AttachmentMaterialRepository,
	exceptionRepo *repository.ExceptionEventRepository,
	config *config.BusinessConfig,
) *CompletenessService {
	return &CompletenessService{
		packageRepo:    packageRepo,
		invoiceRepo:    invoiceRepo,
		attachmentRepo: attachmentRepo,
		exceptionRepo:  exceptionRepo,
		config:         config,
	}
}

func (s *CompletenessService) CalculateCompleteness(req *dto.CompletenessCalculateRequest) (*dto.CompletenessCalculateResponse, error) {
	pkg, err := s.packageRepo.FindByID(req.PackageID)
	if err != nil {
		return nil, err
	}

	response := &dto.CompletenessCalculateResponse{
		PackageID:   pkg.ID,
		PackageCode: pkg.Code,
		PackageName: pkg.Name,
		Details:     make([]dto.CompletenessDetail, 0),
	}

	weights := s.config.CompletenessWeights

	statusScore := s.calculateStatusScore(pkg)
	response.ScoreBreakdown.DeclarationPackageStatus = statusScore * weights.DeclarationPackageStatus
	response.Details = append(response.Details, dto.CompletenessDetail{
		ItemName:  "申报资料包状态",
		ItemScore: statusScore,
		Weight:    weights.DeclarationPackageStatus,
		Reason:    fmt.Sprintf("当前状态：%s，得分：%d", pkg.Status, int(statusScore)),
	})

	invoiceScore := s.calculateInvoiceScore(pkg.ID)
	response.ScoreBreakdown.InvoiceSummaryComplete = invoiceScore * weights.InvoiceSummaryComplete
	response.Details = append(response.Details, dto.CompletenessDetail{
		ItemName:  "发票汇总完整性",
		ItemScore: invoiceScore,
		Weight:    weights.InvoiceSummaryComplete,
		Reason:    fmt.Sprintf("发票汇总完整度：%d%%", int(invoiceScore)),
	})

	attachmentScore := s.calculateAttachmentScore(pkg.ID)
	response.ScoreBreakdown.AttachmentTimeliness = attachmentScore * weights.AttachmentTimeliness
	response.Details = append(response.Details, dto.CompletenessDetail{
		ItemName:  "附件准时情况",
		ItemScore: attachmentScore,
		Weight:    weights.AttachmentTimeliness,
		Reason:    fmt.Sprintf("附件准时率：%d%%", int(attachmentScore)),
	})

	exceptionScore := s.calculateExceptionScore(pkg.ID)
	response.ScoreBreakdown.ExceptionCount = exceptionScore * weights.ExceptionCount
	response.Details = append(response.Details, dto.CompletenessDetail{
		ItemName:  "异常次数影响",
		ItemScore: exceptionScore,
		Weight:    weights.ExceptionCount,
		Reason:    fmt.Sprintf("异常扣分：%d", int(exceptionScore)),
	})

	response.TotalScore = response.ScoreBreakdown.DeclarationPackageStatus +
		response.ScoreBreakdown.InvoiceSummaryComplete +
		response.ScoreBreakdown.AttachmentTimeliness +
		response.ScoreBreakdown.ExceptionCount

	response.Explanation = s.generateExplanation(response.TotalScore, response.Details)

	return response, nil
}

func (s *CompletenessService) calculateStatusScore(pkg *models.DeclarationPackage) float64 {
	statusScores := map[models.DeclarationPackageStatus]float64{
		models.StatusDraft:       20,
		models.StatusCollecting:  40,
		models.StatusReviewing:   60,
		models.StatusCaliberCheck: 80,
		models.StatusPending:     90,
		models.StatusClosed:      100,
		models.StatusArchived:    100,
	}
	return statusScores[pkg.Status]
}

func (s *CompletenessService) calculateInvoiceScore(packageID uint) float64 {
	invoices, err := s.invoiceRepo.FindByPackageID(packageID)
	if err != nil || len(invoices) == 0 {
		return 50
	}

	completeCount := 0
	for _, inv := range invoices {
		if inv.Status == models.InvoiceStatusCompleted || inv.Status == models.InvoiceStatusVerified {
			completeCount++
		}
	}

	return float64(completeCount) / float64(len(invoices)) * 100
}

func (s *CompletenessService) calculateAttachmentScore(packageID uint) float64 {
	attachments, err := s.attachmentRepo.FindByPackageID(packageID)
	if err != nil || len(attachments) == 0 {
		return 50
	}

	timelyCount := 0
	for _, att := range attachments {
		if att.Status == models.AttachmentStatusVerified {
			timelyCount++
		} else if att.Status == models.AttachmentStatusUploaded && att.MissingHours < s.config.AttachmentMissingThresholdHours/2 {
			timelyCount++
		}
	}

	return float64(timelyCount) / float64(len(attachments)) * 100
}

func (s *CompletenessService) calculateExceptionScore(packageID uint) float64 {
	exceptionCount, err := s.exceptionRepo.CountByPackageID(packageID)
	if err != nil {
		return 100
	}

	if exceptionCount == 0 {
		return 100
	}

	deduction := float64(exceptionCount) * 10
	if deduction > 50 {
		deduction = 50
	}

	return 100 - deduction
}

func (s *CompletenessService) generateExplanation(totalScore float64, details []dto.CompletenessDetail) string {
	var explanation string

	if totalScore >= 90 {
		explanation = "资料包完整度优秀，各项指标均达标，可以进入最终审核流程。"
	} else if totalScore >= 70 {
		explanation = "资料包完整度良好，大部分指标达标，建议关注以下问题："
		for _, d := range details {
			if d.ItemScore < 70 {
				explanation += fmt.Sprintf(" %s得分偏低；", d.ItemName)
			}
		}
	} else if totalScore >= 50 {
		explanation = "资料包完整度中等，存在多项问题需要处理："
		for _, d := range details {
			if d.ItemScore < 50 {
				explanation += fmt.Sprintf(" %s需要改进；", d.ItemName)
			}
		}
	} else {
		explanation = "资料包完整度较低，存在严重问题，不建议进入下一流程。"
	}

	return explanation
}

func (s *CompletenessService) BatchRecalculate(req *dto.BatchRecalculateRequest) (*dto.BatchRecalculateResponse, error) {
	response := &dto.BatchRecalculateResponse{
		Total:   len(req.PackageIDs),
		Results: make([]dto.RecalculateResultItem, 0),
	}

	var successCount int
	var failedCount int

	for _, packageID := range req.PackageIDs {
		result := dto.RecalculateResultItem{
			PackageID: packageID,
		}

		calcReq := &dto.CompletenessCalculateRequest{PackageID: packageID}
		calcResult, err := s.CalculateCompleteness(calcReq)

		if err != nil {
			result.Success = false
			result.Error = err.Error()
			failedCount++
		} else {
			result.Success = true
			result.Score = calcResult.TotalScore
			successCount++
		}

		response.Results = append(response.Results, result)
	}

	response.Success = successCount
	response.Failed = failedCount

	return response, nil
}