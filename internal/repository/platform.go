package repository

import (
	"context"
	"github.com/bzw1204/squirrel/internal/database"
	"gorm.io/gorm"
)

type PlatformRepository interface {
	GetByID(ctx context.Context, id int) (*database.Platform, error)
	List(ctx context.Context) ([]database.Platform, error)
	Create(ctx context.Context, platform *database.Platform) error
	Update(ctx context.Context, platform *database.Platform) error
	Delete(ctx context.Context, id int) error
}

type platformRepositoryImpl struct {
	db *gorm.DB
}

func NewPlatformRepository(db *gorm.DB) PlatformRepository {
	return &platformRepositoryImpl{db: db}
}

func (r *platformRepositoryImpl) GetByID(ctx context.Context, id int) (*database.Platform, error) {
	var platform database.Platform
	err := r.db.WithContext(ctx).First(&platform, id).Error
	return &platform, err
}

func (r *platformRepositoryImpl) List(ctx context.Context) ([]database.Platform, error) {
	var platforms []database.Platform
	err := r.db.WithContext(ctx).Find(&platforms).Error
	return platforms, err
}

func (r *platformRepositoryImpl) Create(ctx context.Context, platform *database.Platform) error {
	return r.db.WithContext(ctx).Create(platform).Error
}

func (r *platformRepositoryImpl) Update(ctx context.Context, platform *database.Platform) error {
	return r.db.WithContext(ctx).Save(platform).Error
}

func (r *platformRepositoryImpl) Delete(ctx context.Context, id int) error {
	return r.db.WithContext(ctx).Delete(&database.Platform{}, id).Error
}

type UserRepository interface {
	GetByUsername(ctx context.Context, username string) (*database.User, error)
	GetByID(ctx context.Context, id int) (*database.User, error)
	Create(ctx context.Context, user *database.User) error
}

type userRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}

func (r *userRepositoryImpl) GetByUsername(ctx context.Context, username string) (*database.User, error) {
	var user database.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	return &user, err
}

func (r *userRepositoryImpl) GetByID(ctx context.Context, id int) (*database.User, error) {
	var user database.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	return &user, err
}

func (r *userRepositoryImpl) Create(ctx context.Context, user *database.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}
