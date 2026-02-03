package repository

import (
	"context"
	"github.com/bzw1204/squirrel/internal/database"
	"gorm.io/gorm"
)

type ParseRepository interface {
	GetByID(ctx context.Context, id uint) (*database.Parse, error)
	List(ctx context.Context, page, pageSize int) ([]database.Parse, int64, error)
	Create(ctx context.Context, parse *database.Parse) error
	Update(ctx context.Context, parse *database.Parse) error
	Delete(ctx context.Context, id uint) error
}

type parseRepositoryImpl struct {
	db *gorm.DB
}

func NewParseRepository(db *gorm.DB) ParseRepository {
	return &parseRepositoryImpl{db: db}
}

func (r *parseRepositoryImpl) GetByID(ctx context.Context, id uint) (*database.Parse, error) {
	var parse database.Parse
	err := r.db.WithContext(ctx).First(&parse, id).Error
	return &parse, err
}

func (r *parseRepositoryImpl) List(ctx context.Context, page, pageSize int) ([]database.Parse, int64, error) {
	var parses []database.Parse
	var total int64

	query := r.db.WithContext(ctx).Model(&database.Parse{})

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&parses).Error; err != nil {
		return nil, 0, err
	}

	return parses, total, nil
}

func (r *parseRepositoryImpl) Create(ctx context.Context, parse *database.Parse) error {
	return r.db.WithContext(ctx).Create(parse).Error
}

func (r *parseRepositoryImpl) Update(ctx context.Context, parse *database.Parse) error {
	return r.db.WithContext(ctx).Save(parse).Error
}

func (r *parseRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&database.Parse{}, id).Error
}
