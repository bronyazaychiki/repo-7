package repository

import (
	"time"

	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type AttachmentMaterialRepository struct {
	db *gorm.DB
}

func NewAttachmentMaterialRepository(db *gorm.DB) *AttachmentMaterialRepository {
	return &AttachmentMaterialRepository{db: db}
}

func (r *AttachmentMaterialRepository) Create(attachment *models.AttachmentMaterial) error {
	return r.db.Create(attachment).Error
}

func (r *AttachmentMaterialRepository) Update(attachment *models.AttachmentMaterial) error {
	return r.db.Save(attachment).Error
}

func (r *AttachmentMaterialRepository) Delete(id uint) error {
	return r.db.Delete(&models.AttachmentMaterial{}, id).Error
}

func (r *AttachmentMaterialRepository) FindByID(id uint) (*models.AttachmentMaterial, error) {
	var attachment models.AttachmentMaterial
	err := r.db.First(&attachment, id).Error
	if err != nil {
		return nil, err
	}
	return &attachment, nil
}

func (r *AttachmentMaterialRepository) FindByCode(code string) (*models.AttachmentMaterial, error) {
	var attachment models.AttachmentMaterial
	err := r.db.Where("code = ?", code).First(&attachment).Error
	if err != nil {
		return nil, err
	}
	return &attachment, nil
}

func (r *AttachmentMaterialRepository) FindAll(page, pageSize int) ([]models.AttachmentMaterial, int64, error) {
	var attachments []models.AttachmentMaterial
	var total int64

	r.db.Model(&models.AttachmentMaterial{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&attachments).Error
	return attachments, total, err
}

func (r *AttachmentMaterialRepository) FindByPackageID(packageID uint) ([]models.AttachmentMaterial, error) {
	var attachments []models.AttachmentMaterial
	err := r.db.Where("package_id = ?", packageID).Find(&attachments).Error
	return attachments, err
}

func (r *AttachmentMaterialRepository) FindByStatus(status models.AttachmentMaterialStatus) ([]models.AttachmentMaterial, error) {
	var attachments []models.AttachmentMaterial
	err := r.db.Where("status = ?", status).Find(&attachments).Error
	return attachments, err
}

func (r *AttachmentMaterialRepository) FindByPeriod(period string) ([]models.AttachmentMaterial, error) {
	var attachments []models.AttachmentMaterial
	err := r.db.Where("period = ?", period).Find(&attachments).Error
	return attachments, err
}

func (r *AttachmentMaterialRepository) FindMissingAttachments(thresholdHours int) ([]models.AttachmentMaterial, error) {
	var attachments []models.AttachmentMaterial
	cutoffTime := time.Now().Add(-time.Duration(thresholdHours) * time.Hour)
	err := r.db.Where("status = ? AND created_at < ?", models.AttachmentStatusMissing, cutoffTime).Find(&attachments).Error
	return attachments, err
}

func (r *AttachmentMaterialRepository) FindByMissingStatus() ([]models.AttachmentMaterial, error) {
	var attachments []models.AttachmentMaterial
	err := r.db.Where("status = ?", models.AttachmentStatusMissing).Find(&attachments).Error
	return attachments, err
}

func (r *AttachmentMaterialRepository) CountByStatus() (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	err := r.db.Model(&models.AttachmentMaterial{}).Select("status, count(*) as count").Group("status").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

func (r *AttachmentMaterialRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.AttachmentMaterial{}).Count(&count).Error
	return count, err
}

func (r *AttachmentMaterialRepository) CountMissing() (int64, error) {
	var count int64
	err := r.db.Model(&models.AttachmentMaterial{}).Where("status = ?", models.AttachmentStatusMissing).Count(&count).Error
	return count, err
}

func (r *AttachmentMaterialRepository) CountVerified() (int64, error) {
	var count int64
	err := r.db.Model(&models.AttachmentMaterial{}).Where("status = ?", models.AttachmentStatusVerified).Count(&count).Error
	return count, err
}

func (r *AttachmentMaterialRepository) UpdateMissingHours(id uint, hours int) error {
	return r.db.Model(&models.AttachmentMaterial{}).Where("id = ?", id).Update("missing_hours", hours).Error
}