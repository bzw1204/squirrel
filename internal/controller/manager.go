package controller

import (
	"github.com/bzw1204/squirrel/pkg/cache"
	"github.com/bzw1204/squirrel/pkg/config"
	"gorm.io/gorm"
)

type Manager struct {
	db    *gorm.DB
	redis *cache.Cache
	cfg   *config.Config
}
