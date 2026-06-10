package repository

import (
	"time"

	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type TaxPeriodRepository struct {
	db *gorm.DB
}

func NewTaxPeriodRepository(db *gorm.DB) *TaxPeriodRepository {
	return &TaxPeriodRepository{db: db}
}

func (r *TaxPeriodRepository) Create(period *models.TaxPeriod) error {
	return r.db.Create(period).Error
}

func (r *TaxPeriodRepository) Update(period *models.TaxPeriod) error {
	return r.db.Save(period).Error
}

func (r *TaxPeriodRepository) Delete(id uint) error {
	return r.db.Delete(&models.TaxPeriod{}, id).Error
}

func (r *TaxPeriodRepository) FindByID(id uint) (*models.TaxPeriod, error) {
	var period models.TaxPeriod
	err := r.db.First(&period, id).Error
	if err != nil {
		return nil, err
	}
	return &period, nil
}

func (r *TaxPeriodRepository) FindByCode(code string) (*models.TaxPeriod, error) {
	var period models.TaxPeriod
	err := r.db.Where("code = ?", code).First(&period).Error
	if err != nil {
		return nil, err
	}
	return &period, nil
}

func (r *TaxPeriodRepository) FindAll(page, pageSize int) ([]models.TaxPeriod, int64, error) {
	var periods []models.TaxPeriod
	var total int64

	r.db.Model(&models.TaxPeriod{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&periods).Error
	return periods, total, err
}

func (r *TaxPeriodRepository) FindByStatus(status models.TaxPeriodStatus) ([]models.TaxPeriod, error) {
	var periods []models.TaxPeriod
	err := r.db.Where("status = ?", status).Find(&periods).Error
	return periods, err
}

func (r *TaxPeriodRepository) FindOverlappingPeriods(start, end time.Time, excludeID uint) ([]models.TaxPeriod, error) {
	var periods []models.TaxPeriod
	query := r.db.Where("resource_lock = ?", true)
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	query = query.Where(
		r.db.Where("period_start <= ? AND period_end >= ?", end, start),
	)
	err := query.Find(&periods).Error
	return periods, err
}

func (r *TaxPeriodRepository) FindOccupiedInTimeWindow(start, end time.Time) ([]models.TaxPeriod, error) {
	var periods []models.TaxPeriod
	err := r.db.Where("resource_lock = ? AND period_start <= ? AND period_end >= ?", true, end, start).Find(&periods).Error
	return periods, err
}

func (r *TaxPeriodRepository) CountByStatus() (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	err := r.db.Model(&models.TaxPeriod{}).Select("status, count(*) as count").Group("status").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

func (r *TaxPeriodRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.TaxPeriod{}).Count(&count).Error
	return count, err
}