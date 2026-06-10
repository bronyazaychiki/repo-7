package repository

import (
	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type ProcessRecordRepository struct {
	db *gorm.DB
}

func NewProcessRecordRepository(db *gorm.DB) *ProcessRecordRepository {
	return &ProcessRecordRepository{db: db}
}

func (r *ProcessRecordRepository) Create(record *models.ProcessRecord) error {
	return r.db.Create(record).Error
}

func (r *ProcessRecordRepository) Update(record *models.ProcessRecord) error {
	return r.db.Save(record).Error
}

func (r *ProcessRecordRepository) Delete(id uint) error {
	return r.db.Delete(&models.ProcessRecord{}, id).Error
}

func (r *ProcessRecordRepository) FindByID(id uint) (*models.ProcessRecord, error) {
	var record models.ProcessRecord
	err := r.db.First(&record, id).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *ProcessRecordRepository) FindByCode(code string) (*models.ProcessRecord, error) {
	var record models.ProcessRecord
	err := r.db.Where("code = ?", code).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *ProcessRecordRepository) FindAll(page, pageSize int) ([]models.ProcessRecord, int64, error) {
	var records []models.ProcessRecord
	var total int64

	r.db.Model(&models.ProcessRecord{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&records).Error
	return records, total, err
}

func (r *ProcessRecordRepository) FindByPackageID(packageID uint) ([]models.ProcessRecord, error) {
	var records []models.ProcessRecord
	err := r.db.Where("package_id = ?", packageID).Find(&records).Error
	return records, err
}

func (r *ProcessRecordRepository) FindByStatus(status models.ProcessRecordStatus) ([]models.ProcessRecord, error) {
	var records []models.ProcessRecord
	err := r.db.Where("status = ?", status).Find(&records).Error
	return records, err
}