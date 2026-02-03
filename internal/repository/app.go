package repository

import (
	"context"
	"github.com/bzw1204/squirrel/internal/database"
	"gorm.io/gorm"
)

type AppRepository interface {
	GetByID(ctx context.Context, id int) (*database.App, error)
	List(ctx context.Context) ([]database.App, error)
	Create(ctx context.Context, app *database.App) error
	Update(ctx context.Context, app *database.App) error
	Delete(ctx context.Context, id int) error
}

type appRepositoryImpl struct {
	db *gorm.DB
}

func NewAppRepository(db *gorm.DB) AppRepository {
	return &appRepositoryImpl{db: db}
}

func (r *appRepositoryImpl) GetByID(ctx context.Context, id int) (*database.App, error) {
	var app database.App
	err := r.db.WithContext(ctx).First(&app, id).Error
	return &app, err
}

func (r *appRepositoryImpl) List(ctx context.Context) ([]database.App, error) {
	var apps []database.App
	err := r.db.WithContext(ctx).Find(&apps).Error
	return apps, err
}

func (r *appRepositoryImpl) Create(ctx context.Context, app *database.App) error {
	return r.db.WithContext(ctx).Create(app).Error
}

func (r *appRepositoryImpl) Update(ctx context.Context, app *database.App) error {
	return r.db.WithContext(ctx).Save(app).Error
}

func (r *appRepositoryImpl) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&database.App{}, id).Error
}
