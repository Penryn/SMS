package model

import "time"

// City 城市信息表
type City struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`         // 城市编号
	Name       string    `gorm:"column:name;size:100;not null" json:"name"`            // 城市名称
	ProvinceID int64     `gorm:"column:province_id;not null" json:"province_id"`       // 所属省份编号
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"` // 创建时间
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"` // 更新时间
}
