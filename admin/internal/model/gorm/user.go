package gorm

import "gorm.io/gorm"

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

type User struct {
	gorm.Model
	Account  string `gorm:"column:account;type:varchar(64);uniqueIndex;not null" json:"account"`
	Username string `gorm:"column:username;type:varchar(64);not null" json:"username"`
	Password string `gorm:"column:password;type:varchar(255);not null" json:"-"`
	Role     string `gorm:"column:role;type:varchar(16);not null;default:user" json:"role"`
}
