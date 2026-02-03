package database

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedDefaultAdmin 创建默认管理员账号
func SeedDefaultAdmin(db *gorm.DB) error {
	// 检查是否已存在用户
	var count int64
	db.Model(&User{}).Count(&count)
	if count > 0 {
		return nil
	}

	// 创建默认管理员：admin/admin123
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	admin := User{
		Username: "admin",
		Password: string(hashedPassword),
		NickName: "管理员",
	}

	if err := db.Create(&admin).Error; err != nil {
		return err
	}

	return nil
}
