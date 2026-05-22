package model

import "time"

// Score 表示学生成绩表
type Score struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`                                   // 成绩记录编号
	StudentID  string    `gorm:"size:12;not null;column:student_id" json:"student_id"`             // 学生学号
	CourseID   int64     `gorm:"not null;column:course_id" json:"course_id"`                       // 课程编号
	Score      float64   `gorm:"type:numeric(5,2);check:score >= 0 AND score <= 100" json:"score"` // 课程分数
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`             // 创建时间
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`             // 更新时间
}
