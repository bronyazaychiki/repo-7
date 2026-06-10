package repository

import (
	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type DeclarationPackageRepository struct {
	db *gorm.DB
}

func NewDeclarationPackageRepository(db *gorm.DB) *DeclarationPackageRepository {
	return &DeclarationPackageRepository{db: db}
}

func (r *DeclarationPackageRepository) Create(pkg *models.DeclarationPackage) error {
	return r.db.Create(pkg).Error
}

func (r *DeclarationPackageRepository) Update(pkg *models.DeclarationPackage) error {
	return r.db.Save(pkg).Error
}

func (r *DeclarationPackageRepository) Delete(id uint) error {
	return r.db.Delete(&models.DeclarationPackage{}, id).Error
}

func (r *DeclarationPackageRepository) FindByID(id uint) (*models.DeclarationPackage, error) {
	var pkg models.DeclarationPackage
	err := r.db.First(&pkg, id).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *DeclarationPackageRepository) FindByCode(code string) (*models.DeclarationPackage, error) {
	var pkg models.DeclarationPackage
	err := r.db.Where("code = ?", code).First(&pkg).Error
	if err != nil {
		return nil, err
	}
	return &pkg, nil
}

func (r *DeclarationPackageRepository) FindAll(page, pageSize int) ([]models.DeclarationPackage, int64, error) {
	var packages []models.DeclarationPackage
	var total int64

	r.db.Model(&models.DeclarationPackage{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&packages).Error
	return packages, total, err
}

func (r *DeclarationPackageRepository) FindByStatus(status models.DeclarationPackageStatus) ([]models.DeclarationPackage, error) {
	var packages []models.DeclarationPackage
	err := r.db.Where("status = ?", status).Find(&packages).Error
	return packages, err
}

func (r *DeclarationPackageRepository) FindByOwner(owner string) ([]models.DeclarationPackage, error) {
	var packages []models.DeclarationPackage
	err := r.db.Where("owner = ?", owner).Find(&packages).Error
	return packages, err
}

func (r *DeclarationPackageRepository) FindByPeriod(period string) ([]models.DeclarationPackage, error) {
	var packages []models.DeclarationPackage
	err := r.db.Where("period = ?", period).Find(&packages).Error
	return packages, err
}

func (r *DeclarationPackageRepository) CountByStatus() (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	err := r.db.Model(&models.DeclarationPackage{}).Select("status, count(*) as count").Group("status").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

func (r *DeclarationPackageRepository) CountByOwner() (map[string]int64, error) {
	type Result struct {
		Owner string
		Count int64
	}
	var results []Result
	err := r.db.Model(&models.DeclarationPackage{}).Select("owner, count(*) as count").Group("owner").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Owner] = r.Count
	}
	return counts, nil
}

func (r *DeclarationPackageRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.DeclarationPackage{}).Count(&count).Error
	return count, err
}