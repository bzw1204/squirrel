package repository_test

import (
	"context"
	"testing"

	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&database.App{}, &database.User{})
	require.NoError(t, err)

	return db
}

func TestAppRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewAppRepository(db)

	app := &database.App{
		Name:    "测试应用",
		AppType: 1,
		Url:     "http://example.com",
	}

	err := repo.Create(context.Background(), app)
	assert.NoError(t, err)
	assert.NotZero(t, app.ID)
}

func TestAppRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewAppRepository(db)

	app := &database.App{Name: "测试应用"}
	repo.Create(context.Background(), app)

	found, err := repo.GetByID(context.Background(), app.ID)
	assert.NoError(t, err)
	assert.Equal(t, app.Name, found.Name)
}

func TestAppRepository_List(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewAppRepository(db)

	app1 := &database.App{Name: "应用1"}
	app2 := &database.App{Name: "应用2"}
	repo.Create(context.Background(), app1)
	repo.Create(context.Background(), app2)

	apps, err := repo.List(context.Background())
	assert.NoError(t, err)
	assert.Len(t, apps, 2)
}
