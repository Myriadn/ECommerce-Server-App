package data

import (
	"go.uber.org/zap"
	"gorm.io/gorm"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

// AutoMigrate runs GORM auto-migration for all entities
func AutoMigrate(db *gorm.DB) error {
	utils.Info("Starting database auto-migration")

	// create sequences
	if err := createSequences(db); err != nil {
		utils.Error("Failed to create sequences", zap.Error(err))
		return err
	}

	entities := entity.GetAllEntities()

	if err := db.AutoMigrate(entities...); err != nil {
		utils.Error("Failed to auto-migrate database", zap.Error(err))
		return err
	}

	utils.Info("Database auto-migration completed successfully")
	return nil
}

// DropAllTables drops all tables (use with caution, only for development)
func DropAllTables(db *gorm.DB) error {
	utils.Warn("Dropping all database tables")

	entities := entity.GetAllEntities()

	// Drop in reverse order to respect foreign keys
	for i := len(entities) - 1; i >= 0; i-- {
		if err := db.Migrator().DropTable(entities[i]); err != nil {
			utils.Error("Failed to drop table", zap.Error(err))
			return err
		}
	}

	utils.Info("All tables dropped successfully")
	return nil
}

// GetMigrator returns GORM migrator for manual operations
func GetMigrator(db *gorm.DB) gorm.Migrator {
	return db.Migrator()
}

func createSequences(db *gorm.DB) error {
	sequences := []string{
		"category_sequence",
		"product_image_sequence",
	}

	for _, seq := range sequences {
		if err := db.Exec(`
			CREATE SEQUENCE IF NOT EXISTS ` + seq + `
			START 1
			INCREMENT 1;
		`).Error; err != nil {
			return err
		}
	}

	return nil
}

