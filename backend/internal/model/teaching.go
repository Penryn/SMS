package model

import "time"

// Teaching 授课分配表
type Teaching struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`                       // 记录编号
	TeacherID  string    `gorm:"column:teacher_id;size:10;not null" json:"teacher_id"` // 教师工号
	CourseID   int64     `gorm:"column:course_id;not null" json:"course_id"`           // 课程编号
	AssignTime time.Time `gorm:"column:assign_time" json:"assign_time"`                // 授课分配时间
	CreateTime time.Time `gorm:"column:create_time" json:"create_time"`                // 创建时间
	UpdateTime time.Time `gorm:"column:update_time" json:"update_time"`                // 更新时间
}
