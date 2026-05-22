package model

import "time"

// Class 班级信息表
type Class struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`         // 班级编号
	Name         string    `gorm:"column:name;size:100;not null" json:"name"`            // 班级名称
	DepartmentID int64     `gorm:"column:department_id;not null" json:"department_id"`   // 所属专业编号
	CreateTime   time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"` // 创建时间
	UpdateTime   time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"` // 更新时间
}
