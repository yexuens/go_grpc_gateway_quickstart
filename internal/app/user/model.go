package user

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email        string     `gorm:"type:varchar(255);not null;unique"`
	PasswordHash string     `gorm:"type:varchar(255);not null"`
	Status       UserStatus `gorm:"not null;default:0"`
	Username     string     `gorm:"type:varchar(255)"`
	Avatar       string     `gorm:"type:varchar(255)"`
	Bio          string     `gorm:"type:text"`
	Role         UserRole   `gorm:"type:varchar(20);not null;default:user"`
}

func (User) TableName() string {
	return "users"
}

// UserStatus 状态枚举类型定义
type UserStatus int16

// 1. 为这个类型定义常量值
const (
	StatusActive   UserStatus = 1
	StatusInactive UserStatus = 0
)

// UserRole 角色枚举类型定义
type UserRole string

// 2. 为这个类型定义常量值
const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)
