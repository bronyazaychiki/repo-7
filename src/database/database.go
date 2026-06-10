package database

import (
	"fmt"
	"log"
	"tax-review-api/src/config"
	"tax-review-api/src/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Initialize(cfg *config.DatabaseConfig) error {
	var err error
	dsn := cfg.DSN()

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connection established")
	return nil
}

func AutoMigrate() error {
	err := DB.AutoMigrate(
		&models.DeclarationPackage{},
		&models.InvoiceSummary{},
		&models.TaxPeriod{},
		&models.CaliberDescription{},
		&models.DifferenceList{},
		&models.AttachmentMaterial{},
		&models.SubmissionRecord{},
		&models.ProcessRecord{},
		&models.ExceptionEvent{},
		&models.OperationHistory{},
		&models.ImportResult{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database migration completed")
	return nil
}

func Reset() error {
	if err := DB.Exec("DROP SCHEMA public CASCADE").Error; err != nil {
		return err
	}
	if err := DB.Exec("CREATE SCHEMA public").Error; err != nil {
		return err
	}
	return AutoMigrate()
}