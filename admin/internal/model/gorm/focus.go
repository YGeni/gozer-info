package gorm

import "gorm.io/gorm"

// Focus 轮播图（焦点图）
type Focus struct {
	gorm.Model
	Title    string `gorm:"column:title;type:varchar(255);not null" json:"title"`
	Pic      string `gorm:"column:pic;type:varchar(500);not null" json:"pic"`
	Link     string `gorm:"column:link;type:varchar(500)" json:"link"`
	Position int    `gorm:"column:position;type:int;not null;default:0" json:"position"`
}
