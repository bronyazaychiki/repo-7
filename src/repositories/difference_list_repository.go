package repository

import (
	"time"

	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type DifferenceListRepository struct {
	db *gorm.DB
}

func NewDifferenceListRepository(db *gorm.DB) *DifferenceListRepository {
	return &DifferenceListRepository{db: db}
}

func (r *DifferenceListRepository) Create(diff *models.DifferenceList) error {
	return r.db.Create(diff).Error
}

func (r *DifferenceListRepository) Update(diff *models.DifferenceList) error {
	return r.db.Save(diff).Error
}

func (r *DifferenceListRepository) Delete(id uint) error {
	return r.db.Delete(&models.DifferenceList{}, id).Error
}

func (r *DifferenceListRepository) FindByID(id uint) (*models.DifferenceList, error) {
	var diff models.DifferenceList
	err := r.db.First(&diff, id).Error
	if err != nil {
		return nil, err
	}
	return &diff, nil
}

func (r *DifferenceListRepository) FindByCode(code string) (*models.DifferenceList, error) {
	var diff models.DifferenceList
	err := r.db.Where("code = ?", code).First(&diff).Error
	if err != nil {
		return nil, err
	}
	return &diff, nil
}

func (r *DifferenceListRepository) FindAll(page, pageSize int) ([]models.DifferenceList, int64, error) {
	var diffs []models.DifferenceList
	var total int64

	r.db.Model(&models.DifferenceList{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&diffs).Error
	return diffs, total, err
}

func (r *DifferenceListRepository) FindByPackageID(packageID uint) ([]models.DifferenceList, error) {
	var diffs []models.DifferenceList
	err := r.db.Where("package_id = ?", packageID).Find(&diffs).Error
	return diffs, err
}

func (r *DifferenceListRepository) FindByStatus(status models.DifferenceListStatus) ([]models.DifferenceList, error) {
	var diffs []models.DifferenceList
	err := r.db.Where("status = ?", status).Find(&diffs).Error
	return diffs, err
}

func (r *DifferenceListRepository) FindByCloseType(closeType models.DifferenceCloseType) ([]models.DifferenceList, error) {
	var diffs []models.DifferenceList
	err := r.db.Where("close_type = ?", closeType).Find(&diffs).Error
	return diffs, err
}

func (r *DifferenceListRepository) FindByTimeRange(startTime, endTime *time.Time) ([]models.DifferenceList, error) {
	var diffs []models.DifferenceList
	query := r.db.Model(&models.DifferenceList{})
	if startTime != nil {
		query = query.Where("created_at >= ?", startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", endTime)
	}
	err := query.Find(&diffs).Error
	return diffs, err
}

func (r *DifferenceListRepository) FindWithOperations(id uint) (*models.DifferenceList, []models.OperationHistory, error) {
	var diff models.DifferenceList
	err := r.db.First(&diff, id).Error
	if err != nil {
		return nil, nil, err
	}

	var operations []models.OperationHistory
	err = r.db.Where("entity = ? AND entity_id = ?", "difference_list", id).Order("created_at asc").Find(&operations).Error
	if err != nil {
		return nil, nil, err
	}

	return &diff, operations, nil
}

func (r *DifferenceListRepository) CountByStatus() (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	err := r.db.Model(&models.DifferenceList{}).Select("status, count(*) as count").Group("status").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

func (r *DifferenceListRepository) CountByCloseType() (map[string]int64, error) {
	type Result struct {
		CloseType string
		Count     int64
	}
	var results []Result
	err := r.db.Model(&models.DifferenceList{}).Select("close_type, count(*) as count").Group("close_type").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.CloseType] = r.Count
	}
	return counts, nil
}

func (r *DifferenceListRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.DifferenceList{}).Count(&count).Error
	return count, err
}

func (r *DifferenceListRepository) CountClosed() (int64, error) {
	var count int64
	err := r.db.Model(&models.DifferenceList{}).Where("status = ?", models.StatusClosed).Count(&count).Error
	return count, err
}