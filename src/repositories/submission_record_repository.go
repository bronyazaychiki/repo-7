package repository

import (
	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type SubmissionRecordRepository struct {
	db *gorm.DB
}

func NewSubmissionRecordRepository(db *gorm.DB) *SubmissionRecordRepository {
	return &SubmissionRecordRepository{db: db}
}

func (r *SubmissionRecordRepository) Create(record *models.SubmissionRecord) error {
	return r.db.Create(record).Error
}

func (r *SubmissionRecordRepository) Update(record *models.SubmissionRecord) error {
	return r.db.Save(record).Error
}

func (r *SubmissionRecordRepository) Delete(id uint) error {
	return r.db.Delete(&models.SubmissionRecord{}, id).Error
}

func (r *SubmissionRecordRepository) FindByID(id uint) (*models.SubmissionRecord, error) {
	var record models.SubmissionRecord
	err := r.db.First(&record, id).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *SubmissionRecordRepository) FindByCode(code string) (*models.SubmissionRecord, error) {
	var record models.SubmissionRecord
	err := r.db.Where("code = ?", code).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *SubmissionRecordRepository) FindAll(page, pageSize int) ([]models.SubmissionRecord, int64, error) {
	var records []models.SubmissionRecord
	var total int64

	r.db.Model(&models.SubmissionRecord{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&records).Error
	return records, total, err
}

func (r *SubmissionRecordRepository) FindByPackageID(packageID uint) ([]models.SubmissionRecord, error) {
	var records []models.SubmissionRecord
	err := r.db.Where("package_id = ?", packageID).Find(&records).Error
	return records, err
}

func (r *SubmissionRecordRepository) FindByStatus(status models.SubmissionRecordStatus) ([]models.SubmissionRecord, error) {
	var records []models.SubmissionRecord
	err := r.db.Where("status = ?", status).Find(&records).Error
	return records, err
}