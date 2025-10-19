package migrations

import (
	_ "embed"
	"go-food-delivery-app/user-service/internal/models"
	"go-food-delivery-app/user-service/internal/platform/database"
	"go-food-delivery-app/user-service/pkg/logger"

	"go.uber.org/zap"
)

func ExecuteMigrations() (err error) {
	conf := database.NewDatabaseConfig()
	err = database.Connect(conf)
	if err != nil {
		logger.Log.Error("failed to connect to database",
			zap.Error(err),
		)
		return
	}

	// AutoMigrate the User model
	if err := database.DB.
		AutoMigrate(
			&models.User{},
		); err != nil {
		logger.Log.Fatal("failed to auto-migrate",
			zap.Error(err),
		)
		return err
	}

	logger.Log.Info("Migration ran successfully")

	return nil
}
