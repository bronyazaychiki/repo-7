package repository

import (
	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type InvoiceSummaryRepository struct {
	db *gorm.DB
}

func NewInvoiceSummaryRepository(db *gorm.DB) *InvoiceSummaryRepository {
	return &InvoiceSummaryRepository{db: db}
}

func (r *InvoiceSummaryRepository) Create(invoice *models.InvoiceSummary) error {
	return r.db.Create(invoice).Error
}

func (r *InvoiceSummaryRepository) Update(invoice *models.InvoiceSummary) error {
	return r.db.Save(invoice).Error
}

func (r *InvoiceSummaryRepository) Delete(id uint) error {
	return r.db.Delete(&models.InvoiceSummary{}, id).Error
}

func (r *InvoiceSummaryRepository) FindByID(id uint) (*models.InvoiceSummary, error) {
	var invoice models.InvoiceSummary
	err := r.db.First(&invoice, id).Error
	if err != nil {
		return nil, err
	}
	return &invoice, nil
}

func (r *InvoiceSummaryRepository) FindByCode(code string) (*models.InvoiceSummary, error) {
	var invoice models.InvoiceSummary
	err := r.db.Where("code = ?", code).First(&invoice).Error
	if err != nil {
		return nil, err
	}
	return &invoice, nil
}

func (r *InvoiceSummaryRepository) FindAll(page, pageSize int) ([]models.InvoiceSummary, int64, error) {
	var invoices []models.InvoiceSummary
	var total int64

	r.db.Model(&models.InvoiceSummary{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&invoices).Error
	return invoices, total, err
}

func (r *InvoiceSummaryRepository) FindByPackageID(packageID uint) ([]models.InvoiceSummary, error) {
	var invoices []models.InvoiceSummary
	err := r.db.Where("package_id = ?", packageID).Find(&invoices).Error
	return invoices, err
}

func (r *InvoiceSummaryRepository) FindByStatus(status models.InvoiceSummaryStatus) ([]models.InvoiceSummary, error) {
	var invoices []models.InvoiceSummary
	err := r.db.Where("status = ?", status).Find(&invoices).Error
	return invoices, err
}

func (r *InvoiceSummaryRepository) CountByStatus() (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	err := r.db.Model(&models.InvoiceSummary{}).Select("status, count(*) as count").Group("status").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

func (r *InvoiceSummaryRepository) SumTotalAmount() (float64, error) {
	var total float64
	err := r.db.Model(&models.InvoiceSummary{}).Select("COALESCE(SUM(total_amount), 0)").Scan(&total).Error
	return total, err
}

func (r *InvoiceSummaryRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.InvoiceSummary{}).Count(&count).Error
	return count, err
}