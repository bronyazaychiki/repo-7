package service

import (
	"fmt"
	"time"

	"tax-review-api/src/dto"
	"tax-review-api/src/models"
	"tax-review-api/src/repositories"
)

type StatisticsService struct {
	packageRepo    *repository.DeclarationPackageRepository
	invoiceRepo    *repository.InvoiceSummaryRepository
	periodRepo     *repository.TaxPeriodRepository
	attachmentRepo *repository.AttachmentMaterialRepository
	exceptionRepo  *repository.ExceptionEventRepository
	differenceRepo *repository.DifferenceListRepository
	differenceSvc  *DifferenceListService
}

func NewStatisticsService(
	packageRepo *repository.DeclarationPackageRepository,
	invoiceRepo *repository.InvoiceSummaryRepository,
	periodRepo *repository.TaxPeriodRepository,
	attachmentRepo *repository.AttachmentMaterialRepository,
	exceptionRepo *repository.ExceptionEventRepository,
	differenceRepo *repository.DifferenceListRepository,
	differenceSvc *DifferenceListService,
) *StatisticsService {
	return &StatisticsService{
		packageRepo:    packageRepo,
		invoiceRepo:    invoiceRepo,
		periodRepo:     periodRepo,
		attachmentRepo: attachmentRepo,
		exceptionRepo:  exceptionRepo,
		differenceRepo: differenceRepo,
		differenceSvc:  differenceSvc,
	}
}

func (s *StatisticsService) GetStatistics(req *dto.StatisticsRequest) (*dto.StatisticsResponse, error) {
	response := &dto.StatisticsResponse{}

	pkgStats, err := s.getPackageStats(req)
	if err != nil {
		return nil, err
	}
	response.DeclarationPackages = pkgStats

	invoiceStats, err := s.getInvoiceStats(req)
	if err != nil {
		return nil, err
	}
	response.InvoiceSummaries = invoiceStats

	periodStats, err := s.getPeriodStats(req)
	if err != nil {
		return nil, err
	}
	response.TaxPeriods = periodStats

	attachmentStats, err := s.getAttachmentStats(req)
	if err != nil {
		return nil, err
	}
	response.Attachments = attachmentStats

	exceptionStats, err := s.getExceptionStats(req)
	if err != nil {
		return nil, err
	}
	response.Exceptions = exceptionStats

	differenceStats, err := s.getDifferenceStats(req)
	if err != nil {
		return nil, err
	}
	response.Differences = differenceStats

	return response, nil
}

func (s *StatisticsService) getPackageStats(req *dto.StatisticsRequest) (dto.DeclarationPackageStats, error) {
	stats := dto.DeclarationPackageStats{}

	total, err := s.packageRepo.Count()
	if err != nil {
		return stats, err
	}
	stats.Total = total

	byStatus, err := s.packageRepo.CountByStatus()
	if err != nil {
		return stats, err
	}
	stats.ByStatus = byStatus

	byOwner, err := s.packageRepo.CountByOwner()
	if err != nil {
		return stats, err
	}
	stats.ByOwner = byOwner

	if req.Role != "" {
		if count, ok := byOwner[req.Role]; ok {
			stats.Total = count
		} else {
			stats.Total = 0
		}
	}

	if req.Status != "" {
		if count, ok := byStatus[req.Status]; ok {
			stats.Total = count
		} else {
			stats.Total = 0
		}
	}

	return stats, nil
}

func (s *StatisticsService) getInvoiceStats(req *dto.StatisticsRequest) (dto.InvoiceSummaryStats, error) {
	stats := dto.InvoiceSummaryStats{}

	total, err := s.invoiceRepo.Count()
	if err != nil {
		return stats, err
	}
	stats.Total = total

	byStatus, err := s.invoiceRepo.CountByStatus()
	if err != nil {
		return stats, err
	}
	stats.ByStatus = byStatus

	totalAmount, err := s.invoiceRepo.SumTotalAmount()
	if err != nil {
		return stats, err
	}
	stats.TotalAmount = totalAmount

	return stats, nil
}

