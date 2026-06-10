package repository

import (
	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type OperationHistoryRepository struct {
	db *gorm.DB
}

func NewOperationHistoryRepository(db *gorm.DB) *OperationHistoryRepository {
	return &OperationHistoryRepository{db: db}
}

func (r *OperationHistoryRepository) Create(history *models.OperationHistory) error {
	return r.db.Create(history).Error
}

func (r *OperationHistoryRepository) FindByEntity(entity string, entityID uint) ([]models.OperationHistory, error) {
	var histories []models.OperationHistory
	err := r.db.Where("entity = ? AND entity_id = ?", entity, entityID).Order("created_at desc").Find(&histories).Error
	return histories, err
}

func (r *OperationHistoryRepository) FindByOperator(operator string) ([]models.OperationHistory, error) {
	var histories []models.OperationHistory
	err := r.db.Where("operator = ?", operator).Order("created_at desc").Find(&histories).Error
	return histories, err
}

func (r *OperationHistoryRepository) FindByAction(action string) ([]models.OperationHistory, error) {
	var histories []models.OperationHistory
	err := r.db.Where("action = ?", action).Order("created_at desc").Find(&histories).Error
	return histories, err
}

type ImportResultRepository struct {
	db *gorm.DB
}

func NewImportResultRepository(db *gorm.DB) *ImportResultRepository {
	return &ImportResultRepository{db: db}
}

func (r *ImportResultRepository) Create(result *models.ImportResult) error {
	return r.db.Create(result).Error
}

func (r *ImportResultRepository) FindByID(id uint) (*models.ImportResult, error) {
	var result models.ImportResult
	err := r.db.First(&result, id).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *ImportResultRepository) FindAll(page, pageSize int) ([]models.ImportResult, int64, error) {
	var results []models.ImportResult
	var total int64

	r.db.Model(&models.ImportResult{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Order("created_at desc").Offset(offset).Limit(pageSize).Find(&results).Error
	return results, total, err
}