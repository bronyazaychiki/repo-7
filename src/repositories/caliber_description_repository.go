package repository

import (
	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type CaliberDescriptionRepository struct {
	db *gorm.DB
}

func NewCaliberDescriptionRepository(db *gorm.DB) *CaliberDescriptionRepository {
	return &CaliberDescriptionRepository{db: db}
}

func (r *CaliberDescriptionRepository) Create(caliber *models.CaliberDescription) error {
	return r.db.Create(caliber).Error
}

func (r *CaliberDescriptionRepository) CreateBatch(calibers []models.CaliberDescription) error {
	return r.db.CreateInBatches(calibers, 100).Error
}

func (r *CaliberDescriptionRepository) Update(caliber *models.CaliberDescription) error {
	return r.db.Save(caliber).Error
}

func (r *CaliberDescriptionRepository) Delete(id uint) error {
	return r.db.Delete(&models.CaliberDescription{}, id).Error
}

func (r *CaliberDescriptionRepository) FindByID(id uint) (*models.CaliberDescription, error) {
	var caliber models.CaliberDescription
	err := r.db.First(&caliber, id).Error
	if err != nil {
		return nil, err
	}
	return &caliber, nil
}

func (r *CaliberDescriptionRepository) FindByCode(code string) (*models.CaliberDescription, error) {
	var caliber models.CaliberDescription
	err := r.db.Where("code = ?", code).First(&caliber).Error
	if err != nil {
		return nil, err
	}
	return &caliber, nil
}

func (r *CaliberDescriptionRepository) FindAll(page, pageSize int) ([]models.CaliberDescription, int64, error) {
	var calibers []models.CaliberDescription
	var total int64

	r.db.Model(&models.CaliberDescription{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&calibers).Error
	return calibers, total, err
}

func (r *CaliberDescriptionRepository) FindByPackageID(packageID uint) ([]models.CaliberDescription, error) {
	var calibers []models.CaliberDescription
	err := r.db.Where("package_id = ?", packageID).Find(&calibers).Error
	return calibers, err
}

func (r *CaliberDescriptionRepository) FindByPeriodID(periodID uint) ([]models.CaliberDescription, error) {
	var calibers []models.CaliberDescription
	err := r.db.Where("period_id = ?", periodID).Find(&calibers).Error
	return calibers, err
}

func (r *CaliberDescriptionRepository) FindByStatus(status models.CaliberDescriptionStatus) ([]models.CaliberDescription, error) {
	var calibers []models.CaliberDescription
	err := r.db.Where("status = ?", status).Find(&calibers).Error
	return calibers, err
}

func (r *CaliberDescriptionRepository) FindByMatchRule(matchRule string) ([]models.CaliberDescription, error) {
	var calibers []models.CaliberDescription
	err := r.db.Where("match_rule = ?", matchRule).Find(&calibers).Error
	return calibers, err
}

func (r *CaliberDescriptionRepository) ExistsByCode(code string) (bool, error) {
	var count int64
	err := r.db.Model(&models.CaliberDescription{}).Where("code = ?", code).Count(&count).Error
	return count > 0, err
}