func (s *StatisticsService) getPeriodStats(req *dto.StatisticsRequest) (dto.TaxPeriodStats, error) {
	stats := dto.TaxPeriodStats{}

	total, err := s.periodRepo.Count()
	if err != nil {
		return stats, err
	}
	stats.Total = total

	byStatus, err := s.periodRepo.CountByStatus()
	if err != nil {
		return stats, err
	}
	stats.ByStatus = byStatus

	return stats, nil
}

func (s *StatisticsService) getAttachmentStats(req *dto.StatisticsRequest) (dto.AttachmentStats, error) {
	stats := dto.AttachmentStats{}

	total, err := s.attachmentRepo.Count()
	if err != nil {
		return stats, err
	}
	stats.Total = total

	missing, err := s.attachmentRepo.CountMissing()
	if err != nil {
		return stats, err
	}
	stats.Missing = missing

	verified, err := s.attachmentRepo.CountVerified()
	if err != nil {
		return stats, err
	}
	stats.Verified = verified

	if total > 0 {
		stats.MissingRate = float64(missing) / float64(total) * 100
	}

	return stats, nil
}

func (s *StatisticsService) getExceptionStats(req *dto.StatisticsRequest) (dto.ExceptionStats, error) {
	stats := dto.ExceptionStats{}

	total, err := s.exceptionRepo.Count()
	if err != nil {
		return stats, err
	}
	stats.Total = total

	byType, err := s.exceptionRepo.CountByType()
	if err != nil {
		return stats, err
	}
	stats.ByType = byType

	byPriority, err := s.exceptionRepo.CountByPriority()
	if err != nil {
		return stats, err
	}
	stats.ByPriority = byPriority

	byStatus, err := s.exceptionRepo.CountByStatus()
	if err != nil {
		return stats, err
	}
	stats.ByStatus = byStatus

	if req.ExceptionType != "" {
		if count, ok := byType[req.ExceptionType]; ok {
			stats.Total = count
		} else {
			stats.Total = 0
		}
	}

	return stats, nil
}

func (s *StatisticsService) getDifferenceStats(req *dto.StatisticsRequest) (dto.DifferenceStats, error) {
	stats := dto.DifferenceStats{}

	total, err := s.differenceRepo.Count()
	if err != nil {
		return stats, err
	}
	stats.Total = total

	byStatus, err := s.differenceRepo.CountByStatus()
	if err != nil {
		return stats, err
	}
	stats.ByStatus = byStatus

	byCloseType, err := s.differenceRepo.CountByCloseType()
	if err != nil {
		return stats, err
	}
	stats.ByCloseType = byCloseType

	closed, err := s.differenceRepo.CountClosed()
	if err != nil {
		return stats, err
	}

	if total > 0 {
		stats.CloseRate = float64(closed) / float64(total) * 100
	}

	breakdown, err := s.differenceSvc.GetCloseRateBreakdown()
	if err != nil {
		return stats, err
	}
	stats.CloseRateBreakdown = *breakdown

	return stats, nil
}

func (s *StatisticsService) GetSummary() (*dto.StatisticsResponse, error) {
	return s.GetStatistics(&dto.StatisticsRequest{})
}

func (s *StatisticsService) GetStatisticsByDateRange(startDate, endDate time.Time) (*dto.StatisticsResponse, error) {
	return s.GetStatistics(&dto.StatisticsRequest{
		StartDate: &startDate,
		EndDate:   &endDate,
	})
}

func (s *StatisticsService) GetStatisticsByRole(role string) (*dto.StatisticsResponse, error) {
	return s.GetStatistics(&dto.StatisticsRequest{
		Role: role,
	})
}

func (s *StatisticsService) GetStatisticsByExceptionType(exceptionType string) (*dto.StatisticsResponse, error) {
	return s.GetStatistics(&dto.StatisticsRequest{
		ExceptionType: exceptionType,
	})
}