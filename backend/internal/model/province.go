package model

import "time"

type Province struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`         // 省份编号
	Name       string    `gorm:"column:name;size:100;unique;not null" json:"name"`     // 省份名称
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"` // 创建时间
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"` // 更新时间
}
