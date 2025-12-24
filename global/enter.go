package global

import (
	"blogx_service/config"

	"gorm.io/gorm"
)

var (
	Config *config.Config
	DB     *gorm.DB
)
