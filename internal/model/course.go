package model

import "time"

// Course 课程信息表
type Course struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`                       // 课程编号
	Name       string    `gorm:"size:100;not null;column:name" json:"name"`            // 课程名称
	SchoolYear int       `gorm:"column:school_year" json:"school_year"`                // 开课年份
	Semester   string    `gorm:"size:1;column:semester" json:"semester"`               // 开课学期
	Hours      int       `gorm:"column:hours" json:"hours"`                            // 学时
	Credit     float64   `gorm:"type:numeric(4,2);column:credit" json:"credit"`        // 学分
	ClassID    int64     `gorm:"not null;column:class_id" json:"class_id"`             // 归属班级
	ExamType   string    `gorm:"size:10;column:exam_type" json:"exam_type"`            // 考核方式（考试/考查）
	CreateTime time.Time `gorm:"autoCreateTime;column:create_time" json:"create_time"` // 创建时间
	UpdateTime time.Time `gorm:"autoUpdateTime;column:update_time" json:"update_time"` // 更新时间
}
