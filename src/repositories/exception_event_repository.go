package repository

import (
	"time"

	"tax-review-api/src/models"

	"gorm.io/gorm"
)

type ExceptionEventRepository struct {
	db *gorm.DB
}

func NewExceptionEventRepository(db *gorm.DB) *ExceptionEventRepository {
	return &ExceptionEventRepository{db: db}
}

func (r *ExceptionEventRepository) Create(event *models.ExceptionEvent) error {
	return r.db.Create(event).Error
}

func (r *ExceptionEventRepository) Update(event *models.ExceptionEvent) error {
	return r.db.Save(event).Error
}

func (r *ExceptionEventRepository) Delete(id uint) error {
	return r.db.Delete(&models.ExceptionEvent{}, id).Error
}

func (r *ExceptionEventRepository) FindByID(id uint) (*models.ExceptionEvent, error) {
	var event models.ExceptionEvent
	err := r.db.First(&event, id).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *ExceptionEventRepository) FindByCode(code string) (*models.ExceptionEvent, error) {
	var event models.ExceptionEvent
	err := r.db.Where("code = ?", code).First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *ExceptionEventRepository) FindAll(page, pageSize int) ([]models.ExceptionEvent, int64, error) {
	var events []models.ExceptionEvent
	var total int64

	r.db.Model(&models.ExceptionEvent{}).Count(&total)

	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&events).Error
	return events, total, err
}

func (r *ExceptionEventRepository) FindByPackageID(packageID uint) ([]models.ExceptionEvent, error) {
	var events []models.ExceptionEvent
	err := r.db.Where("package_id = ?", packageID).Find(&events).Error
	return events, err
}

func (r *ExceptionEventRepository) FindByAttachmentID(attachmentID uint) ([]models.ExceptionEvent, error) {
	var events []models.ExceptionEvent
	err := r.db.Where("attachment_id = ?", attachmentID).Find(&events).Error
	return events, err
}

func (r *ExceptionEventRepository) FindByStatus(status models.ExceptionEventStatus) ([]models.ExceptionEvent, error) {
	var events []models.ExceptionEvent
	err := r.db.Where("status = ?", status).Find(&events).Error
	return events, err
}

func (r *ExceptionEventRepository) FindByEventType(eventType models.ExceptionEventType) ([]models.ExceptionEvent, error) {
	var events []models.ExceptionEvent
	err := r.db.Where("event_type = ?", eventType).Find(&events).Error
	return events, err
}

func (r *ExceptionEventRepository) FindByPriority(priority models.ExceptionPriority) ([]models.ExceptionEvent, error) {
	var events []models.ExceptionEvent
	err := r.db.Where("priority = ?", priority).Find(&events).Error
	return events, err
}

func (r *ExceptionEventRepository) FindHighRiskEvents(minRiskLevel int) ([]models.ExceptionEvent, error) {
	var events []models.ExceptionEvent
	err := r.db.Where("risk_level >= ? AND status != ?", minRiskLevel, models.ExceptionStatusClosed).Find(&events).Error
	return events, err
}

func (r *ExceptionEventRepository) FindByTimeRange(startTime, endTime *time.Time) ([]models.ExceptionEvent, error) {
	var events []models.ExceptionEvent
	query := r.db.Model(&models.ExceptionEvent{})
	if startTime != nil {
		query = query.Where("created_at >= ?", startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", endTime)
	}
	err := query.Find(&events).Error
	return events, err
}

func (r *ExceptionEventRepository) CountByStatus() (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	err := r.db.Model(&models.ExceptionEvent{}).Select("status, count(*) as count").Group("status").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

func (r *ExceptionEventRepository) CountByType() (map[string]int64, error) {
	type Result struct {
		EventType string
		Count     int64
	}
	var results []Result
	err := r.db.Model(&models.ExceptionEvent{}).Select("event_type, count(*) as count").Group("event_type").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.EventType] = r.Count
	}
	return counts, nil
}

func (r *ExceptionEventRepository) CountByPriority() (map[string]int64, error) {
	type Result struct {
		Priority string
		Count    int64
	}
	var results []Result
	err := r.db.Model(&models.ExceptionEvent{}).Select("priority, count(*) as count").Group("priority").Scan(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Priority] = r.Count
	}
	return counts, nil
}

func (r *ExceptionEventRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.ExceptionEvent{}).Count(&count).Error
	return count, err
}

func (r *ExceptionEventRepository) CountByPackageID(packageID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.ExceptionEvent{}).Where("package_id = ?", packageID).Count(&count).Error
	return count, err
}